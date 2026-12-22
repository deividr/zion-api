package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Logger struct {
	log zerolog.Logger
}

func New() *Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05",
	}

	logger := zerolog.New(output).
		Level(zerolog.InfoLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{
		log: logger,
	}
}

func (l *Logger) Error(message string, err error) {
	l.log.Error().
		Err(err).
		Msg(message)
}

func (l *Logger) Fatal(message string, err error) {
	l.log.Fatal().
		Err(err).
		Msg(message)
}

func (l *Logger) Info(message string) {
	l.log.Info().
		Msg(message)
}

func (l *Logger) Warn(message string) {
	l.log.Warn().
		Msg(message)
}

func (l *Logger) Debug(message string) {
	l.log.Debug().
		Msg(message)
}
