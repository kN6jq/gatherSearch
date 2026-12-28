// Package output 负责终端表格展示、JSONL 实时落盘与 XLSX 导出。
package output

import (
	"context"
	"os"
	"sync"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
)

// JSONRecord 表示一条搜索结果的 JSON 记录，字段顺序与表格/XLSX 列一致。
type JSONRecord struct {
	Domain     string `json:"domain"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	IP         string `json:"ip"`
	Port       string `json:"port"`
	StatusCode string `json:"status_code"`
	Country    string `json:"country"`
	Area       string `json:"area"`
}

// Service 输出服务，维护 JSONL 文件句柄，保证并发安全。
type Service struct {
	mu      sync.Mutex
	files   map[string]*os.File
	started map[string]bool
}

// New 创建输出服务实例。
func New() *Service {
	return &Service{
		files:   make(map[string]*os.File),
		started: make(map[string]bool),
	}
}

// SaveToJSON 将结果实时追加写入 JSONL 文件（每行一条 JSON 记录）。
func (s *Service) SaveToJSON(ctx context.Context, filename string, rows [][]string) error {
	jsonFilename := GetJSONFilename(filename)

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started[jsonFilename] {
		if err := gfile.Mkdir(gfile.Dir(jsonFilename)); err != nil {
			return gerror.Wrapf(err, "创建目录失败: %s", gfile.Dir(jsonFilename))
		}
		f, err := gfile.Create(jsonFilename)
		if err != nil {
			return gerror.Wrapf(err, "创建JSON文件失败: %s", jsonFilename)
		}
		s.files[jsonFilename] = f
		s.started[jsonFilename] = true
		g.Log().Infof(ctx, "JSON结果文件已创建: %s", jsonFilename)
	}

	f := s.files[jsonFilename]
	for _, row := range rows {
		line, err := gjson.EncodeString(rowToRecord(row))
		if err != nil {
			return gerror.Wrap(err, "序列化JSON记录失败")
		}
		if _, err := f.WriteString(line + "\n"); err != nil {
			return gerror.Wrap(err, "写入JSON记录失败")
		}
	}

	if err := f.Sync(); err != nil {
		return gerror.Wrap(err, "刷新JSON文件失败")
	}
	return nil
}

// CloseJSONFile 关闭指定 JSON 文件句柄并清理状态。
func (s *Service) CloseJSONFile(filename string) {
	jsonFilename := GetJSONFilename(filename)

	s.mu.Lock()
	defer s.mu.Unlock()

	if f, ok := s.files[jsonFilename]; ok {
		_ = f.Close()
		delete(s.files, jsonFilename)
		delete(s.started, jsonFilename)
	}
}

// Finalize 关闭 JSON 句柄，将 JSONL 转为 XLSX，并在成功后删除中间 JSON 文件。
func (s *Service) Finalize(ctx context.Context, xlsxFilename string) {
	jsonFilename := GetJSONFilename(xlsxFilename)
	s.CloseJSONFile(xlsxFilename)

	if !gfile.Exists(jsonFilename) {
		g.Log().Info(ctx, "本次查询没有产生结果，未生成 XLSX 文件")
		return
	}

	g.Log().Info(ctx, "正在将JSON结果转换为XLSX文件...")
	if err := ConvertJSONToXLSX(ctx, jsonFilename, xlsxFilename); err != nil {
		g.Log().Errorf(ctx, "JSON转XLSX失败: %v", err)
		return
	}
	if err := gfile.Remove(jsonFilename); err != nil {
		g.Log().Warningf(ctx, "删除中间JSON文件失败: %v", err)
	} else {
		g.Log().Infof(ctx, "已删除中间JSON文件: %s", jsonFilename)
	}
}

// GetJSONFilename 将 xlsx 文件名替换为同名 .json 文件。
func GetJSONFilename(xlsxFilename string) string {
	ext := gfile.Ext(xlsxFilename)
	return xlsxFilename[:len(xlsxFilename)-len(ext)] + ".json"
}

func rowToRecord(row []string) JSONRecord {
	var record JSONRecord
	if len(row) > 0 {
		record.Domain = row[0]
	}
	if len(row) > 1 {
		record.URL = row[1]
	}
	if len(row) > 2 {
		record.Title = row[2]
	}
	if len(row) > 3 {
		record.IP = row[3]
	}
	if len(row) > 4 {
		record.Port = row[4]
	}
	if len(row) > 5 {
		record.StatusCode = row[5]
	}
	if len(row) > 6 {
		record.Country = row[6]
	}
	if len(row) > 7 {
		record.Area = row[7]
	}
	return record
}
