package logger

import "gopkg.in/natefinch/lumberjack.v2"

var (
	_accessLoggerMap = make(map[string]*lumberjack.Logger)
)

const (
	Manual TriggerType = "manual"

	RFC3339Milli = "2006-01-02T15:04:05.999Z07:00"
)
