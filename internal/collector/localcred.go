package collector

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// 本地文件凭据（v0.6.0 chatgpt「codex 单一真源」）：
// token 与代理都现读 codex 的本地文件——codex 独占 refresh_token 刷新权，
// QuotaClock 只读不写；代理读不到就拒采（fail-closed），订阅 token 绝不走直连。

// expandHome 把 ~/... 展开为用户目录（不支持 ~ 的平台返回原值）。
func expandHome(p string) string {
	if len(p) < 2 || p[0] != '~' {
		return p
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(h, strings.TrimLeft(p[1:], `/\`))
}

// ReadLocalToken 从 JSON 文件按点分路径取字符串（如 tokens.access_token）。
// 供 TokenFile 平台每轮现读——codex 刷新 auth.json 后下个采集周期即生效。
func ReadLocalToken(path, dotPath string) (string, error) {
	b, err := os.ReadFile(expandHome(path))
	if err != nil {
		return "", fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "", fmt.Errorf("%s 不是合法 JSON: %w", path, err)
	}
	cur := v
	for _, k := range strings.Split(dotPath, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return "", fmt.Errorf("%s 中路径 %s 不存在", path, dotPath)
		}
		if cur, ok = m[k]; !ok {
			return "", fmt.Errorf("%s 中路径 %s 不存在", path, dotPath)
		}
	}
	s, _ := cur.(string)
	if s == "" {
		return "", fmt.Errorf("%s 中路径 %s 为空", path, dotPath)
	}
	return s, nil
}

// ReadEnvProxy 从 codex 的 .env 读 HTTPS_PROXY（容忍引号与注释行）。
// fail-closed：文件缺失、字段缺失、取值非法都报错——调用方必须拒采，不得退化为直连。
func ReadEnvProxy(path string) (*url.URL, error) {
	b, err := os.ReadFile(expandHome(path))
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	val := ""
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i < 0 {
			continue
		}
		if k := strings.TrimSpace(line[:i]); k == "HTTPS_PROXY" || k == "https_proxy" {
			val = strings.Trim(strings.TrimSpace(line[i+1:]), `"'`)
			break
		}
	}
	if val == "" {
		return nil, fmt.Errorf("%s 中没有 HTTPS_PROXY", path)
	}
	u, err := url.Parse(val)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%s 的 HTTPS_PROXY 取值非法", path)
	}
	return u, nil
}
