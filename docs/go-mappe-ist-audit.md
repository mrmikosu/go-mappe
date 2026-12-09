# Ist-Audit · Mappenwerk / go-mappe

Stand 9. Dezember 2026 · Branch `main` · Basiscommit `18fc7dc` · geprüft wurde der lokale Arbeitsstand einschließlich der vorhandenen Änderungen und neuen Quelldateien.

## Bearbeitungsstand nach dem Audit

| Befund | Umsetzung |
|---|---|
| A01 | Öffentliche Medien und vCard prüfen Sektion und freigegebenen Snapshot. Direkter Zugriff auf ausgeblendete bzw. neu hinzugefügte Dateien wurde im Handler-Test geprüft. |
| A02 | Sicherer Standard-Bind, explizite Schlüssel, separates Bootstrap-Kommando und abgegrenzter lokaler Demo-Modus. |
| A03 | ZIP-Version und Dateien werden vor Änderung validiert. Staging und Datenbanktransaktion schützen den bisherigen Stand. Test mit fehlendem Archivmedium. |
| A04 | Publikationen werden als Revision vorbereitet. Rendererfehler brechen ab, Rotation erfolgt transaktional. Test mit fehlendem Medium und weiter gültigem altem Snapshot. |
| A05 | Druckdateien entstehen vor atomarer Datenbankumschaltung. Bestehende QR-Token und Verteilinformationen bleiben bei der Neugenerierung erhalten. Integrationstest für PDF, SVG, Verlauf, Logo und fehlerhafte Bearbeitung. |
| A06 | Größenlimits für HTTP-Requests und Archive, Zeitlimits für Server und Node, begrenzte Logo-Bildgröße. |
| A07 | Prüfung von Origin und Fetch-Metadaten, atomare lokale Login-Limits und expliziter Vertrauensmodus für ein Loopback-Proxy. |
| A08 | CSV-Writer mit Semikolon und Behandlung potenzieller Tabellenformeln. |
| A09 | Scan erst bei verfügbarem Ziel, Dokumentereignis nach Öffnung, transaktionale Sitzungszuordnung, Beacon-Deduplizierung und expliziter Befehl für Analytics-Aufbewahrung. |
| A10 | Readiness, SQLite-Schemamarke, CI-Ablauf und Wiederherstellungsverfahren. Eine Wiederherstellungsprobe mit tatsächlicher Betriebsumgebung bleibt vor Freigabe offen. |

Zusätzlich wurden die Veröffentlichungseinstellungen samt Desktop- und Mobilvorschau in `/app/mappe` integriert und das QR-Design pro Druckserie ergänzt. Die alte URL der Veröffentlichungseinstellungen führt direkt zum neuen Abschnitt.

## Ergebnis des ursprünglichen Audits

**Für eine öffentliche Freigabe zurückstellen.** Die vorhandenen Go-Tests und `go vet` sind grün. Die Freigabeprüfung ergibt dennoch zwei vorrangige Risiken für personenbezogene Daten und Wiederherstellung. Dazu kommen inkonsistente Veröffentlichungs- und Druckkartenstände bei Fehlern. Für den Ist-Bericht wurden Anwendungscode und Produktivdaten nicht verändert.

| Priorität | Befund | Auswirkung |
|---|---|---|
| P0 | A01 · Publikationssichtbarkeit wird in öffentlichen Endpunkten nicht durchgesetzt | Inhalte können trotz ausgeblendeter Sektion oder erst nach der Veröffentlichung hinzugefügt über den bestehenden Link erreichbar sein. |
| P0 | A02 · Dokumentierter Startpfad mit Demo-Zugang und festem Session-Fallback | Wer den beschriebenen Demo-Start öffentlich betreibt, riskiert unberechtigten Kontozugriff. |
| P1 | A03 · Profilimport verändert Daten vor vollständiger Prüfung | Ein unvollständiges Archiv kann einen bereits vorhandenen Datenbestand teilweise ersetzen. |
| P1 | A04 · Publikation und Renderfehler | Bereits verteilte Links können eine Fehlerseite oder unvollständige Medien zeigen. |
| P1 | A05 · Druckkartenregeneration ersetzt QR-Identitäten vor erfolgreicher Erstellung | Bereits gedruckte Karten können ungültig werden. |
| P1 | A06 · Request-, Upload- und Archivgrenzen fehlen | Große oder langsame Eingaben belasten Arbeitsspeicher, temporären Speicher und Plattenplatz. |
| P1 | A07 · Login und Zustandsänderungen am Proxy | Nutzer können ein gemeinsames Login-Limit teilen. Der POST-Schutz beruht primär auf Cookie-Regeln. |
| P2 | A08 · CSV ist für Tabellenprogramme und Sonderzeichen fehleranfällig | Einträge können falsch importiert oder als Formeln interpretiert werden. |
| P2 | A09 · Analytics misst rohe Ereignisse mit uneinheitlicher Fehlerbehandlung | Scans, Aufenthaltsdauer und Dokumentzahlen können von tatsächlichen Besuchen abweichen. |
| P2 | A10 · Betriebs- und Wiederanlaufprüfung fehlen im Repository | Ein grüner Healthcheck zeigt nicht, dass Rendern, Produktschema und Datensicherung einsatzbereit sind. |

