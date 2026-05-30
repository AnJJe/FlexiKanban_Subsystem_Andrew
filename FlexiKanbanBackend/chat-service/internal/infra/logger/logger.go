package logger

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// New - создает логгер на основе окружения.
func New() zerolog.Logger {
	// Уровень логирования по умолчанию.
	level := zerolog.InfoLevel
	if lvl, ok := os.LookupEnv("CHAT_LOG_LEVEL"); ok {
		if parsed, err := zerolog.ParseLevel(strings.ToLower(lvl)); err == nil {
			level = parsed
		}
	}

	// Текстовый формат логов по запросу.
	useConsole := strings.ToLower(os.Getenv("CHAT_LOG_FORMAT")) == "text"

	// По умолчанию пишем в stdout.
	var writer io.Writer = os.Stdout
	if useConsole {
		cw := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
		writer = cw
	}

	// Собираем логгер.
	logger := zerolog.New(writer).With().Timestamp().Logger()
	logger = logger.Level(level)
	return logger
}
