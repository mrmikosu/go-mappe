# Projektdokumentation · Mappenwerk / go-mappe

Stand 9. Dezember 2026 · lokaler Arbeitsstand auf Basis von `18fc7dc`. Der [Ist-Audit](go-mappe-ist-audit.md) hält Ausgangsbefunde, Korrekturen und offene Betriebsprüfungen fest.

## Zweck und Funktionsumfang

Mappenwerk verwaltet Bewerberprofil, Bewerbungsmappe, Druckkarten, QR-Verteilung und Bewerbungsnachweise in einer Anwendung. Das Login führt zum privaten Arbeitsbereich. Externe Empfänger erhalten einen öffentlichen Link zur veröffentlichten Mappe oder scannen einen QR-Code. Registrierung für Besucher ist nicht implementiert.

| Bereich | Bedienung und Ergebnis |
|---|---|
| Dashboard | Einstieg mit Status der Mappe und Hinweisen zu offenen Bewerbungen beziehungsweise Nachfassaktionen. |
| Profil | Personendaten, Kurz- und Mini-Bio, Kompetenzen, Beruf und Ausbildung, Foto, Video, Referenzlogos und PDF-Dokumente pflegen. |
| Mappe | Unter „Mappe“ Vorlage, Sektionen und Videoeffekt direkt neben der Live-Vorschau einstellen, separat speichern oder direkt veröffentlichen. Die Layouts sind Editorial, Studio, Signal, Folio, Stage, Nord und Mono. |
| Veröffentlichung | Aktualisieren verwendet den bestehenden Token. Rotation erzeugt einen neuen Token und zieht aktive QR-Verweise nach. Rücknahme sperrt die Veröffentlichung. |
| Kurzinfos | Eine veröffentlichte Mappe ist Voraussetzung. Serien mit 1–50 Exemplaren, Visitenkarte, A6 oder A5, A4-Bogen oder Einzelseiten erzeugen. PDF und QR-Grafiken anschließend prüfen. Neugenerierung behält pro vorhandenem Exemplar QR-Token, Status und Verteilmetadaten. |
| QR-Verwaltung | Einzelcodes anlegen, Verteildaten und Notizen hinterlegen, Codes pausieren oder löschen und SVG laden. |
| Bewerbungen | Firma und Position sind Pflicht. Bewerbung, Quelle, QR-Zuordnung, Kontakt, Status, Gesprächstermin, Nachfassen und Nachweisdaten pflegen. |
| Nachweise und Bibliothek | Bilder (JPEG, PNG, WebP) und PDFs als Belege hochladen. Unter Medien erscheinen vorhandene Profildateien und Belege. CSV exportiert den Amt-Nachweisbestand. |
| Vorlagen | Textvorlagen verwalten und aus Profil-Textbausteinen arbeiten. |
| Kalender | Monatliche Übersicht über gespeicherte Bewerbungsereignisse. Die Termine werden in Mappenwerk verwaltet. |
| Analytics | Scans, aktive Verweildauer, Sitzungen und Dokumentereignisse ansehen. CSV-Exporte für die angebotenen Auswertungen nutzen. |
| Einstellungen | Anzeigename, Passwort, globaler Logout, Onboarding, Profil-ZIP und die Admin-Einstellung für die öffentliche Basis-URL. |

Bewerbungsstatus: Entwurf, Beworben, Gespräch, Angebot, Absage, Zurückgezogen. Quellen: QR/Karte, Jobportal, Direktbewerbung, Amt/Vermittlung, Netzwerk und Sonstiges. Nachweise können offen, nachgewiesen oder nicht nötig sein. Fälliges Nachfassen betrifft Entwurf, Beworben und Gespräch.

### QR-Design pro Druckserie

Beim Anlegen einer Serie erscheint „QR-Design“ im Serienformular. Bei bestehenden Serien öffnet die Schaltfläche „QR-Design“ dieselben Einstellungen mit den gespeicherten Werten. Änderungen gelten für Vorschau, Druck-PDF und SVG-Export dieser Serie. Ein bestehender Ausdruck nutzt weiterhin dieselbe QR-Adresse.

