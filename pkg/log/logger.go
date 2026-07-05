package log

import (
	"fmt"
	"sync"
	"time"
)

const (
	layout = "2006-01-02 15:04:05.000"

	LeveLDebug = iota
	LevelInfo  = iota
	LevelError = iota
)

var (
	lock       sync.RWMutex
	logLevel   Level = LevelInfo
	levelTexts       = map[Level]string{
		LeveLDebug: "[DEBUG]",
		LevelInfo:  "[INFO]",
		LevelError: "[ERROR]",
	}
)

type Level int

func enabled(level Level) bool {
	lock.RLock()
	defer lock.RUnlock()
	return level >= logLevel
}

func log(level Level, msg string, args ...any) {
	if !enabled(level) {
		return
	}
	lock.Lock()
	defer lock.Unlock()

	if len(args) > 0 {
		fmt.Println(time.Now().Format(layout), levelTexts[level], fmt.Sprintf(msg, args...))
	} else {
		fmt.Println(time.Now().Format(layout), levelTexts[level], msg)
	}
}

func SetLevel(level Level) {
	lock.Lock()
	defer lock.Unlock()
	logLevel = level
}

func Error(msg string, args ...any) {
	log(LevelError, msg, args...)
}

func Info(msg string, args ...any) {
	log(LevelInfo, msg, args...)
}

func Debug(msg string, args ...any) {
	log(LeveLDebug, msg, args...)
}

func Fatal(msg string, args ...any) {
	panic(fmt.Sprintf(msg, args...))
}
