package output

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

// 各列显示宽度（按字符计）
var tableWidths = []int{28, 60, 32, 16, 6, 6, 12, 14}

func tableBorder() string {
	border := "+"
	for _, w := range tableWidths {
		for i := 0; i < w+2; i++ {
			border += "-"
		}
		border += "+"
	}
	return border
}

// PrintTableHeader 打印表头。
func (s *Service) PrintTableHeader() {
	border := tableBorder()
	fmt.Println()
	fmt.Println(border)
	for i, h := range consts.TableHeaders {
		fmt.Printf("| %s ", padRight(h, tableWidths[i]))
	}
	fmt.Println("|")
	fmt.Println()
	fmt.Println(border)
}

// PrintTableRow 打印一行结果，空字段以 "-" 占位。
func (s *Service) PrintTableRow(domain, url, title, ip, port, statusCode, country, area string) {
	values := []string{domain, url, title, ip, port, statusCode, country, area}
	for i := range values {
		values[i] = sanitizeCell(values[i])
		if values[i] == "" {
			values[i] = "-"
		}
	}
	for i, v := range values {
		fmt.Printf("| %s ", padRight(truncateStr(v, tableWidths[i]), tableWidths[i]))
	}
	fmt.Println("|")
}

// sanitizeCell 清理单元格中的控制字符（换行、制表符等），避免破坏终端表格对齐与管道输出。
func sanitizeCell(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
}

// PrintTableFooter 打印表格底边框。
func (s *Service) PrintTableFooter() {
	fmt.Println(tableBorder())
}

// displayWidth 计算字符串终端显示宽度，CJK 等全角字符按 2 列计。
func displayWidth(s string) int {
	width := 0
	for _, r := range s {
		if r >= 0x2E80 {
			width += 2
		} else {
			width++
		}
	}
	return width
}

// padRight 按显示宽度右侧补空格，保证中文内容列对齐。
func padRight(s string, width int) string {
	if pad := width - displayWidth(s); pad > 0 {
		return s + gstr.Repeat(" ", pad)
	}
	return s
}

// truncateStr 按显示宽度截断字符串，超出时以 "…" 结尾。
func truncateStr(s string, maxWidth int) string {
	if displayWidth(s) <= maxWidth {
		return s
	}
	var out []rune
	width := 0
	for _, r := range s {
		w := 1
		if r >= 0x2E80 {
			w = 2
		}
		if width+w > maxWidth-1 {
			break
		}
		out = append(out, r)
		width += w
	}
	return string(out) + "…"
}
