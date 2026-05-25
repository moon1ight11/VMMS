package logger

func (l *appLogger) Debug(msg string, args ...any) {
	args = append([]any{"service", l.serviceName}, args...)
	l.Logger.Debug(msg, args...)
}

func (l *appLogger) Info(msg string, args ...any) {
	args = append([]any{"service", l.serviceName}, args...)
	l.Logger.Info(msg, args...)
}

func (l *appLogger) Warn(msg string, args ...any) {
	args = append([]any{"service", l.serviceName}, args...)
	l.Logger.Warn(msg, args...)
}

func (l *appLogger) Error(msg string, args ...any) {
	args = append([]any{"service", l.serviceName}, args...)
	l.Logger.Error(msg, args...)
}