- Farben umfassen Vorder- und Hintergrund sowie einen optionalen diagonalen Verlauf der Module. Farbdruckserien verlangen dunkle Module auf hellerem Hintergrund. Schwarzweißserien erzwingen schwarzweiße Module und Hintergrund.
- Module sind eckig, abgerundet, gepunktet, elegant oder sehr rund. Rahmen und Mitte der drei QR-Augen haben eigene Formoptionen.
- Logoquellen sind „Keins“, „Profilfoto“ und „Upload“. Für Logos sind PNG, JPEG oder GIF bis 12 Megapixel zulässig. WebP-Profilfotos konvertiert der Editor im Browser zu einem kleinen PNG. Der QR behält seine Ruhezone im PDF und im SVG.
- „QR-Design zurücksetzen“ stellt die Vorschau auf Schwarz, Weiß, eckige Formen und kein Logo zurück. Die Werte werden beim normalen Speichern der Serie oder beim Neugenerieren übernommen.
- Das Standarddesign für Einzel-QRs bleibt separat. Ältere Serien übernehmen beim ersten Öffnen gegebenenfalls das bisherige Profil-QR-Design. Nach erneutem Erzeugen wird ihre Konfiguration je Serie gespeichert.

## Architektur und Pflege des Quellcodes

| Pfad | Zuständigkeit |
|---|---|
| `main.go` | CLI, Umgebungsvariablen, eingebettete Assets, Datenbankstart und HTTP-Server. |
| `internal/web` | Methodenbasierte Routen, Sessionprüfung, HTML-Rendering, Formulare, Dateiantworten und Analytics-Export. |
| `internal/auth` | bcrypt-Passwörter, signierte HMAC-Sessions, zufällige URL-Token und Token-Hashes. |
| `internal/models` | Profile, Bewerbungen, QR- und Analytics-Datensätze, Veröffentlichungs-Snapshots. |
| `internal/db` | SQLite-Schema, additive Spaltenergänzungen, persistente Modelle und Abfragen. |
| `internal/mappe` | Übersetzung in das Renderer-Modell, eingebettetes JS-Bundle und Node-Start mit JSON über stdin. |
| `internal/pdf`, `internal/qrstyle` | Serienlayout, Karten-PDF, Bildaufbereitung, gestylte PNG- und SVG-QR-Grafiken. |
| `internal/backup`, `internal/seed` | Profil-Archiv und Demo-Initialisierung. |
| `templates`, `static` | Serverseitige HTML-Templates, CSS, JS und lokale Schriften. |

Die privaten Seiten nutzen Go-Templates. Der öffentliche Renderer startet Node.js als Unterprozess. Die eingebetteten Dateien `mappe.bundle.mjs` und `render-cli.mjs` werden beim ersten Renderaufruf in ein temporäres Verzeichnis geschrieben. Das JavaScript-Bundle ist die im Repository ausführbare Layoutquelle. Die CSS-Dateien unter `internal/mappe/extracted` dokumentieren extrahierte Layoutbestandteile. In der vorliegenden Kopie ist kein Regenerationsprozess für das Bundle beschrieben.

Die Go-Binary enthält HTML-Templates und statische Dateien. Für Änderungen an eingebetteten Assets muss die Binary neu gebaut werden. Direkte Kernabhängigkeiten im Code sind SQLite über `modernc.org/sqlite`, bcrypt aus `golang.org/x/crypto`, `gofpdf` und `go-qrcode`.

## Start und Konfiguration

Benötigt werden Go gemäß `go.mod` ab 1.22 und Node.js im `PATH` des laufenden Prozesses. Die Prüfung dieses Stands lief mit Go 1.27.0 und Node 26.7.0. Für Node ist im Repository keine Mindestversion festgelegt.

