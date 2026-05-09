package utils

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var initOnce sync.Once

// ── dailyWriter：按天切分日志文件 ──

type dailyWriter struct {
	mu      sync.Mutex
	dir     string
	name    string
	file    *os.File
	curDate string
}

func (w *dailyWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	if today != w.curDate || w.file == nil {
		if w.file != nil {
			w.file.Close()
		}
		w.curDate = today
		f, err := os.OpenFile(
			filepath.Join(w.dir, w.name+"-"+today+".log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644,
		)
		if err != nil {
			return 0, err
		}
		w.file = f
	}
	return w.file.Write(p)
}

// ── customHandler：自定义格式 [时间] [级别] 消息 k=v ──

type customHandler struct {
	writer io.Writer
	level  slog.Leveler
}

func (h *customHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *customHandler) Handle(_ context.Context, r slog.Record) error {
	var buf strings.Builder

	// [2026-05-09 12:54:32.730]
	buf.WriteByte('[')
	buf.WriteString(r.Time.Format("2006-01-02 15:04:05.000"))
	buf.WriteString("] ")

	// [INFO]
	buf.WriteByte('[')
	buf.WriteString(r.Level.String())
	buf.WriteString("] ")

	// message
	buf.WriteString(r.Message)

	// attrs
	r.Attrs(func(a slog.Attr) bool {
		buf.WriteByte(' ')
		buf.WriteString(a.Key)
		buf.WriteByte('=')
		fmt.Fprint(&buf, a.Value.Any())
		return true
	})

	buf.WriteByte('\n')
	_, err := h.writer.Write([]byte(buf.String()))
	return err
}

func (h *customHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h // 不处理额外属性，保持简单
}

func (h *customHandler) WithGroup(name string) slog.Handler {
	return h
}

// ── InitLogger ──

func InitLogger(dir, level string) {
	initOnce.Do(func() {
		_ = os.MkdirAll(dir, 0755)

		w := &dailyWriter{dir: dir, name: "app"}

		var l slog.Level
		switch level {
		case "debug":
			l = slog.LevelDebug
		case "warn":
			l = slog.LevelWarn
		case "error":
			l = slog.LevelError
		default:
			l = slog.LevelInfo
		}

		h := &customHandler{writer: w, level: l}
		slog.SetDefault(slog.New(h))
	})
}
