package qqwry

import (
	"encoding/binary"
	"net"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	IndexLen      = 7
	RedirectMode1 = 0x01
	RedirectMode2 = 0x02
)

type Result struct {
	IP      string `json:"ip"`
	Country string `json:"country"`
	Area    string `json:"area"`
}

type FileData struct {
	Data     []byte
	FilePath string
	IPNum    int64
}

type QQwry struct {
	Data   *FileData
	Offset int64
}

var IPData FileData

func (f *FileData) InitIPData() error {
	if !gfile.Exists(f.FilePath) {
		return gerror.Newf("IP数据库文件不存在: %s", f.FilePath)
	}
	return f.InitIPDataBytes(gfile.GetBytes(f.FilePath), f.FilePath)
}

// InitIPDataBytes 从内存字节加载 IP 库数据，source 仅用于错误信息与标识来源。
func (f *FileData) InitIPDataBytes(data []byte, source string) error {
	if len(data) < 8 {
		return gerror.Newf("IP数据库文件格式错误: %s", source)
	}

	f.Data = data
	if f.FilePath == "" {
		f.FilePath = source
	}

	buf := f.Data[0:8]
	start := binary.LittleEndian.Uint32(buf[:4])
	end := binary.LittleEndian.Uint32(buf[4:])

	f.IPNum = int64((end-start)/IndexLen + 1)
	return nil
}

func NewQQwry() *QQwry {
	return &QQwry{
		Data: &IPData,
	}
}

func (q *QQwry) ReadData(num int, offset ...int64) []byte {
	if len(offset) > 0 {
		q.SetOffset(offset[0])
	}
	nums := int64(num)
	end := q.Offset + nums
	dataNum := int64(len(q.Data.Data))
	if q.Offset > dataNum {
		return nil
	}

	if end > dataNum {
		end = dataNum
	}
	rs := q.Data.Data[q.Offset:end]
	q.Offset = end
	return rs
}

func (q *QQwry) SetOffset(offset int64) {
	q.Offset = offset
}

func (q *QQwry) Find(ip string) Result {
	res := Result{}
	res.IP = ip

	if gstr.Count(ip, ".") != 3 {
		return res
	}
	parsed := net.ParseIP(ip)
	if parsed == nil || parsed.To4() == nil {
		return res
	}
	offset := q.searchIndex(binary.BigEndian.Uint32(parsed.To4()))
	if offset <= 0 {
		return res
	}

	var country []byte
	var area []byte

	mode := q.readMode(offset + 4)
	if mode == RedirectMode1 {
		countryOffset := q.readUInt24()
		mode = q.readMode(countryOffset)
		if mode == RedirectMode2 {
			c := q.readUInt24()
			country = q.readString(c)
			countryOffset += 4
		} else {
			country = q.readString(countryOffset)
			countryOffset += uint32(len(country) + 1)
		}
		area = q.readArea(countryOffset)
	} else if mode == RedirectMode2 {
		countryOffset := q.readUInt24()
		country = q.readString(countryOffset)
		area = q.readArea(offset + 8)
	} else {
		country = q.readString(offset + 4)
		area = q.readArea(offset + uint32(5+len(country)))
	}

	res.Country = cleanField(country)
	res.Area = cleanField(area)

	return res
}

// cleanField 解码并清理纯真库字段：去除首尾空白与 "CZ88.NET" 等无意义占位符。
func cleanField(raw []byte) string {
	decoded, err := simplifiedchinese.GBK.NewDecoder().String(string(raw))
	if err != nil {
		decoded = string(raw)
	}
	decoded = strings.TrimSpace(decoded)
	decoded = strings.TrimSpace(strings.ReplaceAll(decoded, "CZ88.NET", ""))
	switch strings.ToLower(decoded) {
	case "", "cz88.net", "cz88", "unknown", "n/a", "na", "-":
		return ""
	}
	return decoded
}

func (q *QQwry) readMode(offset uint32) byte {
	mode := q.ReadData(1, int64(offset))
	if len(mode) < 1 {
		return 0
	}
	return mode[0]
}

func (q *QQwry) readArea(offset uint32) []byte {
	mode := q.readMode(offset)
	if mode == RedirectMode1 || mode == RedirectMode2 {
		areaOffset := q.readUInt24()
		if areaOffset == 0 {
			return []byte("")
		}
		return q.readString(areaOffset)
	}
	return q.readString(offset)
}

func (q *QQwry) readString(offset uint32) []byte {
	q.SetOffset(int64(offset))
	data := make([]byte, 0, 30)
	for {
		buf := q.ReadData(1)
		if len(buf) == 0 || buf[0] == 0 {
			break
		}
		data = append(data, buf[0])
	}
	return data
}

func (q *QQwry) readUInt24() uint32 {
	buf := q.ReadData(3)
	if len(buf) < 3 {
		return 0
	}
	return uint32(buf[0]) | uint32(buf[1])<<8 | uint32(buf[2])<<16
}

func (q *QQwry) searchIndex(ip uint32) uint32 {
	header := q.ReadData(8, 0)
	if len(header) < 8 {
		return 0
	}
	start := binary.LittleEndian.Uint32(header[:4])
	end := binary.LittleEndian.Uint32(header[4:])

	buf := make([]byte, IndexLen)
	for {
		if end < start+IndexLen {
			return 0
		}
		mid := q.getMiddleOffset(start, end)
		buf = q.ReadData(IndexLen, int64(mid))
		if len(buf) < IndexLen {
			return 0
		}
		_ip := binary.LittleEndian.Uint32(buf[:4])
		if _ip == ip {
			return uint32(buf[4]) | uint32(buf[5])<<8 | uint32(buf[6])<<16
		}
		if end-start == IndexLen {
			// 区间只剩两条相邻索引，mid 即 end 项：
			// end 项起始 IP 大于目标时，目标落在 start 项区间内，应返回 start 项偏移。
			if _ip > ip {
				startBuf := q.ReadData(IndexLen, int64(start))
				if len(startBuf) < IndexLen {
					return 0
				}
				return uint32(startBuf[4]) | uint32(startBuf[5])<<8 | uint32(startBuf[6])<<16
			}
			return uint32(buf[4]) | uint32(buf[5])<<8 | uint32(buf[6])<<16
		}
		if _ip > ip {
			end = mid
		} else {
			start = mid
		}
	}
}

// getMiddleOffset 计算 start 与 end 之间对齐到索引项长度的中点。
func (q *QQwry) getMiddleOffset(start, end uint32) uint32 {
	offsets := (end - start) / IndexLen
	offsets >>= 1
	if offsets == 0 {
		offsets = 1
	}
	return start + offsets*IndexLen
}