```bash
go build -o mappenwerk .
go test -count=1 ./...
go vet ./...

demo_data="$(mktemp -d)"
export SESSION_SECRET="$(openssl rand -hex 32)"
export TOKEN_PEPPER="$(openssl rand -hex 32)"
export APP_URL=http://127.0.0.1:8080
MAPPENWERK_DEMO=1 ./mappenwerk -data "$demo_data" -seed
MAPPENWERK_DEMO=1 ./mappenwerk -data "$demo_data" -addr 127.0.0.1:8080
```

Der lokale Seed enthält ein festes Demo-Admin-Konto. Die Zugangsdaten stehen in `internal/seed/michael.go`. Den Seed nur gegen einen separaten Demo-Datenordner ausführen. Er beendet sich nach der Initialisierung. Für eine leere produktive Datenbank das eigene Passwort über `MAPPENWERK_ADMIN_PASSWORD` setzen und `./mappenwerk -data /pfad/zum/datenordner -bootstrap-admin admin@example.com` ausführen. Die Passwortvariable nach der Provisionierung entfernen. Wenn ein bestehender Datenbestand noch das bekannte Demo-Passwort nutzt, den Modus lokal aktivieren, das Kennwort ändern und anschließend den Dienst normal starten.

| Variable oder Flag | Verhalten |
|---|---|
| `ADDR`, `-addr` | HTTP-Bind-Adresse, Standard `127.0.0.1:8080`. Das Flag hat Vorrang. |
| `DATA_DIR`, `-data` | Datenordner, Standard `./data` relativ zum Startverzeichnis. Das Flag hat Vorrang. |
| `SESSION_SECRET` | Signierschlüssel, beim Serverstart verpflichtend und mindestens 32 Zeichen lang. Ein Wechsel invalidiert die vorhandenen Sessions. |
| `TOKEN_PEPPER` | Eingabe in die Berechnung öffentlicher Token-Hashes. Beim Serverstart verpflichtend. Bei einem Upgrade den bisher tatsächlich verwendeten Wert übernehmen, auch wenn dieser bisher aus `SESSION_SECRET` abgeleitet wurde. Änderung ohne Datenmigration macht vorhandene Mappen- und QR-Links nicht mehr auflösbar. |
| `APP_URL` | Öffentliche Basis-URL, Standard `http://localhost:8080`. Eine gespeicherte Admin-Basis-URL hat Vorrang. |
| `MAPPENWERK_DEMO` | Wert `1` erlaubt das bekannte Demo-Konto ausschließlich bei Bindung an Loopback. Demo-Datenordner nie über einen öffentlichen Proxy weiterleiten. |
| `TRUST_LOCAL_PROXY` | Wert `1` erlaubt `X-Forwarded-Proto` und `X-Real-IP` von Loopback. Der Proxy muss beide Felder setzen beziehungsweise überschreiben und den öffentlichen Host weiterreichen. |
| `-purge-analytics-days N` | Entfernt Analytics-Ereignisse und inaktive Sitzungen älter als N Tage. Kontrolliert als einmaliges Wartungskommando ausführen. |
| `-seed` | Initialisiert eine Datenbank mit leerer Kontotabelle und beendet den Prozess. Erfordert `MAPPENWERK_DEMO=1`. |

Die Anwendung verwendet absolute Routen wie `/app`, `/m`, `/static` und `/fonts`. Für Betrieb hinter einem Proxy eine eigene HTTPS-Subdomain oder einen Host am URL-Wurzelpfad vorsehen. Ein Deployment unter einem Teilpfad wie `/site` benötigt zusätzliche Anpassungen oder eine überprüfte Proxy-Umschreibung. Eingebettete URLs in gedruckten Karten bleiben nach einem Domainwechsel erhalten.

## Speicherung und Veröffentlichungsfluss

`DATA_DIR/mappenwerk.db` ist die SQLite-Datenbank. SQLite läuft mit WAL, aktivierten Fremdschlüsseln, 5 Sekunden Busy-Timeout und maximal einer offenen Verbindung. `DATA_DIR/uploads/` enthält Profildateien, Belege und Druckartefakte. Öffentliche Dateien neuer Veröffentlichungen liegen versioniert unter `uploads/mappen/<token>/rev-*/`, darunter `index.html`, `docs/` und `refs/`. Anwenderbezogene Uploads liegen unter `uploads/p<profil-id>/`.

