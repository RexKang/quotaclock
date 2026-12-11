package trend

import (
	"encoding/json"
	"testing"
)

// TestExtractChatGPT 实测 wham/usage 应答（2026-12-11 本地真号采集裁剪）：
// 取 primary_window.used_percent（5 小时窗），周窗/credits 不进趋势。
func TestExtractChatGPT(t *testing.T) {
	raw := json.RawMessage(`{
	  "plan_type": "plus",
	  "rate_limit": {
	    "allowed": true,
	    "limit_reached": false,
	    "primary_window": {"used_percent": 55, "limit_window_seconds": 18000, "reset_at": 1796963884},
	    "secondary_window": {"used_percent": 98, "limit_window_seconds": 604800, "reset_at": 1797224248}
	  },
	  "credits": {"has_credits": false, "balance": "0"}
	}`)
	got := Extract("chatgpt", raw)
	if got.Pct == nil || *got.Pct != 55 {
		t.Fatalf("Pct 应为 55，实际 %v", got.Pct)
	}
	if got.Balance != nil {
		t.Fatal("chatgpt 不是余额型，Balance 应为 nil")
	}
	if k := KindOf("chatgpt"); k != "percent" {
		t.Fatalf("KindOf 应为 percent，实际 %q", k)
	}
}

// TestExtractChatGPTMissing 缺字段/坏 JSON 容忍（端点私有、字段可能变，宁可不记）。
func TestExtractChatGPTMissing(t *testing.T) {
	for name, raw := range map[string]json.RawMessage{
		"无 rate_limit": json.RawMessage(`{"plan_type":"plus"}`),
		"坏 JSON":       json.RawMessage(`{`),
		"空":            nil,
	} {
		if got := Extract("chatgpt", raw); got.Pct != nil {
			t.Fatalf("%s：Pct 应为 nil，实际 %v", name, *got.Pct)
		}
	}
}
