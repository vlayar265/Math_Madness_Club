package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // timezone data inside the binary (Render images are minimal)

	web "github.com/vlayar265/Math_Madness_Club"
	"github.com/vlayar265/Math_Madness_Club/internal/auth"
	"github.com/vlayar265/Math_Madness_Club/internal/config"
	"github.com/vlayar265/Math_Madness_Club/internal/database"
	"github.com/vlayar265/Math_Madness_Club/internal/handlers"
	"github.com/vlayar265/Math_Madness_Club/internal/store"
)

func main() {
	cfg := config.Load()

	loc, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		log.Printf("timezone: %v (falling back to UTC)", err)
		loc = time.UTC
	}

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	st := store.New(db, loc)

	a := auth.New(cfg.AdminPassword, cfg.SessionSecret, cfg.CookieSecure)
	if !a.Enabled() {
		log.Println("WARNING: ADMIN_PASSWORD is not set, the admin panel is locked.")
	}
	if cfg.SessionSecret == "" {
		log.Println("WARNING: SESSION_SECRET is not set, admin sessions reset on every restart.")
	}

	staticFS, err := fs.Sub(web.Files, "static")
	if err != nil {
		log.Fatal(err)
	}
	app, err := handlers.New(st, a, cfg, web.Files, loc)
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Routes(http.FileServerFS(staticFS)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Math Madness Club is running on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