Beim Veröffentlichen erstellt der Handler einen JSON-fähigen Snapshot und rendert ihn zu HTML. HTML und Medien werden auf der Platte abgelegt, Metadaten und Hash in SQLite geschrieben. Der öffentliche Zugriff löst den Token-Hash auf und erwartet Status `published`. Bei fehlendem HTML kann der Handler aus dem gespeicherten Snapshot neu rendern. Die öffentlichen Medienhandler liefern nur freigegebene Inhalte aus der im Snapshot referenzierten Revision. Bei älteren Veröffentlichungen mit fehlenden Snapshot-Dateien muss die Mappe nach Kontrolle der Freigaben neu veröffentlicht werden.

Die Website erhält beim QR-Redirect den optionalen Parameter `qr` zur Ereigniszuordnung. Eine Rücknahme liefert für die HTML-Mappe `410 Gone`. Einzelne Medienrouten beantworten fehlende oder zurückgezogene Inhalte mit `404`. Der Besitz eines funktionierenden öffentlichen Links reicht für den Zugriff. Link und Empfängerdaten gehören daher in kontrollierte Verteilung und Log-Konfiguration.

### Datenmodell

| Tabellen | Zweck |
|---|---|
| `users`, `profiles` | Konto mit Passwort-Hash und Session-Version. Pro Konto ein Profil. |
| `app_settings` | Instanzweite Basis-URL und Aktualisierungsmetadaten. |
| `career_entries`, `references_entries`, `documents` | Sortierte Profilinhalte, Medien- und Dokumentpfade. |
| `publications` | Profil, öffentlicher Token und Hash, Status, Snapshot-JSON, HTML-Pfad und Veröffentlichungszeit. |
| `short_cards`, `qr_codes` | Druckserien, Format und Design sowie QR-Exemplare mit Verteilmetadaten. |
| `scan_events`, `page_sessions`, `document_events`, `dwell_beacons` | Scan-Zeit und Gerätezuordnung, Besucherkennung und aktive Zeit, Dokumentaktion und QR-Zuordnung. |
| `applications`, `application_proofs`, `cover_templates` | Bewerbungs- und Nachweisdaten, Anhänge sowie profilorientierte Textvorlagen. |

`internal/db/migrate.go` ist die Referenz für Spalten, Defaults, Indizes und Fremdschlüssel. Neue Datenbanken erhalten beim Start das aktuelle Schema. Bestehende Datenbanken werden durch additive Spaltenprüfungen ergänzt. Updates zuerst auf einer Kopie des vollständigen Datenbestands starten. SQLite-Schemaversion 2 wird über `PRAGMA user_version` markiert. Die Kontodaten und alle gespeicherten Uploads müssen dieselbe Wiederherstellungsversion haben.

### HTTP-Konventionen

Geschützte Routen erwarten das Cookie `mw_session`. Die signierte Session läuft nach zwölf Stunden ab. Beim Zugriff wird die Session-Version des Kontos mit SQLite abgeglichen. Der gewöhnliche Logout löscht das Browsercookie. Globaler Logout und Passwortwechsel nutzen die serverseitige Session-Version. Viele HTML-Formulare verwenden POST und kehren per `303 See Other` zur Oberfläche zurück.

`POST /api/dwell` akzeptiert JSON mit `publicationToken`, optionalem `qrToken`, `visitorSession`, `activeMsDelta` sowie optionalem `eventId` und `ended`. Neue Beacons führen eine Ereigniskennung zur Deduplizierung innerhalb von 24 Stunden. Unbeendete Sitzungen laufen nach 30 Minuten Inaktivität aus. Alternative Feldnamen sind `publication_token`, `qr_token`, `visitor` und `delta_ms`. Das Delta wird auf 0–60.000 ms pro Request begrenzt. Gültig dekodierte Requests erhalten in der Regel `204`, auch wenn kein aktiver Publikationsdatensatz gefunden wird. Dokumentrouten unterstützen `download=1` für Attachment und `qr` für die Zuordnung.

