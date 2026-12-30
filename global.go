package logger

import "sync"

var defaultLogger struct {
	sync.RWMutex
	logger *Logger
}

func Init(config Config) error {
	l, err := New(config)
	if err != nil {
		return err
	}

	defaultLogger.Lock()
	previous := defaultLogger.logger
	defaultLogger.logger = l
	defaultLogger.Unlock()

	if previous != nil {
		return previous.Close()
	}
	return nil
}

func Default() *Logger {
	defaultLogger.RLock()
	l := defaultLogger.logger
	defaultLogger.RUnlock()
	if l == nil {
		panic("logger has not been initialised; call logger.Init(config) first")
	}
	return l
}

func Close() error {
	defaultLogger.Lock()
	l := defaultLogger.logger
	defaultLogger.logger = nil
	defaultLogger.Unlock()
	if l == nil {
		return nil
	}
	return l.Close()
}

func Debug(process, message string, details ...any) {
	Default().Debug(process, message, details...)
}

func Info(process, message string, details ...any) {
	Default().Info(process, message, details...)
}

func Success(process, message string, details ...any) {
	Default().Success(process, message, details...)
}

func Warn(process, message string, details ...any) {
	Default().Warn(process, message, details...)
}

func Error(process, message string, details ...any) {
	Default().Error(process, message, details...)
}
