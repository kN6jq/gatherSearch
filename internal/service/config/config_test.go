package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateKey(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{"空值", "", true},
		{"空白", "   ", true},
		{"默认模板占位符", "your-fofa-token", true},
		{"真实 Key", "a1b2c3d4", false},
		{"带空白真实 Key", "  a1b2c3d4  ", false},
	}
	for _, c := range cases {
		err := ValidateKey("测试平台", c.key)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: ValidateKey(%q) err=%v, wantErr=%v", c.name, c.key, err, c.wantErr)
		}
	}
}

func TestValidateURL(t *testing.T) {
	cases := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{"空值", "", true},
		{"缺少协议", "fofa.info/api", true},
		{"非法协议", "ftp://fofa.info/api", true},
		{"缺少主机", "https://", true},
		{"合法 https", "https://fofa.info/api/v1/search/all", false},
		{"合法 http", "http://127.0.0.1:8080/api", false},
		{"带空白合法地址", "  https://fofa.info/api  ", false},
	}
	for _, c := range cases {
		err := ValidateURL("测试平台", c.rawURL)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: ValidateURL(%q) err=%v, wantErr=%v", c.name, c.rawURL, err, c.wantErr)
		}
	}
}

func withConfigDir(t *testing.T, dir string) {
	t.Helper()
	old := configDir
	configDir = func() string { return dir }
	t.Cleanup(func() { configDir = old })
}

func TestLoadMissingModule(t *testing.T) {
	dir := t.TempDir()
	withConfigDir(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("foo: bar\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := load(context.Background()); err == nil {
		t.Fatal("缺少 module 节点应返回错误")
	}
}

func TestEnsureFindsExistingConfig(t *testing.T) {
	dir := t.TempDir()
	withConfigDir(t, dir)
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("module:\n  fofa:\n    url: https://fofa.info/api/v1/search/all\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ensureConfigFile(context.Background())
	if err != nil {
		t.Fatalf("查找已有配置失败: %v", err)
	}
	if filepath.Clean(got) != filepath.Clean(path) {
		t.Fatalf("应找到已有配置 %q，实际 %q", path, got)
	}
}

func TestEnsureGeneratesConfigInConfigDir(t *testing.T) {
	dir := t.TempDir()
	withConfigDir(t, dir)
	got, err := ensureConfigFile(context.Background())
	if err != nil {
		t.Fatalf("生成默认配置失败: %v", err)
	}
	path := filepath.Join(dir, "config.yaml")
	if filepath.Clean(got) != filepath.Clean(path) {
		t.Fatalf("应在 %q 生成配置，实际 %q", path, got)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取生成的配置失败: %v", err)
	}
	if string(content) != defaultConfigContent {
		t.Fatal("生成的配置内容与默认模板不一致")
	}
}

func TestLoadIgnoresConfigInWorkingDir(t *testing.T) {
	cfgDir := t.TempDir()
	workDir := t.TempDir()
	withConfigDir(t, cfgDir)
	t.Chdir(workDir)
	if err := os.WriteFile(filepath.Join(workDir, "config.yaml"), []byte("module:\n  fofa:\n    token: from-cwd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ensureConfigFile(context.Background())
	if err != nil {
		t.Fatalf("生成默认配置失败: %v", err)
	}
	if filepath.Clean(got) != filepath.Clean(filepath.Join(cfgDir, "config.yaml")) {
		t.Fatalf("不应读取工作目录配置，实际 %q", got)
	}
}

func TestLoadValidConfig(t *testing.T) {
	dir := t.TempDir()
	withConfigDir(t, dir)
	content := "module:\n  fofa:\n    url: https://fofa.info/api/v1/search/all\n    token: tok123\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := load(context.Background())
	if err != nil {
		t.Fatalf("合法配置加载失败: %v", err)
	}
	if cfg.Module.Fofa.URL != "https://fofa.info/api/v1/search/all" || cfg.Module.Fofa.Token != "tok123" {
		t.Fatalf("配置解析结果不符: %+v", cfg.Module.Fofa)
	}
}