## Betrieb und Wiederherstellung

| Situation | Vorgehen |
|---|---|
| Erstes Deployment | Anwendung mit eigenem Dienstkonto, dauerhaftem Datenordner und festen Geheimnissen starten. Backend an Loopback binden. TLS am Proxy terminieren und dort das HTTPS-Forwarding-Headerfeld setzen. Produktive Erreichbarkeit erst nach Bearbeitung der Freigabeblocker im Audit aktivieren. |
| Routinemäßige Sicherung | Für eine einfache konsistente Gesamtsicherung den Dienst kontrolliert stoppen. Den gesamten Datenordner einschließlich eventuell vorhandener SQLite-Seitendateien und Uploads sichern. Konfiguration und Schlüssel getrennt geschützt sichern. Dienst danach wieder starten. |
| Wiederherstellung | Sicherung in separaten Ordner entpacken. Eigentümer und Berechtigungen prüfen. Mit kompatibler Binary, ursprünglichem Pepper und ursprünglicher Basis-URL als isolierte Instanz starten. Login, Mappe, alte QR-Links, Belege, Druck-PDFs und Analytics stichprobenartig prüfen. |
| Profil-ZIP | Export in Einstellungen enthält Profil-JSON, Werdegang, Referenzen, PDFs und vorhandene Foto-, Video- und Referenzmedien. Konten, Bewerbungen samt Belegen, Textvorlagen, publizierte Mappen, Druckserien und Analytics sind außerhalb dieses ZIP-Formats. Das Standard-QR-Logo des Profils wird mitgepackt. Der bestätigte Import prüft Metadaten und referenzierte Dateien, legt Medien vorab ab und ersetzt dann Profilbestandteile in einer SQLite-Transaktion. Alte Profildateien können nach erfolgreichem Import als nicht referenzierte Dateien im Datenordner verbleiben. |
| Update | Vorher Gesamtsicherung erstellen. Tests ausführen, anschließend Datenkopie mit neuer Binary öffnen und Kernabläufe prüfen. Bei Rollback die zugehörige Version von Binary und Datenbestand gemeinsam wiederherstellen. |
| `/health` antwortet, Mappe zeigt Renderfehler | `/ready` prüft zusätzlich Datenbank und Renderer-Initialisierung. Node-Verfügbarkeit im Dienst-`PATH`, Zugriff auf das temporäre Renderer-Verzeichnis und Serverlog prüfen. Nach erfolgreicher Korrektur neu publizieren und Medien prüfen. |
| Login funktioniert lokal, aber hinter Proxy unzuverlässig | Scheme, Secure-Cookie, Uhrzeit, stabilen Session-Schlüssel und gemeinsamen Rate-Limit-Bucket am Proxy prüfen. |
| Gedruckte Karten führen ins Leere | Aufgedruckte Domain und QR-Pause prüfen. Danach aktive Mappe, Token-Pepper und mögliche Regeneration der Druckserie prüfen. |
| Speicher wächst | SQLite, WAL, Uploads, Snapshots, temporäre Uploads und Backup-Aufbewahrung getrennt messen. Aufbewahrung und Löschung anhand der tatsächlichen betrieblichen Vorgaben festlegen. |

Die Instanz verarbeitet Kontakt-, Bewerbungs- und Nutzungsdaten. Gültige QR-Redirects speichern rohe Scanereignisse mit User-Agent und Geräteklasse. Beacons erfassen aktive Zeit mit gehashter Besucherkennung. Vorschau, Bots, Netzwerkabbrüche und wiederholte Scans beeinflussen Rohereignisse und ausgewertete Sitzungen unterschiedlich. Dokumentzugriffe erzeugen Ereignisse. Vor dem öffentlichen Einsatz die eingebauten Rechtstexte, tatsächliche Betreiberangaben, Proxy-Logs und Aufbewahrung gemeinsam gegen den vorgesehenen Betrieb prüfen.

