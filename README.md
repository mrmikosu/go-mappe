# Mappenwerk / go-mappe

Mappenwerk verbindet Bewerberprofil, öffentliche Mappe, QR-Druckkarten und Bewerbungsverwaltung. Der private Arbeitsbereich erfasst Nachweise, Vorlagen und Termine. Öffentliche Mappen und QR-Codes lassen sich aktualisieren und zurückziehen.

- [Projektdokumentation](docs/go-mappe-projektdokumentation.md) mit lokalem Start, Konfiguration, Bedienung, Datenmodell, Betrieb, Wiederherstellung und HTTP-Routen.
- [Ist-Audit](docs/go-mappe-ist-audit.md) mit Freigabebewertung, Codebelegen, Maßnahmen und Abnahmekriterien.

Für Entwicklung und Tests sind Go ab 1.22 und Node.js im PATH erforderlich. Der Demo-Seed gehört in einen separaten Datenordner.

```bash
go build -o mappenwerk .
go test -count=1 ./...
go vet ./...
```
