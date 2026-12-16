package localfolder

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const checkpointEvery = 50

func errResourceNotFound(msg string) error {
	return fmt.Errorf("%w: %s", datasource.ErrResourceNotFound, msg)
}

func isHidden(name string) bool { return strings.HasPrefix(name, ".") }

func fileModTime(e fs.DirEntry) time.Time {
	if info, err := e.Info(); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}

type syncRun struct {
	ctx  context.Context
	cfg  config
	h    datasource.StreamHandler
	cur  cursor
	seen map[string]bool
	// unsaved 自上次 checkpoint 后的变更计数；scanned 遍历计数用于防御性上限。
	unsaved, scanned int
	limit            int64
}

func (*Connector) runSync(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler, full bool,
) (*types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	roots, err := collapseRoots(ds.ResourceIDs)
	if err != nil {
		return nil, err
	}
	cur, err := prepareCursor(old, cfg.scope(), full)
	if err != nil {
		return nil, err
	}
	r := &syncRun{
		ctx: ctx, cfg: cfg, h: h, cur: cur,
		seen: make(map[string]bool), limit: utils.GetMaxFileSize(), unsaved: 1,
	}
	for _, root := range roots {
		if err := r.scanRoot(root); err != nil {
			return nil, err
		}
	}
	if err := r.reconcile(); err != nil {
		return nil, err
	}
	return r.cur.toSyncCursor(), nil
}

func (r *syncRun) canceledOr(err error) error {
	if r.ctx.Err() != nil {
		return errors.Join(datasource.ErrSyncCanceled, r.ctx.Err())
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(datasource.ErrSyncCanceled, err)
	}
	return err
}

func (r *syncRun) checkpoint() error {
	if err := r.canceledOr(nil); err != nil {
		return err
	}
	if err := r.h.Checkpoint(r.ctx, r.cur.toSyncCursor()); err != nil {
		return r.canceledOr(err)
	}
	r.unsaved = 0
	return nil
}

func (r *syncRun) mutated() error {
	r.unsaved++
	if r.unsaved >= checkpointEvery {
		return r.checkpoint()
	}
	return nil
}

func (r *syncRun) emit(item types.FetchedItem) error {
	if err := r.canceledOr(nil); err != nil {
		return err
	}
	return r.canceledOr(r.h.Emit(r.ctx, item))
}

func (r *syncRun) scanRoot(root string) error {
	if err := r.canceledOr(nil); err != nil {
		return err
	}
	abs := filepath.Join(r.cfg.rootDir, filepath.FromSlash(root))
	info, err := os.Stat(abs)
	if err != nil {
		return errResourceNotFound("selected resource was not found: " + root)
	}
	if !info.IsDir() {
		if r.cfg.includes(root) {
			return r.syncFile(fileEntry{Rel: root, Abs: abs, ModTime: info.ModTime(), Size: info.Size()})
		}
		return nil
	}
	return filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return r.canceledOr(err)
		}
		if err := r.canceledOr(nil); err != nil {
			return err
		}
		rel, relErr := filepath.Rel(r.cfg.rootDir, p)
		if relErr != nil {
			return relErr
		}
		rel = "/" + filepath.ToSlash(rel)
		if d.IsDir() {
			if p != abs && isHidden(d.Name()) {
				return filepath.SkipDir // 隐藏目录（含 .git 等）不遍历
			}
			return nil
		}
		if isHidden(d.Name()) || d.Type()&os.ModeSymlink != 0 || !r.cfg.includes(rel) {
			return nil
		}
		r.scanned++
		if r.scanned > 1000000 {
			return fmt.Errorf("%w: too many entries under root_dir", datasource.ErrFetchFailed)
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return r.canceledOr(infoErr)
		}
		return r.syncFile(fileEntry{Rel: rel, Abs: p, ModTime: info.ModTime(), Size: info.Size()})
	})
}

func (r *syncRun) syncFile(e fileEntry) error {
	if err := r.canceledOr(nil); err != nil {
		return err
	}
	if r.seen[e.Rel] {
		return nil
	}
	r.seen[e.Rel] = true
	fp := fingerprint(e)
	if r.cur.Files[e.Rel] == fp {
		datasource.RecordUnchangedItem(r.h)
		return nil
	}
	item := r.identity(e)
	if e.Size > r.limit {
		item.Metadata["error"] = "file exceeds the configured size limit"
		item.Metadata["error_reason_code"] = "localfolder_file_too_large"
		if err := r.emit(item); err != nil {
			return err
		}
		return r.markFailed(e.Rel)
	}
	body, err := os.ReadFile(e.Abs)
	if err != nil {
		item.Metadata["error"] = "failed to read the file"
		item.Metadata["error_reason_code"] = "localfolder_read_failed"
		if err := r.emit(item); err != nil {
			return err
		}
		return r.markFailed(e.Rel)
	}
	item.Content, item.ContentType = body, http.DetectContentType(body)
	if err := r.emit(item); err != nil {
		if errors.Is(err, datasource.ErrItemIngestFailed) {
			return r.markFailed(e.Rel)
		}
		return err
	}
	r.cur.Files[e.Rel] = fp
	return r.mutated()
}

func (r *syncRun) markFailed(rel string) error {
	_, known := r.cur.Files[rel]
	_, baseline := r.cur.FullSyncBaseline[rel]
	if known || baseline {
		r.cur.Files[rel] = ""
		return r.mutated()
	}
	return nil
}

func (r *syncRun) identity(e fileEntry) types.FetchedItem {
	return types.FetchedItem{
		ExternalID: externalID(r.cur.Scope, e.Rel),
		Title:      e.Rel, FileName: path.Base(e.Rel), UpdatedAt: e.ModTime,
		SourceResourceID: "/", Metadata: map[string]string{
			"channel": "local_folder", "source_type": "local-folder", "local_path": e.Rel,
		},
	}
}

// 仅完整遍历后可判定缺失：先提交新增/变更，再逐批提交删除。
func (r *syncRun) reconcile() error {
	missing := map[string]bool{}
	for _, files := range []map[string]string{r.cur.Files, r.cur.FullSyncBaseline} {
		for p := range files {
			if !r.seen[p] {
				missing[p] = true
			}
		}
	}
	paths := make([]string, 0, len(missing))
	for p := range missing {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	if len(paths) > 0 && r.unsaved > 0 {
		if err := r.checkpoint(); err != nil {
			return err
		}
	}
	for _, p := range paths {
		item := r.identity(fileEntry{Rel: p})
		item.IsDeleted = true
		if err := r.emit(item); err != nil {
			return err
		}
		delete(r.cur.Files, p)
		delete(r.cur.FullSyncBaseline, p)
		if err := r.mutated(); err != nil {
			return err
		}
	}
	r.cur.FullSync, r.cur.FullSyncBaseline = false, nil
	return r.checkpoint()
}
