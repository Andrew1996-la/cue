package core_logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger

	file *os.File
}

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value("log").(*Logger)
	if !ok {
		panic("no logger in context")
	}

	return log
}

func NewLogger(config Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal text zapLvl: %w", err)
	}

	if err := os.MkdirAll(config.Folder, 0755); err != nil {
		return &Logger{}, fmt.Errorf("mkdirAll log folder: %w", err)
	}

	timestamp := time.Now().UTC().Format("2006-01-02_15-04-05.000000")
	logFileName := fmt.Sprintf("%s.log", timestamp)
	logFilePath := filepath.Join(config.Folder, logFileName)

	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	// Получаем стандартные настройки форматирования логов
	zapConfig := zap.NewDevelopmentEncoderConfig()

	// Задаём собственное правило форматирования времени
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02_15:04:05.000000")

	// Создаём механизм преобразования логов в текст
	zapcoreEncoder := zapcore.NewConsoleEncoder(zapConfig)

	// Объединяем механизмы записи в файл и консоль
	core := zapcore.NewTee(
		zapcore.NewCore(zapcoreEncoder, zapcore.AddSync(os.Stdout), zapLvl),
		zapcore.NewCore(zapcoreEncoder, zapcore.AddSync(logFile), zapLvl),
	)

	// Создаём логгер на основе подготовленных Core
	// и включаем отображение места вызова
	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file:   logFile,
	}, nil
}

func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{
		Logger: l.Logger.With(fields...),
		file:   l.file,
	}
}

func (l *Logger) Close() {
	err := l.file.Close()
	if err != nil {
		fmt.Println("failed close log file: ", err)
	}
}
