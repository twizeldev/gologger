// Package logger provides a lightweight, dependency-free logger with console
// output, daily log files, configurable levels and automatic log retention.
package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "time/tzdata"
)

const (
	DEBUG = iota + 1
	INFO
	SUCCESS
	WARN
	ERROR
)

type Config struct {
	Directory       string
	Level           string
	Timezone        string
	RetentionDays   int
	CleanupInterval time.Duration
}

type Logger struct {
	mu        sync.Mutex
	closeOnce sync.Once

	directory       string
	level           int
	location        *time.Location
	retentionDays   int
	cleanupInterval time.Duration

	stopCleanup chan struct{}
	cleanupDone chan struct{}
	closed      bool
}

func New(config Config) (*Logger, error) {
	if config.Directory == "" {
		config.Directory = "logs"
	}
	if config.Level == "" {
		config.Level = "INFO"
	}
	if config.Timezone == "" {
		config.Timezone = "Europe/London"
	}
	if config.RetentionDays <= 0 {
		config.RetentionDays = 7
	}
	if config.CleanupInterval <= 0 {
		config.CleanupInterval = 6 * time.Hour
	}

	level, err := parseLevel(config.Level)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(config.Timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone %q: %w", config.Timezone, err)
	}

	directory, err := filepath.Abs(config.Directory)
	if err != nil {
		return nil, fmt.Errorf("resolve log directory: %w", err)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	l := &Logger{
		directory:       directory,
		level:           level,
		location:        location,
		retentionDays:   config.RetentionDays,
		cleanupInterval: config.CleanupInterval,
		stopCleanup:     make(chan struct{}),
		cleanupDone:     make(chan struct{}),
	}

	if err := l.cleanupLogs(); err != nil {
		fmt.Fprintf(os.Stderr, "Logger: initial log cleanup failed: %v\n", err)
	}

	go l.cleanupLoop()
	return l, nil
}

func (l *Logger) Debug(process, message string, details ...any) {
	l.log(DEBUG, process, message, details...)
}

func (l *Logger) Info(process, message string, details ...any) {
	l.log(INFO, process, message, details...)
}

func (l *Logger) Success(process, message string, details ...any) {
	l.log(SUCCESS, process, message, details...)
}

func (l *Logger) Warn(process, message string, details ...any) {
	l.log(WARN, process, message, details...)
}

func (l *Logger) Error(process, message string, details ...any) {
	l.log(ERROR, process, message, details...)
}

func (l *Logger) log(level int, process, message string, details ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed || logLevelRank(level) < logLevelRank(l.level) {
		return
	}

	now := time.Now().In(l.location)
	process = strings.ToUpper(process)
	levelText := levelName(level)

	detailText := ""
	if len(details) > 0 {
		detailText = " " + fmt.Sprint(details...)
	}

	consoleMessage := fmt.Sprintf(
		"%s [%s] [%s] %s%s",
		now.Format("2006-01-02 15:04:05"), levelText, process, message, detailText,
	)
	fileMessage := fmt.Sprintf(
		"%s [%s] %s%s",
		now.Format("15:04:05"), levelText, message, detailText,
	)

	if _, err := fmt.Fprintln(os.Stdout, consoleMessage); err != nil {
		fmt.Fprintf(os.Stderr, "Logger: unable to write console message: %v\n", err)
	}

	filename := filepath.Join(l.directory, now.Format("2006-01-02")+".log")
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Logger: unable to open log file: %v\n", err)
		return
	}

	if _, err := fmt.Fprintln(file, fileMessage); err != nil {
		fmt.Fprintf(os.Stderr, "Logger: unable to write log file: %v\n", err)
	}
	if err := file.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Logger: unable to close log file: %v\n", err)
	}
}

func (l *Logger) Flush() error { return nil }

func (l *Logger) Close() error {
	l.closeOnce.Do(func() {
		l.mu.Lock()
		l.closed = true
		l.mu.Unlock()

		close(l.stopCleanup)
		<-l.cleanupDone
	})
	return nil
}

func (l *Logger) cleanupLoop() {
	defer close(l.cleanupDone)
	ticker := time.NewTicker(l.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := l.cleanupLogs(); err != nil {
				fmt.Fprintf(os.Stderr, "Logger: scheduled log cleanup failed: %v\n", err)
			}
		case <-l.stopCleanup:
			return
		}
	}
}

func (l *Logger) cleanupLogs() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return nil
	}

	entries, err := os.ReadDir(l.directory)
	if err != nil {
		return fmt.Errorf("read log directory: %w", err)
	}

	now := time.Now().In(l.location)
	cutoff := now.AddDate(0, 0, -l.retentionDays)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".log") {
			continue
		}

		date := strings.TrimSuffix(name, ".log")
		logDate, err := time.ParseInLocation("2006-01-02", date, l.location)
		if err != nil || !logDate.Before(cutoff) {
			continue
		}
		if err := os.Remove(filepath.Join(l.directory, name)); err != nil {
			fmt.Fprintf(os.Stderr, "Logger: unable to remove old log file %s: %v\n", name, err)
		}
	}
	return nil
}

func parseLevel(level string) (int, error) {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG":
		return DEBUG, nil
	case "INFO":
		return INFO, nil
	case "SUCCESS":
		return SUCCESS, nil
	case "WARN", "WARNING":
		return WARN, nil
	case "ERROR":
		return ERROR, nil
	default:
		return 0, fmt.Errorf("invalid log level %q", level)
	}
}

func logLevelRank(level int) int {
	switch level {
	case DEBUG:
		return 1
	case INFO, SUCCESS:
		return 2
	case WARN:
		return 3
	case ERROR:
		return 4
	default:
		return 0
	}
}

func levelName(level int) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case SUCCESS:
		return "SUCCESS"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}
