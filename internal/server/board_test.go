package server

import (
	"net/http"
	"testing"
)

// TestPutBoardRoundTrip（v0.6.0）：board 段的保存 / 回读 / 缺席保留 / 孤儿清理 / 校验拒绝。
func TestPutBoardRoundTrip(t *testing.T) {
	env := newEnv(t, nil)
	cookie := env.login("Quota@2026090S")

	getBoard := func() map[string]any {
		t.Helper()
		code, cfg, _ := env.doJSON("GET", "/api/config", nil, authHdr(cookie))
		if code != 200 {
			t.Fatalf("GET /api/config 失败: %d", code)
		}
		b, _ := cfg["board"].(map[string]any)
		if b == nil {
			t.Fatalf("GET 应含 board 段: %v", cfg)
		}
		return b
	}

	// 1) 带 board 保存 → 回读一致
	put := putOneKey(env, "deepseek", "k1", "主", "sk-board-1")
	put["board"] = map[string]any{
		"group_by": "custom",
		"groups":   []any{map[string]any{"id": "g1", "name": "主力", "keys": []any{"deepseek.k1"}}},
		"order":    []any{"deepseek.k1"},
	}
	if code, body, _ := env.doJSON("PUT", "/api/config", put, authHdr(cookie)); code != 200 {
		t.Fatalf("带 board 的 PUT 应 200，实际 %d %v", code, body)
	}
	b := getBoard()
	if b["group_by"] != "custom" {
		t.Fatalf("group_by 应回读 custom，实际 %v", b["group_by"])
	}
	if gs, _ := b["groups"].([]any); len(gs) != 1 {
		t.Fatalf("groups 应回读 1 个，实际 %v", b["groups"])
	}

	// 2) 不带 board 的保存（旧页面/旧导出文件形态）→ 分组保留，不清空
	put2 := putOneKey(env, "deepseek", "k1", "主改", "")
	if code, body, _ := env.doJSON("PUT", "/api/config", put2, authHdr(cookie)); code != 200 {
		t.Fatalf("不带 board 的 PUT 应 200，实际 %d %v", code, body)
	}
	if b := getBoard(); b["group_by"] != "custom" {
		t.Fatalf("缺席 board 应保留现值，实际 %v", b["group_by"])
	}

	// 3) board 引用已不存在的 Key → 保存时清掉孤儿（数据层兜底）
	put3 := putOneKey(env, "deepseek", "k1", "主", "")
	put3["board"] = map[string]any{
		"group_by": "custom",
		"groups": []any{
			map[string]any{"id": "g1", "name": "主力", "keys": []any{"deepseek.k1", "opencode.ghost"}},
		},
		"order": []any{"opencode.ghost", "deepseek.k1"},
	}
	if code, body, _ := env.doJSON("PUT", "/api/config", put3, authHdr(cookie)); code != 200 {
		t.Fatalf("含孤儿引用的 PUT 应 200（保存时清理），实际 %d %v", code, body)
	}
	b = getBoard()
	gs, _ := b["groups"].([]any)
	g0, _ := gs[0].(map[string]any)
	keys, _ := g0["keys"].([]any)
	if len(keys) != 1 || keys[0] != "deepseek.k1" {
		t.Fatalf("孤儿成员应被清掉，实际 %v", keys)
	}
	order, _ := b["order"].([]any)
	if len(order) != 1 || order[0] != "deepseek.k1" {
		t.Fatalf("孤儿顺序项应被清掉，实际 %v", order)
	}

	// 4) 非法 group_by → 400 + details 定位到字段
	put4 := putOneKey(env, "deepseek", "k1", "主", "")
	put4["board"] = map[string]any{"group_by": "bogus"}
	code, body, _ := env.doJSON("PUT", "/api/config", put4, authHdr(cookie))
	if code != http.StatusBadRequest {
		t.Fatalf("非法 group_by 应 400，实际 %d %v", code, body)
	}
	details, _ := body["details"].([]any)
	found := false
	for _, d := range details {
		if dm, ok := d.(map[string]any); ok && dm["field"] == "board.group_by" {
			found = true
		}
	}
	if !found {
		t.Fatalf("details 应定位 board.group_by，实际 %v", details)
	}
}
