package main

import (
	"context"
	"errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go-streaming-analytics/internal/service"
	"go-streaming-analytics/internal/store"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	workers, err := strconv.Atoi(env("WORKERS", "16"))
	if err != nil || workers < 1 || workers > 128 {
		log.Fatal("invalid WORKERS")
	}
	st := store.New(env("REDIS_ADDR", "localhost:6379"), os.Getenv("REDIS_PASSWORD"))
	defer st.Client.Close()
	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	defer cancelWorkers()
	s := service.New(workerCtx, st, workers)
	mux := http.NewServeMux()
	mux.HandleFunc("/ingest", service.Measure("ingest", s.Ingest))
	mux.HandleFunc("/analyze", service.Measure("analyze", s.Analyze))
	mux.HandleFunc("/health", service.Health)
	mux.HandleFunc("/ready", s.Ready)
	mux.Handle("/metrics", promhttp.Handler())
	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 4 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if os.Getenv("ENABLE_PPROF") == "true" {
		go func() { log.Println(http.ListenAndServe("127.0.0.1:6060", nil)) }()
	}
	go func() {
		log.Printf("listening on %s workers=%d", server.Addr, workers)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		log.Print(err)
	}
}
