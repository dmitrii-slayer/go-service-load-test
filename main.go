package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := env("PORT", "8080")

	userSvc := services.NewUserService()
	userH := handlers.NewUserHandler(userSvc, nil)

	// S3 необязателен: без него сервис поднимается, просто без аудита в бакет.
	var audit *services.AuditService
	s3Endpoint := os.Getenv("S3_ENDPOINT")
	if s3Endpoint != "" {
		// контейнер S3 стартует не сразу, поэтому пробуем несколько раз
		for attempt := 1; attempt <= 10; attempt++ {
			svc, err := services.NewAuditService(
				s3Endpoint,
				env("S3_ACCESS_KEY", "access"),
				env("S3_SECRET_KEY", "secret"),
				env("S3_BUCKET", "audit-logs"),
				false,
			)
			if err == nil {
				audit = svc
				userH = handlers.NewUserHandler(userSvc, audit)
				log.Printf("audit goes to s3 %s", s3Endpoint)
				break
			}
			log.Printf("s3 not ready (%d/10): %v", attempt, err)
			time.Sleep(2 * time.Second)
		}
		if audit == nil {
			log.Printf("s3 unavailable, audit disabled")
		}
	}

	limiter := utils.NewRateLimiter()

	r := mux.NewRouter()
	r.HandleFunc("/health", handlers.HealthHandler).Methods("GET")
	r.HandleFunc("/integration", handlers.IntegrationHandler).Methods("GET")
	r.Handle("/metrics", metrics.Handler()).Methods("GET")

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", userH.List).Methods("GET")
	api.HandleFunc("/users", userH.Create).Methods("POST")
	api.HandleFunc("/users/{id}", userH.Get).Methods("GET")
	api.HandleFunc("/users/{id}", userH.Update).Methods("PUT")
	api.HandleFunc("/users/{id}", userH.Delete).Methods("DELETE")

	r.Use(utils.MetricsMiddleware)
	r.Use(utils.RateLimitMiddleware(limiter))

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("server started on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	log.Println("stopped")
}
