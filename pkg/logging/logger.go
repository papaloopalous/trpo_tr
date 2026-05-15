package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Config struct {
	Path         string
	RewriteEvery time.Duration
	Level        slog.Level
}

type Logger struct {
	writer *rewriteWriter
	logger *slog.Logger
	ticker *time.Ticker
	done   chan struct{}
	once   sync.Once
}

type rewriteWriter struct {
	mu   sync.Mutex
	path string
	file *os.File
}

func New(config Config) (*Logger, error) {
	if config.Path == "" {
		config.Path = "logs/app.log"
	}
	writer, err := newRewriteWriter(config.Path)
	if err != nil {
		return nil, err
	}
	output := io.MultiWriter(os.Stdout, writer)
	logger := slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: config.Level}))
	store := &Logger{writer: writer, logger: logger, done: make(chan struct{})}
	if config.RewriteEvery > 0 {
		store.ticker = time.NewTicker(config.RewriteEvery)
		go store.loop()
	}
	return store, nil
}

func (l *Logger) Logger() *slog.Logger {
	return l.logger
}

func (l *Logger) Rewrite() error {
	return l.writer.Rewrite()
}

func (l *Logger) Close() error {
	var err error
	l.once.Do(func() {
		if l.ticker != nil {
			l.ticker.Stop()
		}
		close(l.done)
		err = l.writer.Close()
	})
	return err
}

func (l *Logger) loop() {
	for {
		select {
		case <-l.ticker.C:
			_ = l.Rewrite()
		case <-l.done:
			return
		}
	}
}

func newRewriteWriter(path string) (*rewriteWriter, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &rewriteWriter{path: path, file: file}, nil
}

func (w *rewriteWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Write(data)
}

func (w *rewriteWriter) Rewrite() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.file.Close(); err != nil {
		return err
	}
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	w.file = file
	return nil
}

func (w *rewriteWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}
