package config

import "testing"

// TestChatGPTPreset chatgpt 预设 = 本地文件凭据三件套齐全。
func TestChatGPTPreset(t *testing.T) {
	p, ok := PlatformByID("chatgpt")
	if !ok {
		t.Fatal("chatgpt 预设缺失")
	}
	if p.TokenFile == "" || p.TokenJSONPath == "" || p.ProxyEnvFile == "" {
		t.Fatalf("本地凭据三件套不齐: %+v", p)
	}
	if len(p.Paths) != 1 || p.Paths[0] != "/wham/usage" {
		t.Fatalf("paths 应为 /wham/usage，实际 %v", p.Paths)
	}
}

// TestValidateNewKeysLocalTokenExempt 本地文件凭据平台的新增 Key 免 token 必填；
// 粘贴型平台（deepseek）保持原规则。
func TestValidateNewKeysLocalTokenExempt(t *testing.T) {
	old := &File{Providers: []FileProvider{}}
	put := &Put{Providers: []PutProvider{
		{Platform: "chatgpt", AccessKeys: []PutAccessKey{{ID: "k1", Name: "主"}}},
		{Platform: "deepseek", AccessKeys: []PutAccessKey{{ID: "k2", Name: "副"}}},
	}}
	errs := ValidateNewKeys(put, old)
	if len(errs) != 1 || errs[0].Field != "providers[1].access_keys[0].token" {
		t.Fatalf("应只拦 deepseek 那条，实际 %v", errs)
	}
}
