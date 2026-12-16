package webdav

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/datasource"
)

func TestConnectorType(t *testing.T) {
	c := NewConnector()
	if c.Type() != "webdav" {
		t.Fatalf("Type() = %q，期望 webdav", c.Type())
	}
	// 接口能力断言（编译期 + 运行时双重确认）
	var _ datasource.FullStreamingConnector = c
	var _ datasource.ItemFailureIsolatingConnector = c
	if !c.IsolatesItemIngestFailures() {
		t.Fatal("应保持上游单文件失败隔离能力")
	}
}
