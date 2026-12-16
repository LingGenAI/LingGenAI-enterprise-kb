package nextcloud

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

// UP-010：dav_prefix 覆盖默认 DAV 前缀并纳入 scope。
func TestParseConfig_DavPrefixOverride(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	ds := &types.DataSourceConfig{
		Credentials: map[string]interface{}{
			"base_url": "https://127.0.0.1:8443/cloud", "username": "kb", "app_password": "secret",
		},
		Settings: map[string]interface{}{"dav_prefix": "/webdav"},
	}
	cfg, err := parseConfig(ds)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.davPrefix != "/webdav" {
		t.Fatalf("davPrefix 解析错误: %q", cfg.davPrefix)
	}
	c := newClient(cfg)
	if c.davPrefix != "/webdav" {
		t.Fatalf("客户端 DAV 前缀未覆盖: %q", c.davPrefix)
	}

	// 默认（Nextcloud）行为保持不变
	dsDefault := &types.DataSourceConfig{
		Credentials: map[string]interface{}{
			"base_url": "https://127.0.0.1:8443/cloud", "username": "kb", "app_password": "secret",
		},
		Settings: map[string]interface{}{},
	}
	cfgDefault, err := parseConfig(dsDefault)
	if err != nil {
		t.Fatal(err)
	}
	cDefault := newClient(cfgDefault)
	if cDefault.davPrefix != "/cloud/remote.php/dav/files/kb" {
		t.Fatalf("默认 DAV 前缀错误: %q", cDefault.davPrefix)
	}
	if cfg.scope() == cfgDefault.scope() {
		t.Fatal("不同 dav_prefix 应产生不同 scope")
	}
}

func TestParseConfig_InvalidDavPrefix(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	ds := &types.DataSourceConfig{
		Credentials: map[string]interface{}{
			"base_url": "https://127.0.0.1:8443/cloud", "username": "kb", "app_password": "secret",
		},
		Settings: map[string]interface{}{"dav_prefix": "/../etc"},
	}
	if _, err := parseConfig(ds); err == nil {
		t.Fatal("含 dot 段的 dav_prefix 应被拒绝")
	}
}
