package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/mux"
	"github.com/inqast/metrics-demo/internal/analytics"
	"github.com/inqast/metrics-demo/internal/cache"
	"github.com/inqast/metrics-demo/internal/cfg"
	"github.com/inqast/metrics-demo/internal/handler"
	"github.com/inqast/metrics-demo/internal/metrics"
	"github.com/inqast/metrics-demo/internal/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Config struct {
	ServerPort    string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	WindowSize    int
	AnomalyZScore float64
}

func main() {
	config := cfg.InitCfg()

	log.Printf("Starting Go Service with config: %+v", config)

	ctx := context.Background()
	redisClient := redis.NewClient(&redis.Options{
		Addr:     config.RedisAddr,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})

	metricsService := metrics.New()
	metricsService.Register()

	analytics := analytics.New(metricsService, config.WindowSize, config.AnomalyZScore)
	go analytics.Start(ctx)

	cache := cache.New(redisClient)
	h := handler.NewHandler(cache, analytics)

	router := mux.NewRouter()
	router.HandleFunc("/metrics-data", h.ReceiveMetrics).Methods("POST")
	router.HandleFunc("/health", h.HealthCheck).Methods("GET")
	router.HandleFunc("/analyze", h.GetAnalytics).Methods("GET")
	router.HandleFunc("/stats", h.GetStats).Methods("GET")
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")

	mw := middleware.New(metricsService)
	router.Use(mw.Intercept)

	srv := &http.Server{
		Addr:         ":" + config.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", config.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	log.Println("Server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	if err := redisClient.Close(); err != nil {
		log.Printf("Error closing Redis connection: %v", err)
	}

	log.Println("Server stopped")
}
