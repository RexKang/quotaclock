package config

import "testing"

// TestValidateBoard 结构校验：枚举、组 id/名、成员不跨组重复、顺序不重复；nil 与零值放行。
func TestValidateBoard(t *testing.T) {
	cases := []struct {
		name string
		b    *Board
		bad  bool
	}{
		{"nil（未携带，保留现值）", nil, false},
		{"零值 group_by 放行（归一兜底）", &Board{}, false},
		{"合法 platform", &Board{GroupBy: BoardGroupByPlatform}, false},
		{"非法 group_by", &Board{GroupBy: "bogus"}, true},
		{"合法 custom 带组", &Board{
			GroupBy: BoardGroupByCustom,
			Groups:  []BoardGroup{{ID: "g1", Name: "主力", Keys: []string{"deepseek.k1", "opencode.k1"}}},
			Order:   []string{"deepseek.k1", "opencode.k1", "deepseek.k2"},
		}, false},
		{"组 id 重复", &Board{GroupBy: BoardGroupByCustom, Groups: []BoardGroup{
			{ID: "g1", Name: "a"}, {ID: "g1", Name: "b"},
		}}, true},
		{"组名为空", &Board{GroupBy: BoardGroupByCustom, Groups: []BoardGroup{{ID: "g1", Name: " "}}}, true},
		{"成员跨组重复", &Board{GroupBy: BoardGroupByCustom, Groups: []BoardGroup{
			{ID: "g1", Name: "a", Keys: []string{"deepseek.k1"}},
			{ID: "g2", Name: "b", Keys: []string{"deepseek.k1"}},
		}}, true},
		{"顺序重复", &Board{GroupBy: BoardGroupByCustom, Order: []string{"deepseek.k1", "deepseek.k1"}}, true},
		{"顺序空串", &Board{GroupBy: BoardGroupByCustom, Order: []string{""}}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := ValidateBoard(c.b)
			if c.bad && len(errs) == 0 {
				t.Fatalf("应校验失败，实际通过")
			}
			if !c.bad && len(errs) > 0 {
				t.Fatalf("应通过，实际 %v", errs)
			}
		})
	}
}

// TestNormalizeBoard 空 group_by 归一为 platform，已有值不动。
func TestNormalizeBoard(t *testing.T) {
	if got := NormalizeBoard(Board{}).GroupBy; got != BoardGroupByPlatform {
		t.Fatalf("空值应归一为 platform，实际 %q", got)
	}
	if got := NormalizeBoard(Board{GroupBy: BoardGroupByStatus}).GroupBy; got != BoardGroupByStatus {
		t.Fatalf("已有值不应被改写，实际 %q", got)
	}
}

// TestSanitizeBoard 删除 Key 后孤儿引用被清掉；空组保留；存活项顺序不变。
func TestSanitizeBoard(t *testing.T) {
	b := Board{
		GroupBy: BoardGroupByCustom,
		Groups: []BoardGroup{
			{ID: "g1", Name: "主力", Keys: []string{"deepseek.k1", "dead.key"}},
			{ID: "g2", Name: "空组", Keys: nil},
		},
		Order: []string{"dead.key", "deepseek.k1", "opencode.k1"},
	}
	alive := map[string]bool{"deepseek.k1": true, "opencode.k1": true}
	got := SanitizeBoard(b, alive)
	if len(got.Groups) != 2 {
		t.Fatalf("空组应保留，实际组数 %d", len(got.Groups))
	}
	if len(got.Groups[0].Keys) != 1 || got.Groups[0].Keys[0] != "deepseek.k1" {
		t.Fatalf("孤儿成员应被清掉，实际 %v", got.Groups[0].Keys)
	}
	if len(got.Order) != 2 || got.Order[0] != "deepseek.k1" || got.Order[1] != "opencode.k1" {
		t.Fatalf("顺序应清孤儿且保序，实际 %v", got.Order)
	}
}
