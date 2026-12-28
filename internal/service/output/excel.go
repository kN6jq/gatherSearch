package output

import (
	"bufio"
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/kN6jq/gatherSearch/internal/consts"
	"github.com/tealeg/xlsx"
)

// ConvertJSONToXLSX 读取 JSONL 文件并转换为 XLSX 文件。
func ConvertJSONToXLSX(ctx context.Context, jsonFilename, xlsxFilename string) error {
	f, err := gfile.Open(jsonFilename)
	if err != nil {
		return gerror.Wrap(err, "打开JSON文件失败")
	}
	defer f.Close()

	file := xlsx.NewFile()
	sheet, err := file.AddSheet("Search Results")
	if err != nil {
		return gerror.Wrap(err, "创建Excel工作表失败")
	}

	headerRow := sheet.AddRow()
	for _, h := range consts.TableHeaders {
		cell := headerRow.AddCell()
		cell.Value = h
	}

	// 逐行流式解析 JSONL；增大缓冲区以支持较长的 JSON 行
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	count := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var record JSONRecord
		if err := gjson.Unmarshal(line, &record); err != nil {
			g.Log().Warningf(ctx, "解析JSON行失败: %v, 跳过", err)
			continue
		}

		row := sheet.AddRow()
		for _, v := range recordToSlice(record) {
			cell := row.AddCell()
			cell.Value = v
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		return gerror.Wrap(err, "读取JSON文件失败")
	}

	if err := gfile.Mkdir(gfile.Dir(xlsxFilename)); err != nil {
		return gerror.Wrap(err, "创建输出目录失败")
	}
	if err := file.Save(xlsxFilename); err != nil {
		return gerror.Wrap(err, "保存Excel文件失败")
	}

	g.Log().Infof(ctx, "共 %d 条结果已转换并保存到: %s", count, xlsxFilename)
	return nil
}

func recordToSlice(r JSONRecord) []string {
	return []string{r.Domain, r.URL, r.Title, r.IP, r.Port, r.StatusCode, r.Country, r.Area}
}
