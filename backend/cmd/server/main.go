package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"cupola/backend/internal/calendar"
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

	calStore, err := calendar.NewFileStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open calendar store: %v", err)
	}
	if err := calStore.SeedIfEmpty(context.Background(), calendar.DefaultSeedEntries(time.Now().UTC())); err != nil {
		log.Fatalf("failed to seed calendar store: %v", err)
	}
	calService := calendar.NewService(calStore, wgClient, cfg.AdminAccountIDs, cfg.AdminAPIKey)
	calIngestor := calendar.NewIngestor()

	api := handlers.NewAPI(wgClient, encService, commanderService, calService)
	calLimiter := handlers.NewRateLimiter(10, 30)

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

	mux.HandleFunc("GET /api/calendar/entries", calLimiter.Middleware(api.GetCalendarEntries))
	mux.HandleFunc("GET /api/calendar/entries/{id}", calLimiter.Middleware(api.GetCalendarEntry))
	mux.HandleFunc("GET /api/calendar/feed.ics", calLimiter.Middleware(api.GetCalendarFeedICS))
	mux.HandleFunc("GET /api/calendar/entries/{id}/event.ics", calLimiter.Middleware(api.GetCalendarEntryICS))
	mux.HandleFunc("GET /api/admin/calendar/status", api.GetAdminCalendarStatus)
	mux.HandleFunc("GET /api/admin/calendar/entries", api.GetAdminCalendarEntries)
	mux.HandleFunc("POST /api/admin/calendar/entries", api.CreateAdminCalendarEntry)
	mux.HandleFunc("PUT /api/admin/calendar/entries/{id}", api.UpdateAdminCalendarEntry)
	mux.HandleFunc("DELETE /api/admin/calendar/entries/{id}", api.DeleteAdminCalendarEntry)
	mux.HandleFunc("POST /api/admin/calendar/sync", api.SyncAdminCalendarEU)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           corsMiddleware(cfg.CORSOrigin, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Sync official WoT EU Twitch Drops schedules on startup and every 6 hours
	go func() {
		runSync := func() {
			syncCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			if n, err := calService.SyncEUPortal(syncCtx, calIngestor); err != nil {
				log.Printf("calendar EU sync warning: %v", err)
			} else if n > 0 {
				log.Printf("calendar EU sync updated %d entries", n)
			}
		}
		runSync()
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runSync()
			}
		}
	}()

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
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-WG-Realm, X-WG-Account-Id, X-Admin-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