## Wartung und Freigabeprüfung

Go-Tests verwenden temporäre SQLite-Bestände beziehungsweise HTTP-Handler im Prozess. Die Mappen-Smoke-Tests benötigen Node. Für eine Releaseprüfung zusätzlich mit echten Browsern auf Desktop und Mobilgeräten prüfen, ob Login und Logout, Profilmedien, Vorschau, Veröffentlichung, Rotation, Rücknahme, ein real gedruckter QR-Code, Belege, CSV-Import in das Zielprogramm sowie vollständiger Restore funktionieren. Mit isolierten Testdaten testen.

## Routenreferenz

Die folgende Tabelle übernimmt Methode, Pfad, Handler und Schutz unmittelbar aus `internal/web/server.go`. `HEAD` wird bei `GET`-Mustern vom Go-Router mitbedient.

| Methode | Pfad | Zugriff | Handler |
|---|---|---|---|
| GET | `/static/` | Öffentlich | `Dateiserver` |
| GET | `/fonts/` | Öffentlich | `Dateiserver` |
| GET | `/health` | Öffentlich | `Healthcheck` |
| GET | `/ready` | Öffentlich | `handleReady` |
| GET | `/{$}` | Öffentlich | `handleHome` |
| GET | `/login` | Öffentlich | `handleLoginGet` |
| POST | `/login` | Öffentlich | `handleLoginPost` |
| POST | `/logout` | Session | `handleLogout` |
| GET | `/impressum` | Öffentlich | `handleImpressum` |
| GET | `/datenschutz` | Öffentlich | `handleDatenschutz` |
| GET | `/app` | Session | `handleDashboard` |
| GET | `/app/profil` | Session | `handleProfileGet` |
| POST | `/app/profil` | Session | `handleProfilePost` |
| POST | `/app/profil/photo` | Session | `handlePhotoUpload` |
| POST | `/app/profil/photo/delete` | Session | `handlePhotoDelete` |
| POST | `/app/profil/video` | Session | `handleVideoUpload` |
| POST | `/app/profil/video/delete` | Session | `handleVideoDelete` |
| GET | `/app/media/photo` | Session | `handleMediaPhoto` |
| GET | `/app/media/video` | Session | `handleMediaVideo` |
| GET | `/app/media/ref/{id}` | Session | `handleMediaRef` |
| GET | `/app/media/doc/{id}` | Session | `handleMediaDoc` |
| GET | `/app/media/qr-logo` | Session | `handleMediaQRLogo` |
| POST | `/app/career` | Session | `handleCareerAdd` |
| POST | `/app/career/update` | Session | `handleCareerUpdate` |
| POST | `/app/career/delete` | Session | `handleCareerDelete` |
| POST | `/app/career/reorder` | Session | `handleCareerReorder` |
| POST | `/app/refs` | Session | `handleRefAdd` |
| POST | `/app/refs/update` | Session | `handleRefUpdate` |
| POST | `/app/refs/delete` | Session | `handleRefDelete` |
| POST | `/app/refs/logo` | Session | `handleRefLogo` |
| POST | `/app/docs` | Session | `handleDocUpload` |
| POST | `/app/docs/delete` | Session | `handleDocDelete` |
| POST | `/app/docs/rename` | Session | `handleDocRename` |
| POST | `/app/docs/reorder` | Session | `handleDocReorder` |
| GET | `/app/mappe` | Session | `handleMappeGet` |
| GET | `/app/mappe/veroeffentlichen` | Session | `handleMappePublishGet` · leitet zum Editor auf der Hauptseite weiter |
| POST | `/app/mappe/settings` | Session | `handleMappeSettings` |
| POST | `/app/mappe/preview` | Session | `handleMappePreview` |
| POST | `/app/mappe/publish` | Session | `handlePublish` |
| POST | `/app/mappe/rotate` | Session | `handleRotate` |
| POST | `/app/mappe/unpublish` | Session | `handleUnpublish` |
| GET | `/app/kurzinfos` | Session | `handleKurzinfosGet` |
| POST | `/app/kurzinfos` | Session | `handleKurzinfoCreate` |
| POST | `/app/kurzinfos/generate` | Session | `handleKurzinfoGenerate` |
| POST | `/app/kurzinfos/delete` | Session | `handleKurzinfoDelete` |
| GET | `/app/kurzinfos/{id}/pdf` | Session | `handleKurzinfoPDF` |
| POST | `/app/kurzinfos/preview` | Session | `handleKurzinfoPreview` |
| POST | `/app/kurzinfos/qr-style` | Session | `handleQRStyleSave` |
| GET | `/app/qr` | Session | `handleQRGet` |
| POST | `/app/qr` | Session | `handleQRCreate` |
| POST | `/app/qr/update` | Session | `handleQRUpdate` |
| POST | `/app/qr/delete` | Session | `handleQRDelete` |
| GET | `/app/qr/{id}/svg` | Session | `handleQRSVG` |
| GET | `/app/bewerbungen` | Session | `handleApplicationsGet` |
| POST | `/app/bewerbungen` | Session | `handleApplicationCreate` |
| POST | `/app/bewerbungen/update` | Session | `handleApplicationUpdate` |
| POST | `/app/bewerbungen/delete` | Session | `handleApplicationDelete` |
| POST | `/app/bewerbungen/proof` | Session | `handleApplicationProofUpload` |
| POST | `/app/bewerbungen/proof/delete` | Session | `handleApplicationProofDelete` |
| GET | `/app/bewerbungen/proof/{id}` | Session | `handleApplicationProofView` |
| GET | `/app/bewerbungen/export.csv` | Session | `handleApplicationsCSV` |
| GET | `/app/bewerbungen/vorlagen` | Session | `handleApplicationTemplatesGet` |
| POST | `/app/bewerbungen/vorlagen` | Session | `handleApplicationTemplateCreate` |
| POST | `/app/bewerbungen/vorlagen/update` | Session | `handleApplicationTemplateUpdate` |
| POST | `/app/bewerbungen/vorlagen/delete` | Session | `handleApplicationTemplateDelete` |
| GET | `/app/bewerbungen/kalender` | Session | `handleApplicationCalendarGet` |
| GET | `/app/bewerbungen/medien` | Session | `handleApplicationMediaGet` |
| GET | `/app/analytics` | Session | `handleAnalytics` |
| GET | `/app/analytics/export.csv` | Session | `handleAnalyticsCSV` |
| GET | `/app/analytics/export-sessions.csv` | Session | `handleAnalyticsSessionsCSV` |
| GET | `/app/analytics/export-events.csv` | Session | `handleAnalyticsEventsCSV` |
| GET | `/app/settings` | Session | `handleSettingsGet` |
| POST | `/app/settings/password` | Session | `handlePasswordPost` |
| POST | `/app/settings/account` | Session | `handleAccountPost` |
| POST | `/app/settings/logout-all` | Session | `handleLogoutAll` |
| POST | `/app/settings/onboarding` | Session | `handleOnboarding` |
| POST | `/app/settings/base-url` | Admin-Session | `handleBaseURL` |
| GET | `/app/settings/backup` | Session | `handleBackupExport` |
| POST | `/app/settings/backup` | Session | `handleBackupImport` |
| GET | `/m/{token}` | Öffentlicher Token | `handlePublicMappe` |
| GET | `/m/{token}/photo` | Öffentlicher Token | `handlePublicPhoto` |
| GET | `/m/{token}/video` | Öffentlicher Token | `handlePublicVideo` |
| GET | `/m/{token}/doc/{id}` | Öffentlicher Token | `handlePublicDoc` |
| GET | `/m/{token}/ref/{id}` | Öffentlicher Token | `handlePublicRef` |
| GET | `/m/{token}/vcard` | Öffentlicher Token | `handlePublicVCard` |
| GET | `/q/{token}` | Öffentlicher Token | `handleQRRedirect` |
| POST | `/api/dwell` | Öffentlich | `handleDwell` |
