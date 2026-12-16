package mail

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

type fakeClient struct {
	folders     []string
	uidValidity map[string]uint32
	messages    map[string][]Message
}

func (f *fakeClient) Folders(context.Context) ([]string, error) { return f.folders, nil }
func (f *fakeClient) Select(_ context.Context, folder string) (uint32, error) {
	return f.uidValidity[folder], nil
}
func (f *fakeClient) FetchAfter(_ context.Context, folder string, afterUID uint32) ([]Message, error) {
	var out []Message
	for _, m := range f.messages[folder] {
		if m.UID > afterUID {
			out = append(out, m)
		}
	}
	return out, nil
}
func (f *fakeClient) ListUIDs(_ context.Context, folder string) ([]uint32, error) {
	var out []uint32
	for _, m := range f.messages[folder] {
		out = append(out, m.UID)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}
func (f *fakeClient) Close() error { return nil }

func testConfig() *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type: "mail-imap",
		Credentials: map[string]interface{}{
			"host": "imap.example.com", "username": "kb@example.com", "password": "secret",
		},
		Settings: map[string]interface{}{"subject_keywords": "工艺"},
	}
}

func newFake() *fakeClient {
	day := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	return &fakeClient{
		folders:     []string{"INBOX", "Archive"},
		uidValidity: map[string]uint32{"INBOX": 1, "Archive": 7},
		messages: map[string][]Message{
			"INBOX": {
				{UID: 101, Subject: "工艺参数确认", From: "a@x.com", Date: day, TextBody: "正文 A",
					Attachments: []Attachment{{FileName: "card.pdf", Data: []byte("%PDF-1.7 test")}}},
				{UID: 102, Subject: "无关主题", From: "b@x.com", Date: day, TextBody: "被过滤"},
				{UID: 103, Subject: "工艺变更通知", From: "c@x.com", Date: day, TextBody: "正文 C"},
			},
		},
	}
}

func TestFetchAll_FilterAndAttachments(t *testing.T) {
	cli := newFake()
	c := NewConnector(func(config) (Client, error) { return cli, nil })
	items, err := c.FetchAll(context.Background(), testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 2 封命中邮件 + 1 个附件（UID 102 被主题过滤）
	if len(items) != 3 {
		t.Fatalf("期望 3 个条目，实际 %d: %+v", len(items), items)
	}
	var attachment *types.FetchedItem
	for i := range items {
		if items[i].FileName == "card.pdf" {
			attachment = &items[i]
		}
	}
	if attachment == nil {
		t.Fatal("附件未独立入库")
	}
	if attachment.Metadata["parent_external_id"] == "" {
		t.Fatal("附件未保留与所属邮件的关联")
	}
	if attachment.ExternalID != types.SubtreeChildID(attachment.Metadata["parent_external_id"], "file", "card.pdf") {
		t.Fatalf("附件 external_id 不符合子树契约: %s", attachment.ExternalID)
	}
}

func TestIncremental_OnlyNewMessages(t *testing.T) {
	cli := newFake()
	c := NewConnector(func(config) (Client, error) { return cli, nil })
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 第二轮无新邮件
	items, _, err := c.FetchIncremental(ctx, testConfig(), cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("无新邮件应零变更，实际 %d", len(items))
	}
	// 新到一封工艺邮件
	cli.messages["INBOX"] = append(cli.messages["INBOX"], Message{
		UID: 104, Subject: "工艺周报", From: "d@x.com", Date: time.Now(), TextBody: "正文 D",
	})
	items, _, err = c.FetchIncremental(ctx, testConfig(), cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "工艺周报" {
		t.Fatalf("增量应仅含新邮件: %+v", items)
	}
}

func TestUIDValidityChange_TriggersFullRebuild(t *testing.T) {
	cli := newFake()
	c := NewConnector(func(config) (Client, error) { return cli, nil })
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	cli.uidValidity["INBOX"] = 999 // 服务器 UIDVALIDITY 变化
	items, _, err := c.FetchIncremental(ctx, testConfig(), cur)
	if err != nil {
		t.Fatal(err)
	}
	// 全量重建：重新产出 2 邮件 + 1 附件
	if len(items) != 3 {
		t.Fatalf("UIDVALIDITY 变化应全量重建，实际 %d 条目", len(items))
	}
}

func TestDeletionReconcile_OnFullSync(t *testing.T) {
	cli := newFake()
	c := NewConnector(func(config) (Client, error) { return cli, nil })
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 服务器侧删除 UID 103
	cli.messages["INBOX"] = cli.messages["INBOX"][:2]
	cli.uidValidity["INBOX"] = 2 // 触发全量（真实场景全量同步由 ForceFull 触发，此处直接验证 reconcile）
	items, _, err := c.FetchIncremental(ctx, testConfig(), cur)
	if err != nil {
		t.Fatal(err)
	}
	var deleted int
	for _, it := range items {
		if it.IsDeleted {
			deleted++
		}
	}
	if deleted != 1 {
		t.Fatalf("应产出 1 条删除项，实际 %d: %+v", deleted, items)
	}
}

func TestScopeChangeRejected(t *testing.T) {
	cli := newFake()
	c := NewConnector(func(config) (Client, error) { return cli, nil })
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	other := testConfig()
	other.Credentials["username"] = "other@example.com"
	if _, _, err := c.FetchIncremental(ctx, other, cur); err == nil {
		t.Fatal("账号变更应被拒绝")
	}
}