P0 blockiert den öffentlichen Start. P1 vor regulärer Nutzung beheben. P2 nach Schließung der Freigabeblocker einplanen.

## Befunde und Abnahme

| ID | Codebeleg und Ursache | Abhilfe und Abnahmekriterium |
|---|---|---|
| A01 | `internal/web/handlers_mappe.go`, `buildSnapshot`, `persistPublish`, `handlePublicPhoto/Video/Doc/Ref/VCard`. Die Sektionen steuern die Darstellung. Beim Publizieren werden alle vorhandenen Medien kopiert. Öffentliche Handler prüfen den Publikationsstatus und fallen teils auf aktuelle Profildaten zurück. Die vCard übernimmt Kontaktfelder und Adresse ohne Prüfung der Kontaktsektion. | Sichtbarkeit und freigegebene Medien-IDs als Bestandteil der Veröffentlichung speichern und zentral durchsetzen. Alte Snapshots kontrolliert migrieren. Abnahme mit ausgeblendeten Medien und Kontakten sowie Medien, die erst nach Veröffentlichung hinzugefügt wurden. Für diese darf ein gültiger alter Link keine Inhalte mehr ausliefern. |
| A02 | `main.go`, `internal/seed/michael.go`, ursprüngliches `README.md`. Bind-Default `:8080`, fester Dev-Session-Schlüssel bei fehlender Konfiguration, festes Seed-Konto mit Admin-Rechten. Der Seed kann bestehende Zugangsdaten beziehungsweise Profilbestandteile neu setzen. | Produktivstart mit fehlendem Schlüssel ablehnen. Einrichtung und Demo-Bestand trennen, produktives Konto über einen eindeutigen Bootstrap-Prozess provisionieren. Abnahme mit Leerkonfiguration, Platzhalterwerten, frischem Produktivbestand und regulärem Neustart. |
| A03 | `internal/backup/backup.go`, `Export`, `Import`, `addFile`, `copyZip`. Fehlende Exportdateien werden übersprungen. Der Import akzeptiert jede Version ungleich null und löscht Altbestand vor Validierung aller Medien. Diverse Datei- und Datenbankfehler werden verworfen. Die Exportdatenstruktur umfasst nur einen Teil des App-Bestands. | Archivschema und unterstützte Version strikt prüfen. Medien prüfen und in ein Staging-Verzeichnis schreiben. DB-Änderungen transaktional ausführen und Dateiumschaltung mit Rückfallpfad koordinieren. Ein defektes oder inkompatibles Archiv muss Profil und Dateien unverändert lassen. Ein Export mit fehlender referenzierter Datei muss fehlschlagen. |
| A04 | `internal/web/handlers_mappe.go`, `persistPublish`. Beim Aktualisieren wird das aktive Snapshot-Verzeichnis vor dem Neubau entfernt. Kopierfehler werden ignoriert. `internal/mappe/render.go` wandelt Node-Fehler in Fehler-HTML um, das genauso gespeichert werden kann wie eine gültige Mappe. `internal/mappe/bridge.go` nutzt einen festen temporären Pfad und startet Node ohne eigenen Timeout. | Versioniertes privates Staging, Fehler bis zum Handler weitergeben, Renderer zeitlich begrenzen, Snapshot erst nach vollständiger Prüfung aktivieren. Bei Renderfehler, fehlendem Medium und parallelem Publizieren muss die zuvor veröffentlichte Version vollständig erreichbar bleiben. |
| A05 | `internal/web/handlers_kurzinfo_qr.go`, `handleKurzinfoGenerate`. Löscht bisherige QR-Datensätze und den Serienordner, erstellt neue Token, verwirft Fehler bei PNG/SVG und aktualisiert den Serienzustand ohne Fehlerauswertung. | SVG, PNG und PDF vollständig vorbereiten. Bestehende QR-Token beim erneuten Druck beibehalten, wenn der Nutzer dieselbe Serie neu ausgibt. Expliziten Ersatz als getrennte Aktion modellieren. Fehler während der Generierung dürfen vorhandene Artefakte und QR-Links nicht beschädigen. |
| A06 | `internal/web/handlers_settings.go`, `handlers_profile.go`, `handlers_applications.go` und `handlers_mappe.go`. Multipart-Argumente begrenzen die Speicherpufferung, nicht die Gesamtgröße. Schreib- und Entpackpfade verwenden `io.Copy` ohne Gesamtbudget. Dwell dekodiert einen JSON-Body ohne vorgelagertes Größenlimit. `main.go` setzt Header- und Idle-Timeout. | Requestlimits je Route, Dateilimits, Ausgabebudget beim Entpacken, Zeitlimits und kontrollierte Fehlermeldungen umsetzen. Abnahme mit regulären Medien, zu großen Dateien, unterbrochenen Uploads und übergroßen Archiven. Temporäre Dateien dürfen nach Fehlern nicht liegen bleiben. |
| A07 | `internal/web/handlers_auth.go`, `clientIP` und `allowLogin`, `internal/auth/auth.go`, `internal/web/server.go`. Die Login-IP kommt aus `RemoteAddr`. Das prozesslokale Kontingent von 20 Versuchen pro 15 Minuten verwendet getrennte Lese- und Schreiboperationen. Das Secure-Attribut berücksichtigt `X-Forwarded-Proto`. In der Routenverkettung ist kein zentraler Herkunftscheck oder CSRF-Token sichtbar. | Vertrauenswürdige Proxy-Grenze und konsistentes Rate-Limit definieren. Schreibende Formulare und Login mit geprüftem Origin beziehungsweise CSRF-Schutz versehen. Abnahme hinter tatsächlichem Proxy mit parallelen Versuchen, zwei Clients und fremder Origin. |
| A08 | `internal/web/handlers_kurzinfo_qr.go`, `writeAnalyticsCSV`, sowie `handlers_applications.go`, `handleApplicationsCSV`. Go-String-Escaping über `strconv.Quote` wird als CSV-Escaping verwendet. Nutzereingaben werden unverändert als Zellen ausgegeben. | Standard-CSV-Writer mit Semikolon als Feldtrenner. Exportregeln für Formelauswertung festlegen. Unicode, Anführungszeichen, Zeilenumbrüche und Anfangszeichen in Parser und Ziel-Tabellenprogramm testen. |
| A09 | `handleQRRedirect` zählt vor der Prüfung eines verfügbaren Ziels. `handlePublicDoc` protokolliert vor der Dateiauslieferung. `handleDwell` begrenzt ein einzelnes Delta auf 60 Sekunden, übernimmt Besucherkennung und verwirft Speicherfehler. | Rohereignisse und ausgewertete Besuche definieren. Fehlende Ziele und fehlgeschlagene Dateien getrennt ausweisen. Beacon-Validierung, Begrenzung, Duplikatbehandlung und Löschfrist festlegen. Die Kennzahlen gegen einen vorbereiteten Ereignisbestand prüfen. |
| A10 | `/health` antwortet statisch. `internal/db/migrate.go` erzeugt Tabellen und ergänzt ausgewählte Spalten ohne eigenständige Versionshistorie. Im geprüften Projektbaum fehlen eine CI-Konfiguration und ein vollständiger Betriebs-Restore-Test. | Readiness für Datenbank und Renderer, Upgrade-Test mit historischer Datenbank, dokumentierte Datensicherung und Wiederherstellungsprobe sowie CI für Go und Node einführen. |

