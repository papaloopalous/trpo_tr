package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoggerWritesAndRewrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	store, err := New(Config{Path: path, Level: slog.LevelInfo})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	store.Logger().Info("first")
	if err := store.Rewrite(); err != nil {
		t.Fatalf("unexpected rewrite error: %v", err)
	}
	store.Logger().Info("second")
	if err := store.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	text := string(body)
	if strings.Contains(text, "first") || !strings.Contains(text, "second") {
		t.Fatalf("unexpected log body: %s", text)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("second close must be safe: %v", err)
	}
}

func TestLoggerWritesToStdout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe error: %v", err)
	}
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = oldStdout
		_ = reader.Close()
	})

	store, err := New(Config{Path: path, Level: slog.LevelInfo})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	store.Logger().Info("console-visible")
	if err := store.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("unexpected writer close error: %v", err)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if !strings.Contains(string(body), "console-visible") {
		t.Fatalf("expected stdout log, got %s", string(body))
	}
}

func TestLoggerPeriodicRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	store, err := New(Config{Path: path, RewriteEvery: time.Millisecond, Level: slog.LevelInfo})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	store.Logger().Info("old")
	time.Sleep(5 * time.Millisecond)
	store.Logger().Info("new")
	if err := store.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}

func TestLoggerErrors(t *testing.T) {
	_, err := New(Config{Path: filepath.Join("/dev/null", "app.log")})
	if err == nil {
		t.Fatal("expected directory error")
	}

	writer, err := newRewriteWriter(filepath.Join(t.TempDir(), "app.log"))
	if err != nil {
		t.Fatalf("unexpected writer error: %v", err)
	}
	if err := writer.file.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
	if _, err := writer.Write([]byte("x")); err == nil {
		t.Fatal("expected write error")
	}
	if err := writer.Close(); err == nil {
		t.Fatal("expected close error")
	}
}
