package collector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RexKang/quotaclock/internal/config"
)

func TestReadLocalToken(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(p, []byte(`{"tokens":{"access_token":"tok-abc","account_id":"a1"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadLocalToken(p, "tokens.access_token")
	if err != nil || got != "tok-abc" {
		t.Fatalf("应读到 tok-abc，实际 %q err=%v", got, err)
	}
	if _, err := ReadLocalToken(p, "tokens.missing"); err == nil {
		t.Fatal("不存在的路径应报错")
	}
	if _, err := ReadLocalToken(filepath.Join(dir, "nope.json"), "tokens.access_token"); err == nil {
		t.Fatal("文件缺失应报错")
	}
}

func TestReadEnvProxy(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".env")
	content := "NO_PROXY=\"loc\"\nHTTPS_PROXY=\"http://127.0.0.1:10808\"\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	u, err := ReadEnvProxy(p)
	if err != nil || u.String() != "http://127.0.0.1:10808" {
		t.Fatalf("应解析出 10808 代理，实际 %v err=%v", u, err)
	}
	// 无 HTTPS_PROXY → 拒（fail-closed 的前提）
	p2 := filepath.Join(dir, ".env2")
	if err := os.WriteFile(p2, []byte("HTTP_PROXY=\"http://x:1\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadEnvProxy(p2); err == nil {
		t.Fatal("缺 HTTPS_PROXY 应报错")
	}
	if _, err := ReadEnvProxy(filepath.Join(dir, "nope.env")); err == nil {
		t.Fatal("文件缺失应报错")
	}
}

// TestFetchOnceLocalCredFailClosed 本地凭据平台的两条拒采路径：
// 凭据不可读、代理配置缺失——都在发包前返回 CLIENT_ERR + 稳定文案，绝不打到网络。
func TestFetchOnceLocalCredFailClosed(t *testing.T) {
	dir := t.TempDir()
	c := NewClient("test")
	p := &config.RuntimeProvider{
		ID: "chatgpt.k1", Platform: "chatgpt", Name: "ChatGPT (Codex) · k1",
		BaseURL: "https://chatgpt.com/backend-api", Paths: []string{"/wham/usage"},
		TokenFile: filepath.Join(dir, "auth.json"), TokenJSONPath: "tokens.access_token",
		ProxyEnvFile: filepath.Join(dir, ".env"),
	}
	// 1) token 文件缺失
	cl := c.FetchOnce(t.Context(), p, p.Paths[0])
	if cl.Class != ClassClientErr || !strings.Contains(cl.Message, "codex 凭据不可读") {
		t.Fatalf("凭据不可读应 CLIENT_ERR+稳定文案，实际 %+v", cl)
	}
	// 2) token 在、代理配置缺失 → fail-closed
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"tokens":{"access_token":"tok"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cl = c.FetchOnce(t.Context(), p, p.Paths[0])
	if cl.Class != ClassClientErr || !strings.Contains(cl.Message, "已禁止直连") {
		t.Fatalf("缺代理应拒采，实际 %+v", cl)
	}
}
