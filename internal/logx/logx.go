package logx

import (
	"encoding/json"
	"io"
	"log"
	"strings"
)

type Logger struct {
	level  string
	logger *log.Logger
}

type field struct {
	Key   string
	Value any
}

func New(writer io.Writer, level string) *Logger {
	return &Logger{
		level:  strings.ToUpper(strings.TrimSpace(level)),
		logger: log.New(writer, "", log.LstdFlags|log.LUTC),
	}
}

func Field(key string, value any) field {
	return field{Key: key, Value: value}
}

func (l *Logger) Info(message string, fields ...field) {
	l.write("INFO", message, fields...)
}

func (l *Logger) Error(message string, fields ...field) {
	l.write("ERROR", message, fields...)
}

func (l *Logger) write(level, message string, fields ...field) {
	if l.level == "ERROR" && level == "INFO" {
		return
	}

	payload := map[string]any{
		"level":   level,
		"message": message,
	}
	for _, item := range fields {
		payload[item.Key] = item.Value
	}
	data, err := json.Marshal(payload)
	if err != nil {
		l.logger.Printf(`{"level":"ERROR","message":"failed to marshal log","error":%q}`, err.Error())
		return
	}
	l.logger.Println(string(data))
}
