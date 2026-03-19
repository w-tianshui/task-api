package router

import (
	"net/http"
	"strings"
	"time"

	"github.com/w-tianshui/task-api/internal/handler"
)

func New(taskHandler *handler.TaskHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", taskHandler.Health)
	mux.HandleFunc("/tasks", taskHandler.Tasks)
	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/done") {
			taskHandler.FinishTask(w, r)
			return
		}
		http.NotFound(w, r)
	})

	return loggingMiddleware(mux)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		_ = start
	})
}
