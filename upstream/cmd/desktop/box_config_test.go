package main

import "testing"

func TestBoxConfigRoundtrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := SaveDesktopBoxConfig("box", "http://192.168.1.10:8080"); err != nil {
		t.Fatal(err)
	}
	mode, url := LoadDesktopBoxConfig()
	if mode != "box" || url != "http://192.168.1.10:8080" {
		t.Fatalf("盒子配置读写错误: %s %s", mode, url)
	}
	if err := SaveDesktopBoxConfig("box", "ftp://bad"); err == nil {
		t.Fatal("非法 URL 应被拒绝")
	}
	if err := SaveDesktopBoxConfig("invalid-mode", "http://x"); err == nil {
		t.Fatal("非法模式应被拒绝")
	}
	// standalone 默认
	if err := SaveDesktopBoxConfig("standalone", ""); err != nil {
		t.Fatal(err)
	}
	mode, _ = LoadDesktopBoxConfig()
	if mode != "standalone" {
		t.Fatalf("standalone 模式错误: %s", mode)
	}
}
