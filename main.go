package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	addr := flag.String("addr", env("ADDR", "127.0.0.1:8080"), "listen address")
	dataDir := flag.String("data", env("DATA_DIR", "./data"), "data directory (sqlite + uploads)")
	doSeed := flag.Bool("seed", false, "initialize a demo database and exit")
	bootstrap := flag.String("bootstrap-admin", "", "create the first administrator using MAPPENWERK_ADMIN_PASSWORD and exit")
	purgeDays := flag.Int("purge-analytics-days", 0, "delete analytics older than this many days and exit")
	flag.Parse()

	secret := os.Getenv("SESSION_SECRET")
	pepper := os.Getenv("TOKEN_PEPPER")
	demo := os.Getenv("MAPPENWERK_DEMO") == "1"
	if *doSeed && (!demo || *bootstrap != "") {
		log.Fatal("Demo-Seed erfordert MAPPENWERK_DEMO=1 und einen separaten leeren Datenordner.")
	}
	if demo && !strings.HasPrefix(*addr, "127.0.0.1:") && !strings.HasPrefix(*addr, "[::1]:") {
		log.Fatal("Demo-Betrieb erfordert eine Loopback-Adresse.")
	}
	if !*doSeed && *bootstrap == "" && *purgeDays == 0 && (len(secret) < 32 || secret == "dev-session-secret-change-me-32chars" || pepper == "") {
		log.Fatal("SESSION_SECRET (mindestens 32 Zeichen) und ein stabiler TOKEN_PEPPER sind erforderlich.")
	}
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
	if *purgeDays != 0 {
		if *purgeDays < 1 || *purgeDays > 36500 || *doSeed || *bootstrap != "" {
			log.Fatal("Gültige Analytics-Aufbewahrung angeben und Einzelbefehl verwenden.")
		}
		if err := store.PurgeAnalytics(time.Now().AddDate(0, 0, -*purgeDays)); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *doSeed || *bootstrap != "" {
		var count int
		if err := store.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
			log.Fatal(err)
		}
		if count != 0 {
			log.Fatal("Ersteinrichtung erfordert eine leere Kontotabelle.")
		}
		if *doSeed {
			if err := seed.Run(store); err != nil {
				log.Fatal(err)
			}
			return
		}
		address, err := mail.ParseAddress(*bootstrap)
		if err != nil || address.Address != *bootstrap {
			log.Fatal("Gültige Admin-E-Mail angeben.")
		}
		password := os.Getenv("MAPPENWERK_ADMIN_PASSWORD")
		if len(password) < 12 || len(password) > 72 {
			log.Fatal("Eigenes Admin-Passwort mit 12–72 Bytes setzen.")
		}
		if password == seed.Password {
			log.Fatal("Demo-Passwort ist für die Ersteinrichtung nicht erlaubt. Anderes Passwort wählen.")
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			log.Fatal(err)
		}
		if _, err = store.CreateUser(address.Address, hash, "Administration"); err != nil {
			log.Fatal(err)
		}
		return
	}
	if !demo {
		user, err := store.UserByEmail(seed.Email)
		if err != nil {
			log.Fatal(err)
		}
		if user != nil && auth.CheckPassword(user.PasswordHash, seed.Password) {
			log.Fatal("Festes Demo-Passwort erkannt. Passwort im lokalen Demo-Modus ändern.")
		}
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

	srv.TrustLocalProxy = os.Getenv("TRUST_LOCAL_PROXY") == "1"

	log.Printf("Mappenwerk Go listening on %s (data=%s)", *addr, absData)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       3 * time.Minute,
		WriteTimeout:      4 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}
	log.Fatal(httpSrv.ListenAndServe())
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
