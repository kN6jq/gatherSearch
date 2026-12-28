package iploc

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kN6jq/gatherSearch/utility/qqwry"
)

// setupQQwryDir 将可执行文件目录指向 dir 并重置单例状态，测试结束后恢复。
func setupQQwryDir(t *testing.T, dir string) {
	t.Helper()
	oldDir := selfDir
	selfDir = func() string { return dir }
	reset := func() {
		once = sync.Once{}
		dataReady = false
		initErr = nil
		qqwry.IPData = qqwry.FileData{}
	}
	reset()
	t.Cleanup(func() {
		selfDir = oldDir
		reset()
	})
}

func TestQueryWithoutQQwry(t *testing.T) {
	setupQQwryDir(t, t.TempDir())

	area, country, isCloud := Query(context.Background(), "8.8.8.8")
	if area != "" || country != "" || isCloud {
		t.Fatalf("同目录无 qqwry.dat 时应跳过归属地输出: area=%q country=%q cloud=%v", area, country, isCloud)
	}
	if initErr != nil {
		t.Fatalf("缺少文件不应视为加载错误: %v", initErr)
	}
}

func TestQueryWithQQwryInExecutableDir(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("解析项目根目录失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "qqwry.dat")); err != nil {
		t.Skipf("项目根目录缺少 qqwry.dat，跳过: %v", err)
	}
	setupQQwryDir(t, root)

	area, country, _ := Query(context.Background(), "8.8.8.8")
	if area == "" && country == "" {
		t.Fatal("同目录存在 qqwry.dat 时应加载并返回归属地")
	}
	if area, country, _ := Query(context.Background(), "not-an-ip"); area != "" || country != "" {
		t.Fatalf("非法 IP 不应返回归属地: area=%q country=%q", area, country)
	}
}
