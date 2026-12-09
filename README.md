# Mappenwerk (Go)

Schlanke Alternative zum Next.js-Portal: **eine Binary + SQLite + HTML-Templates**.

## Features

- Login / Session (HMAC-Cookie, `session_version`), Rate-Limit, Soft-Launch (kein Register)
- Profil: Stammdaten, Skills, Mini-Bio, Foto, Video, Karriere (Flags), Referenzen + Logo, PDFs
- Mappe: 7 Templates, Sektions-Toggle, CRT-Video, Vorschau, Publish ohne stilles Revoke, Token-Rotation
- Öffentliche Mappe `/m/{token}` (HTML-Snapshot, Foto/Video/PDF/Referenz-Logo/vCard, Dwell-Beacon)
- Druckkarten-Serien: Visitenkarte/A6/A5, A4-Bogen oder Einzelseiten, N QR + PDF + Verteilblatt
- QR-Verwaltung: Empfänger/Notiz/Pause, SVG-Download, `/q/{token}` → Mappe
- Analytics: Scans, Sessions/Dwell, Dokument-Events
- Settings: Passwort, Logout überall, Onboarding, Backup ZIP, Admin-Basis-URL
- Landing, Impressum, Datenschutz

## Start

```bash
go mod tidy
go run . -seed          # Admin + volles Profil
go run .                # http://localhost:8080
```

Login (Seed): `bewerbung@wollgramm.de` / `Wollgramm2026!`

## Env

| Variable | Default |
|----------|---------|
| `ADDR` | `:8080` |
| `DATA_DIR` | `./data` |
| `SESSION_SECRET` | dev-secret |
| `TOKEN_PEPPER` | = SESSION_SECRET |
| `APP_URL` | `http://localhost:8080` |

## Build

```bash
go build -ldflags="-s -w" -o mappenwerk .
./mappenwerk -seed && ./mappenwerk
```
