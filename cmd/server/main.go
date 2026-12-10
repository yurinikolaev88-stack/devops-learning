package main

import (
	"fmt"
	"log/slog"
	"myapp/internal/config"
	"myapp/internal/handler"
	"myapp/internal/middleware"
	"myapp/internal/repository"
	"myapp/internal/service"
	"net/http"
	"os"
	"time"
)

func main() {

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	slog.Info("Сервер запускается", "port", cfg.Port, "log_level", cfg.LogLevel)

	repo := repository.NewInMemoryNoteRepo()
	newService := service.NewNoteService(repo)
	h := handler.NewNoteHandler(newService)

	mux := http.NewServeMux()

	// Регистрируем твои основные роуты из хендлера
	h.RegisterRoutes(mux)

	// Добавляем корневой обработчик прямо здесь (до запуска сервера и на тот же mux),
	// чтобы при запросе http://localhost:8080/ не было 404 ошибки
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
            fmt.Fprintf(w, "Host: %s\n", r.Host)
            fmt.Fprintf(w, "RemoteAddr: %s\n", r.RemoteAddr)
            fmt.Fprintf(w, "X-Real-IP: %s\n", r.Header.Get("X-Real-IP"))
            fmt.Fprintf(w, "X-Forwarded-For: %s\n", r.Header.Get("X-Forwarded-For"))
            fmt.Fprintf(w, "X-Forwarded-Proto: %s\n", r.Header.Get("X-Forwarded-Proto"))
        })

	wMux := middleware.LoggingMiddleware(mux)

	fmt.Printf("Сервер запущен на %s\n", cfg.Port)

	// ListenAndServe всегда идет в самом конце функции main, так как он блокирующий
	//err := http.ListenAndServe(cfg.Port, wMux)
	//if err != nil {
	//	slog.Error("Критическая ошибка", "error", err)
	//}

	// Вместо этого:
	// err := http.ListenAndServe(cfg.Port, wMux)

	// Используй этот вариант:
	srv := &http.Server{
		Addr:         cfg.Port,
		Handler:      wMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	err := srv.ListenAndServe()

	if err != nil {
		slog.Error("Критическая ошибка", "error", err)
	}

}
