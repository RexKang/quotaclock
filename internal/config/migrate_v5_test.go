package config

import (
	"strings"
	"testing"
)

// TestMigrateV5 v5（v0.3.0~v0.5.x）→ v6：只补 board 段（默认按平台分组），其余字段原样。
func TestMigrateV5(t *testing.T) {
	raw := []byte(`{
  "version": 5,
  "listen": {"host": "127.0.0.1", "port": 9000},
  "collector": {"interval_base_s": 600, "jitter_min_s": 5, "jitter_max_s": 25,
    "stagger_min_s": 1, "stagger_max_s": 5, "backoff_multiplier": 2, "backoff_max_s": 1800},
  "balance": {"full": 200, "green_pct": 40, "warn_pct": 15},
  "auth": {"mode": "none", "password_hash": "$2a$10$xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"},
  "providers": [{"platform": "deepseek", "access_keys": [{"id": "k1", "name": "主"}]}]
}`)
	f, logs, err := MigrateV5(raw)
	if err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	if f.Version != CurrentVersion {
		t.Fatalf("版本应升到 %d，实际 %d", CurrentVersion, f.Version)
	}
	if f.Board.GroupBy != BoardGroupByPlatform {
		t.Fatalf("board 应为默认 platform，实际 %q", f.Board.GroupBy)
	}
	// 其余字段原样保留
	if f.Listen.Port != 9000 || f.Collector.IntervalBaseS != 600 {
		t.Fatalf("listen/collector 不应被改写: %+v %+v", f.Listen, f.Collector)
	}
	if f.Balance.Full != 200 || f.Balance.GreenPct != 40 {
		t.Fatalf("balance 不应被改写: %+v", f.Balance)
	}
	if len(f.Providers) != 1 || f.Providers[0].AccessKeys[0].ID != "k1" {
		t.Fatalf("providers 不应被改写: %+v", f.Providers)
	}
	if len(logs) == 0 || !strings.Contains(logs[0], "看板分组") {
		t.Fatalf("应有看板分组迁移日志，实际 %v", logs)
	}
	// 迁移产物必须能通过当前校验（否则启动即挂）
	if errs := ValidateFile(f); len(errs) > 0 {
		t.Fatalf("迁移产物校验失败: %v", errs)
	}
}
