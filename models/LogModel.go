package models

import "encoding/json"

type Level uint8

// 定义日志级别的枚举
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// 日志value转lable
func (l Level) MarshalJSON() (data []byte, err error) {
	var str string
	switch l {
	case LevelDebug:
		str = "debug"
	case LevelInfo:
		str = "info"
	case LevelWarn:
		str = "warn"
	case LevelError:
		str = "error"
	default:
		str = "unknown"
	}
	return json.Marshal(map[string]any{
		"label": str,
		"value": int(l),
	})
}

type LogModel struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Title string `gorm:"column:title" json:"title"`
	Level Level  `gorm:"column:level" json:"level"`
}
