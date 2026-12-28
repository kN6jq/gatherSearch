package cmd

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

const (
	batchRequestDelay = 3 * time.Second
)

// opt 读取字符串选项，未提供时返回空字符串。
func opt(parser *gcmd.Parser, name string) string {
	return gstr.Trim(parser.GetOpt(name).String())
}

// orphanBool 解析无值布尔选项（如 -c），支持 -c、-c=1、-c=0。
func orphanBool(parser *gcmd.Parser, name string) bool {
	v := parser.GetOpt(name)
	if v == nil {
		return false
	}
	if v.String() == "" {
		return true
	}
	return v.Bool()
}

// createOutputFile 生成结果文件路径（最终为 xlsx，中间过程使用同名 json）。
func createOutputFile(prefix string) string {
	_ = gfile.Mkdir(consts.ResultsDir)
	name := fmt.Sprintf("%s_results_%s.xlsx", prefix, time.Now().Format("20060102150405"))
	return gfile.Join(consts.ResultsDir, name)
}

// readFileLines 按行读取文件，去除空白行与行首尾空格。
func readFileLines(filename string) ([]string, error) {
	var lines []string
	err := gfile.ReadLines(filename, func(line string) error {
		if line = gstr.Trim(line); line != "" {
			lines = append(lines, line)
		}
		return nil
	})
	if err != nil {
		return nil, gerror.Wrapf(err, "读取文件失败: %s", filename)
	}
	return lines, nil
}

// isIP 判断字符串是否为合法 IP（IPv4 / IPv6）。
func isIP(s string) bool {
	return net.ParseIP(gstr.Trim(s)) != nil
}

// runBatchSearch 将查询语句按 batchSize 分批执行，批次间休眠避免触发限流。
func runBatchSearch(ctx context.Context, queries []string, batchSize int, runner func(query string) error) {
	if len(queries) == 0 {
		return
	}
	if batchSize <= 0 {
		batchSize = 1
	}
	batches := splitAndFormatSlice(queries, batchSize)
	for i, batch := range batches {
		g.Log().Infof(ctx, "正在搜索: %s", batch)
		if err := runner(batch); err != nil {
			g.Log().Errorf(ctx, "搜索失败: %v", err)
		}
		if i < len(batches)-1 {
			time.Sleep(batchRequestDelay)
		}
	}
}

// splitAndFormatSlice 将查询条件按 batchSize 合并为 "条件1 || 条件2" 形式的批次。
func splitAndFormatSlice(list []string, batchSize int) []string {
	if len(list) == 0 {
		return nil
	}
	segments := (len(list) + batchSize - 1) / batchSize
	searchData := make([]string, 0, segments)
	for i := 0; i < segments; i++ {
		start := i * batchSize
		end := start + batchSize
		if end > len(list) {
			end = len(list)
		}
		searchData = append(searchData, gstr.Join(list[start:end], " || "))
	}
	return searchData
}

// generateIPList 展开 CIDR 为 IP 列表：/31、/32（IPv6 为 /127、/128）保留全部地址，
// 其余网段去掉网络地址与广播地址。
func generateIPList(cidr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, gerror.Wrapf(err, "CIDR 解析错误: %s", cidr)
	}
	ip = ip.Mask(ipNet.Mask)
	ones, bits := ipNet.Mask.Size()
	var ips []string
	for cur := ip; ipNet.Contains(cur); incIP(cur) {
		ips = append(ips, cur.String())
	}
	if bits > 0 && ones <= bits-2 {
		if len(ips) > 2 {
			ips = ips[1 : len(ips)-1]
		} else {
			ips = nil
		}
	}
	if len(ips) == 0 {
		return nil, gerror.Newf("CIDR 范围内没有可用 IP: %s", cidr)
	}
	return ips, nil
}

func incIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
