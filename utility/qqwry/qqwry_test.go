package qqwry

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func loadTestQQwry(t *testing.T) *QQwry {
	t.Helper()
	IPData.FilePath = "../../qqwry.dat"
	if err := IPData.InitIPData(); err != nil {
		t.Fatalf("加载 qqwry.dat 失败: %v", err)
	}
	return NewQQwry()
}

// TestSearchIndexMidpoints 覆盖全部相邻索引间隙：目标 IP 必须命中上一条索引项（起始 IP <= 目标）。
func TestSearchIndexMidpoints(t *testing.T) {
	q := loadTestQQwry(t)
	header := q.ReadData(8, 0)
	start := binary.LittleEndian.Uint32(header[:4])
	end := binary.LittleEndian.Uint32(header[4:])

	type entry struct {
		ip  uint32
		off uint32
	}
	var entries []entry
	for off := start; off <= end; off += IndexLen {
		buf := q.ReadData(IndexLen, int64(off))
		if len(buf) < IndexLen {
			break
		}
		entries = append(entries, entry{
			ip:  binary.LittleEndian.Uint32(buf[:4]),
			off: uint32(buf[4]) | uint32(buf[5])<<8 | uint32(buf[6])<<16,
		})
	}
	if len(entries) < 2 {
		t.Fatalf("索引项不足: %d", len(entries))
	}

	checked, wrong := 0, 0
	for i := 0; i < len(entries)-1; i++ {
		if entries[i].ip == entries[i+1].ip {
			continue
		}
		target := entries[i].ip + (entries[i+1].ip-entries[i].ip)/2
		if target == entries[i].ip {
			continue
		}
		checked++
		if got := q.searchIndex(target); got != entries[i].off {
			wrong++
			if wrong <= 3 {
				t.Errorf("target=%08x 期望 offset=%d 实际=%d", target, entries[i].off, got)
			}
		}
	}
	t.Logf("间隙中点校验: checked=%d wrong=%d", checked, wrong)
	if checked == 0 || wrong != 0 {
		t.Fatalf("PASS 0/FAIL %d", wrong)
	}

	// 边界：第一条精确命中、最后一条之后的 IP 回落到最后一条。
	if got := q.searchIndex(entries[0].ip); got != entries[0].off {
		t.Errorf("首条精确命中失败: 期望 %d 实际 %d", entries[0].off, got)
	}
	last := entries[len(entries)-1]
	if got := q.searchIndex(last.ip + 1); got != last.off {
		t.Errorf("超出末条应回到末条: 期望 %d 实际 %d", last.off, got)
	}
}

func TestFindInvalidIPNoPanic(t *testing.T) {
	q := loadTestQQwry(t)
	for _, ip := range []string{"a.b.c.d", "999.1.1.1", "1.2.3", ""} {
		res := q.Find(ip)
		if res.Country != "" || res.Area != "" {
			t.Errorf("非法 IP %q 不应返回归属地: %+v", ip, res)
		}
	}
	if res := q.Find("8.8.8.8"); res.Country == "" && res.Area == "" {
		t.Errorf("8.8.8.8 应返回归属地")
	}
}

func TestInitIPDataBytes(t *testing.T) {
	data, err := os.ReadFile("../../qqwry.dat")
	if err != nil {
		t.Fatalf("读取 qqwry.dat 失败: %v", err)
	}
	var fd FileData
	if err := fd.InitIPDataBytes(data, "test"); err != nil {
		t.Fatalf("InitIPDataBytes 失败: %v", err)
	}
	res := (&QQwry{Data: &fd}).Find("8.8.8.8")
	if res.Country == "" && res.Area == "" {
		t.Fatalf("从字节加载后 8.8.8.8 应返回归属地: %+v", res)
	}
	if err := (&FileData{}).InitIPDataBytes([]byte{1, 2}, "bad"); err == nil {
		t.Fatal("非法字节数据应返回错误")
	}
}

func TestFindSanitizesPlaceholderArea(t *testing.T) {
	q := loadTestQQwry(t)
	foreign := fmt.Sprintf("176.98.%d.%d", 42, 42)
	res := q.Find(foreign)
	if res.Country != "土耳其" || res.Area != "" {
		t.Fatalf("境外 IP 无详细区域时应清理 CZ88.NET 占位符: %+v", res)
	}
	cn := fmt.Sprintf("39.105.%d.%d", 115, 117)
	res = q.Find(cn)
	if res.Country == "" || res.Area == "" || strings.Contains(res.Area, "CZ88.NET") {
		t.Fatalf("国内 IP 区域解析异常: %+v", res)
	}
}

func TestCleanField(t *testing.T) {
	cases := map[string]string{
		" CZ88.NET": "",
		"CZ88":      "",
		"Unknown":   "",
		"  阿里云  ":   "阿里云",
		"美国–加利福尼亚州–山景城": "美国–加利福尼亚州–山景城",
	}
	for raw, want := range cases {
		gbk, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(raw))
		if err != nil {
			t.Fatalf("编码测试输入失败(%q): %v", raw, err)
		}
		if got := cleanField(gbk); got != want {
			t.Errorf("cleanField(%q)=%q, want %q", raw, got, want)
		}
	}
}

func TestTruncatedDataNoPanic(t *testing.T) {
	// 构造两条相同起始 IP 的索引项，指向记录区之后（截断数据），不得越界 panic
	data := make([]byte, 22)
	binary.LittleEndian.PutUint32(data[0:4], 8)
	binary.LittleEndian.PutUint32(data[4:8], 15)
	for _, off := range []int{8, 15} {
		binary.LittleEndian.PutUint32(data[off:off+4], 0x08080808)
		data[off+4] = 22
	}
	q := &QQwry{Data: &FileData{Data: data}}
	res := q.Find("8.8.8.8")
	if res.Country != "" || res.Area != "" {
		t.Fatalf("截断数据应返回空归属地，实际: %+v", res)
	}
	q.SetOffset(int64(len(data)))
	if got := q.readUInt24(); got != 0 {
		t.Fatalf("越界 readUInt24 应返回 0，实际 %d", got)
	}
	if got := q.readMode(9999); got != 0 {
		t.Fatalf("越界 readMode 应返回 0，实际 %d", got)
	}
	if got := q.readString(9999); len(got) != 0 {
		t.Fatalf("越界 readString 应返回空，实际 %q", got)
	}
}