## Prüfprotokoll

- `go test -count=1 ./...` und `go vet ./...` erfolgreich mit Go 1.27.0 auf macOS/arm64 und Node 26.7.0. Der Schreibschutz des Standard-Buildcaches wurde durch einen temporären `GOCACHE` umgangen.
- Bestandstests decken sieben Mappenlayouts, PDF-Vorlagen und Zeichensatzkonvertierung, QR-Grafik, ZIP-Pfadnormalisierung, Bewerbungsabläufe, Dwell und Dokumentzuordnung, vCard sowie Rücknahme ab.
- Die Anwendung ließ sich bauen und erreichte mit leerem temporärem Datenbestand den Serverstart. Der Sandbox-Schutz verweigerte das Binden des lokalen TCP-Ports. HTTP-Verhalten wurde über die vorhandenen Handler-Tests geprüft. Ein zusätzlicher Browser- oder Live-Proxy-Test steht aus.
- Die Befunde sind überwiegend aus Quellcode abgeleitet. Ungeprüft bleiben reales Deployment, historische Produktivdaten, Browserdarstellung, physische QR-Lesbarkeit, Lastgrenzen und die Rechtsbewertung der tatsächlichen Datenverarbeitung.

## Reihenfolge zur Freigabe

1. A01 und A02 schließen und Änderungen mit synthetischen Konten, Medien und Veröffentlichungen prüfen.
2. A03 bis A07 schließen. Für Updates und Wiederanlauf mindestens einen Fehler während Dateikopie, Rendering, Archivimport und Serienerzeugung simulieren.
3. A08 bis A10 bearbeiten und die öffentliche Kette vom Druck-QR über HTTPS bis zur Mappe, Dokumentauslieferung und Rücknahme unter tatsächlichen Betriebsbedingungen abnehmen.
