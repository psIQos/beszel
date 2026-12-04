# Homelab-Fork von Beszel

Fork von [henrygd/beszel](https://github.com/henrygd/beszel) für ein privates Homelab. Die Änderungen liegen als
Commits auf dem Branch `homelab`, der auf einem Upstream-Release-Tag aufsetzt. Betrieb und Ausrollen sind im
privaten Homelab-Repo dokumentiert (HL-159).

## Änderungen

- **Zeitbereiche 5 und 15 Minuten** in den Diagrammen. Beim Öffnen werden sie aus gespeicherten 10-Sekunden-Werten
  gefüllt, danach laufen sie live mit Sekundenwerten weiter (wie „1 Minute“).
- **Tabelle `stats_fine`**: Der Hub fragt alle erreichbaren Systeme zusätzlich alle 10 s ab und speichert System- und
  Container-Werte 16 Minuten lang (`internal/hub/systems/homelab_fine_stats.go`, Migration
  `internal/migrations/1792900000_homelab_stats_fine.go`). Die Beszel-Tabellen bleiben unverändert, damit
  Upstream-Migrationen nicht kollidieren. Der Agent bleibt das offizielle Image: Er führt seine Deltas je
  Abfrage-Intervall getrennt, die Minutenwerte bleiben also richtig.

Alle eigenen Stellen im Upstream-Code sind mit `homelab` bzw. `HL-159` kommentiert.

## Image

Workflow `.github/workflows/homelab-image.yml`, nur Hub, nur `linux/amd64`. Tag `homelab-v<upstream>-<n>` baut
`ghcr.io/psiqos/beszel:<upstream>-homelab.<n>`. Die Upstream-Workflows sind im Fork per `gh workflow disable`
abgeschaltet.

## Auf ein neues Beszel-Release umziehen

```sh
git fetch upstream --tags
git rebase --onto vX.Y.Z v<alt> homelab      # eigene Commits auf das neue Release setzen
docker run --rm -v "$PWD":/app -w /app golang:alpine go test -tags "testing no_ui" ./internal/hub/... ./internal/records/...
(cd internal/site && npm install && npm run build) && git checkout -- internal/site/src/locales internal/site/package-lock.json
git push -f origin homelab
git tag homelab-vX.Y.Z-1 && git push origin homelab-vX.Y.Z-1
```

Liegt upstream eine Migration mit höherer Nummer als `1792900000`, ist das kein Problem: PocketBase merkt sich
angewendete Migrationen nach Dateinamen.

## Zurück zum offiziellen Image

Einfach wieder `henrygd/beszel:<version>` verwenden. Die Tabelle `stats_fine` bleibt dann ungenutzt in der Datenbank
liegen (wenige MB) und kann im PocketBase-Admin gelöscht werden.
