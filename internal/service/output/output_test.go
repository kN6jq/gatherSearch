package output

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeCell(t *testing.T) {
	in := "标题\n第二行\t带制表符\r回车"
	want := "标题 第二行 带制表符 回车"
	if got := sanitizeCell(in); got != want {
		t.Errorf("sanitizeCell(%q)=%q, want %q", in, got, want)
	}
}

func TestTruncateAndPad(t *testing.T) {
	if got := truncateStr("abcdefgh", 6); got != "abcde…" {
		t.Errorf("truncateStr ASCII=%q", got)
	}
	if got := truncateStr("中文标题超长测试", 8); got != "中文标…" {
		t.Errorf("truncateStr 中文=%q", got)
	}
	if got := padRight("中文", 6); got != "中文  " {
		t.Errorf("padRight 中文=%q", got)
	}
}

func TestGetJSONFilename(t *testing.T) {
	if got := GetJSONFilename("results/fofa_results_1.xlsx"); got != "results/fofa_results_1.json" {
		t.Errorf("GetJSONFilename=%q", got)
	}
}

func TestFinalizeWithoutResults(t *testing.T) {
	xlsx := filepath.Join(t.TempDir(), "empty.xlsx")
	New().Finalize(context.Background(), xlsx)
	if _, err := os.Stat(xlsx); !os.IsNotExist(err) {
		t.Fatalf("无结果时不应生成 XLSX：%v", err)
	}
}
