package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"cupola/backend/internal/config"
	"cupola/backend/internal/handlers"
	"cupola/backend/internal/service"
	"cupola/backend/internal/wg"
)

func main() {
	cfg := config.Load()

	wgClient := wg.NewClient(cfg.WGAppID)
	encService := service.NewEncyclopediaService(wgClient)
	commanderService := service.NewCommanderService(wgClient, encService)
	api := handlers.NewAPI(wgClient, encService, commanderService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", api.Health)
	mux.HandleFunc("GET /api/meta", api.GetMeta)
	mux.HandleFunc("GET /api/tanks", api.GetTanks)
	mux.HandleFunc("GET /api/tanks/{tankId}", api.GetTankDetail)
	mux.HandleFunc("GET /api/commander/{realm}/{nickname}", api.GetCommanderGarage)
	mux.HandleFunc("GET /api/commander/{realm}/{nickname}/telemetry", api.GetCommanderTelemetry)
	mux.HandleFunc("GET /api/random-commander/{realm}", api.GetRandomCommander)
	mux.HandleFunc("GET /api/render-proxy", api.RenderProxy)
	mux.HandleFunc("GET /api/auth/login-url", api.GetAuthLoginURL)
	mux.HandleFunc("POST /api/auth/logout", api.PostAuthLogout)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           corsMiddleware(cfg.CORSOrigin, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Cupola Go backend listening on http://localhost:%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func corsMiddleware(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
