package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/seed"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/web"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed all:static
var staticFS embed.FS

func main() {
	addr := flag.String("addr", env("ADDR", ":8080"), "listen address")
	dataDir := flag.String("data", env("DATA_DIR", "./data"), "data directory (sqlite + uploads)")
	doSeed := flag.Bool("seed", false, "create/reset demo admin user and exit")
	flag.Parse()

	secret := env("SESSION_SECRET", "dev-session-secret-change-me-32chars")
	pepper := env("TOKEN_PEPPER", secret)
	baseURL := strings.TrimRight(env("APP_URL", "http://localhost:8080"), "/")

	absData, err := filepath.Abs(*dataDir)
	if err != nil {
		log.Fatal(err)
	}
	store, err := db.Open(absData)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	if *doSeed {
		if err := seed.Run(store); err != nil {
			log.Fatal(err)
		}
		return
	}

	authMgr, err := auth.NewManager(secret)
	if err != nil {
		log.Fatal(err)
	}

	staticRoot, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}

	srv, err := web.New(store, authMgr, pepper, baseURL, templateFS, staticRoot)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Mappenwerk Go listening on %s (data=%s)", *addr, absData)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

