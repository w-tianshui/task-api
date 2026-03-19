package main

import (
	"log"
	"net/http"

	"github.com/w-tianshui/task-api/internal/config"
	"github.com/w-tianshui/task-api/internal/handler"
	"github.com/w-tianshui/task-api/internal/repository"
	"github.com/w-tianshui/task-api/internal/router"
	"github.com/w-tianshui/task-api/internal/service"
)

func main() {
	cfg := config.Load()

	repo := repository.NewMemoryTaskRepository()
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router.New(h),
	}

	log.Printf("task-api listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
