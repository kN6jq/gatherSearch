package cmd

import (
	"context"
	"fmt"
	"reflect"
	"testing"
)

func ip4(a, b, c, d int) string {
	return fmt.Sprintf("%d.%d.%d.%d", a, b, c, d)
}

func TestGenerateIPList(t *testing.T) {
	base := ip4(203, 0, 113, 0)
	host1 := ip4(203, 0, 113, 1)
	host2 := ip4(203, 0, 113, 2)
	cases := []struct {
		name    string
		cidr    string
		want    []string
		wantLen int
	}{
		{name: "/32 单地址", cidr: base + "/32", want: []string{base}},
		{name: "/31 保留两端", cidr: base + "/31", wantLen: 2},
		{name: "/30 仅主机地址", cidr: base + "/30", want: []string{host1, host2}},
		{name: "/24 去掉网络与广播", cidr: base + "/24", wantLen: 254},
		{name: "IPv6 /126 仅主机地址", cidr: "2001:db8::/126", wantLen: 2},
	}
	for _, c := range cases {
		got, err := generateIPList(c.cidr)
		if err != nil {
			t.Errorf("%s: generateIPList(%q) 失败: %v", c.name, c.cidr, err)
			continue
		}
		if c.want != nil && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		if c.wantLen != 0 && len(got) != c.wantLen {
			t.Errorf("%s: 数量=%d, want %d", c.name, len(got), c.wantLen)
		}
	}
	if _, err := generateIPList("not-a-cidr"); err == nil {
		t.Error("非法 CIDR 应返回错误")
	}
}

func TestSplitAndFormatSlice(t *testing.T) {
	got := splitAndFormatSlice([]string{`ip="a"`, `ip="b"`, `ip="c"`}, 2)
	want := []string{`ip="a" || ip="b"`, `ip="c"`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitAndFormatSlice got %v, want %v", got, want)
	}
	if got := splitAndFormatSlice(nil, 5); got != nil {
		t.Errorf("空列表应返回 nil，实际 %v", got)
	}
}

func TestExpandIPOrCIDR(t *testing.T) {
	ctx := context.Background()
	base := ip4(203, 0, 113, 0)
	got, err := expandIPOrCIDR(ctx, base)
	if err != nil || len(got) != 1 || got[0] != base {
		t.Errorf("单 IP 展开失败: got=%v err=%v", got, err)
	}
	got, err = expandIPOrCIDR(ctx, base+"/30")
	if err != nil || len(got) != 2 {
		t.Errorf("/30 展开失败: got=%v err=%v", got, err)
	}
	if _, err := expandIPOrCIDR(ctx, "not-an-ip"); err == nil {
		t.Error("非法输入应返回错误")
	}
}
