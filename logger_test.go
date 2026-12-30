package logger

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestLogger(t *testing.T, level string) (*Logger, string) {
	t.Helper()
	dir := t.TempDir()
	l, err := New(Config{Directory: dir, Level: level, Timezone: "UTC"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, dir
}

func readTodayLog(t *testing.T, dir string) string {
	t.Helper()
	name := time.Now().UTC().Format("2006-01-02") + ".log"
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	return string(data)
}

func TestLevelsAndSuccessLabel(t *testing.T) {
	l, dir := newTestLogger(t, "INFO")
	l.Debug("test", "hidden debug")
	l.Info("test", "visible info")
	l.Success("test", "visible success")
	l.Warn("test", "visible warning")
	l.Error("test", "visible error")

	got := readTodayLog(t, dir)
	for _, want := range []string{"[INFO] visible info", "[SUCCESS] visible success", "[WARN] visible warning", "[ERROR] visible error"} {
		if !strings.Contains(got, want) {
			t.Errorf("log does not contain %q; log = %q", want, got)
		}
	}
	if strings.Contains(got, "hidden debug") {
		t.Errorf("DEBUG message should have been filtered; log = %q", got)
	}
}

func TestInvalidLevel(t *testing.T) {
	_, err := New(Config{Directory: t.TempDir(), Level: "verbose"})
	if err == nil {
		t.Fatal("New() expected an error for an invalid level")
	}
}

func TestRetentionCleanup(t *testing.T) {
	dir := t.TempDir()
	oldName := time.Now().UTC().AddDate(0, 0, -30).Format("2006-01-02") + ".log"
	oldPath := filepath.Join(dir, oldName)
	if err := os.WriteFile(oldPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	l, err := New(Config{Directory: dir, Timezone: "UTC", RetentionDays: 7})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Errorf("old log should have been removed, stat error = %v", err)
	}
}

func TestConcurrentLogging(t *testing.T) {
	l, dir := newTestLogger(t, "DEBUG")
	const workers = 8
	const messages = 25
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for message := 0; message < messages; message++ {
				l.Info("worker", "message")
			}
		}(worker)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(readTodayLog(t, dir)), "\n")
	if got, want := len(lines), workers*messages; got != want {
		t.Errorf("log line count = %d, want %d", got, want)
	}
}

func TestCloseIsIdempotentAndStopsLogging(t *testing.T) {
	l, dir := newTestLogger(t, "INFO")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l.Info("test", "must not be written")
	if _, err := os.Stat(filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".log")); !os.IsNotExist(err) {
		t.Errorf("log file should not exist after close, stat error = %v", err)
	}
}

func TestGlobalInitAndClose(t *testing.T) {
	dir := t.TempDir()
	if err := Init(Config{Directory: dir, Level: "DEBUG", Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	Info("test", "global logger works")
	if err := Close(); err != nil {
		t.Fatal(err)
	}
	if err := Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".log")); err != nil {
		t.Fatalf("expected global logger to create log file: %v", err)
	}
}
