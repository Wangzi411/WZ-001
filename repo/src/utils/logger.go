package log

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	warnLogger  *log.Logger
	debugLogger *log.Logger
}

var defaultLogger *Logger

func init() {
	defaultLogger = NewLogger("merchant-product-workflow")
}

func NewLogger(prefix string) *Logger {
	return &Logger{
		infoLogger:  log.New(os.Stdout, fmt.Sprintf("[%s] INFO ", prefix), log.LstdFlags),
		errorLogger: log.New(os.Stderr, fmt.Sprintf("[%s] ERROR ", prefix), log.LstdFlags),
		warnLogger:  log.New(os.Stdout, fmt.Sprintf("[%s] WARN ", prefix), log.LstdFlags),
		debugLogger: log.New(os.Stdout, fmt.Sprintf("[%s] DEBUG ", prefix), log.LstdFlags),
	}
}

func (l *Logger) Info(format string, v ...interface{}) {
	l.infoLogger.Output(2, fmt.Sprintf(format, v...))
}

func (l *Logger) Error(format string, v ...interface{}) {
	l.errorLogger.Output(2, fmt.Sprintf(format, v...))
}

func (l *Logger) Warn(format string, v ...interface{}) {
	l.warnLogger.Output(2, fmt.Sprintf(format, v...))
}

func (l *Logger) Debug(format string, v ...interface{}) {
	l.debugLogger.Output(2, fmt.Sprintf(format, v...))
}

func (l *Logger) WithFields(fields map[string]interface{}) *Entry {
	return &Entry{logger: l, fields: fields}
}

type Entry struct {
	logger *Logger
	fields map[string]interface{}
}

func (e *Entry) Info(format string, v ...interface{}) {
	msg := e.formatMessage(format, v...)
	e.logger.Info(msg)
}

func (e *Entry) Error(format string, v ...interface{}) {
	msg := e.formatMessage(format, v...)
	e.logger.Error(msg)
}

func (e *Entry) Warn(format string, v ...interface{}) {
	msg := e.formatMessage(format, v...)
	e.logger.Warn(msg)
}

func (e *Entry) Debug(format string, v ...interface{}) {
	msg := e.formatMessage(format, v...)
	e.logger.Debug(msg)
}

func (e *Entry) formatMessage(format string, v []interface{}) string {
	msg := fmt.Sprintf(format, v...)
	if len(e.fields) > 0 {
		fieldStr := ""
		for k, val := range e.fields {
			fieldStr += fmt.Sprintf(" %s=%v", k, val)
		}
		msg += fieldStr
	}
	return msg
}

func Info(format string, v ...interface{}) {
	defaultLogger.Info(format, v...)
}

func Error(format string, v ...interface{}) {
	defaultLogger.Error(format, v...)
}

func Warn(format string, v ...interface{}) {
	defaultLogger.Warn(format, v...)
}

func Debug(format string, v ...interface{}) {
	defaultLogger.Debug(format, v...)
}

func WithFields(fields map[string]interface{}) *Entry {
	return defaultLogger.WithFields(fields)
}

type OperationLogger struct {
	logger   *Logger
	operName string
	start    time.Time
}

func StartOperation(name string) *OperationLogger {
	return &OperationLogger{
		logger:   defaultLogger,
		operName: name,
		start:    time.Now(),
	}
}

func (o *OperationLogger) End() {
	duration := time.Since(o.start)
	o.logger.Info("Operation completed: %s, duration: %v", o.operName, duration)
}

func (o *OperationLogger) EndWithError(err error) {
	duration := time.Since(o.start)
	if err != nil {
		o.logger.Error("Operation failed: %s, duration: %v, error: %v", o.operName, duration, err)
	} else {
		o.logger.Info("Operation completed: %s, duration: %v", o.operName, duration)
	}
}
