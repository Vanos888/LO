package main

import (
	"LO/internal/handler/api/http/v1/task"
	task_repository "LO/internal/repository/task-repository"
	task_service "LO/internal/service/task-service"
	storage2 "LO/internal/storage"
	"LO/pkb/router"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds|log.Lshortfile)

	storage := storage2.NewStorage()
	repo := task_repository.NewTaskRepository(storage)
	service := task_service.NewTaskService(repo)
	api := task.NewTaskApi(service, logger)

	r := router.New(logger)

	r.Add(api)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	serverErr := make(chan error, 1)

	go func() {
		logger.Printf("Сервер запущен %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		logger.Fatalf("Ошибка сервера: %v", err)
	case sig := <-quit:
		logger.Printf("Получен сигнал %s, завершение работы...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Printf("Ошибка при завершении работы сервера: %v", err)
		}

		logger.Println("Сервер успешно остановлен")
	}
}
