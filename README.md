# Beszel, Homelab-Fork

Fork von [henrygd/beszel](https://github.com/henrygd/beszel) für ein privates Homelab. Für Beszel selbst bitte das
Original verwenden.

| Branch | Inhalt |
|---|---|
| `homelab-ci` (Standard) | nur diese Datei und die Workflows |
| `homelab` | ein Beszel-Release plus die eigenen Commits, daraus wird das Image gebaut |
| `main` | unveränderter Stand von Upstream zum Zeitpunkt des Forks |

Die Workflows liegen getrennt vom Code, weil Actions mit dem eingebauten Token keine Workflow-Dateien pushen dürfen.
So kann der automatische Umzug `homelab` neu schreiben, ohne Workflow-Dateien anzufassen.

## Änderungen auf `homelab`

- **Zeitbereiche 5 und 15 Minuten** in den Diagrammen. Beim Öffnen aus gespeicherten 10-Sekunden-Werten gefüllt,
  danach live mit Sekundenwerten weiter (wie „1 Minute“).
- **Tabelle `stats_fine`**: Der Hub fragt alle erreichbaren Systeme zusätzlich alle 10 s ab und speichert System- und
  Container-Werte 16 Minuten (`internal/hub/systems/homelab_fine_stats.go`, Migration
  `internal/migrations/1792900000_homelab_stats_fine.go`). Die Beszel-Tabellen bleiben unverändert, damit
  Upstream-Migrationen nicht kollidieren. Die Agents bleiben offiziell: Sie führen ihre Deltas je Abfrage-Intervall
  getrennt, die Minutenwerte bleiben also richtig.

Eigene Stellen im Upstream-Code sind mit `homelab` bzw. `HL-159` kommentiert.

## Automatik

- **`homelab-sync.yml`** (montags 04:17 UTC): neuestes stabiles Release `vX.Y.Z` bestimmen, eigene Commits per Rebase
  darauf setzen, Hub-Tests und Oberflächen-Build, `homelab` pushen, Tag `homelab-vX.Y.Z-1`, Image
  `ghcr.io/psiqos/beszel:X.Y.Z-homelab.1` bauen. Bei Fehlern ein Issue mit Label `homelab-sync`.
- **`homelab-image.yml`**: baut das Hub-Image (nur `linux/amd64`) aus einem Ref, auch von Hand:
  `gh workflow run homelab-image.yml -R psIQos/beszel -f ref=homelab-v0.21.2-2`
- Ausgerollt wird nicht automatisch. Eine Wache im Homelab meldet neue Images und offene Issues.

GitHub schaltet Zeitpläne nach 60 Tagen ohne Aktivität ab. Die Wache im Homelab vergleicht deshalb selbst das neueste
Beszel-Release mit dem neuesten Image und meldet, wenn der Umzug ausbleibt. Wieder einschalten:
`gh workflow enable homelab-sync.yml -R psIQos/beszel`.

## Von Hand umziehen (z. B. nach einem Issue)

```sh
git fetch upstream --tags
git switch homelab && git rebase --onto vX.Y.Z v<alt>      # Konflikte lösen
docker run --rm -v "$PWD":/app -w /app golang:alpine sh -c 'mkdir -p internal/site/dist && touch internal/site/dist/index.html && go test -tags "testing no_ui" ./internal/hub/... ./internal/records/...'
(cd internal/site && npm install && npm run build) && git checkout -- internal/site
git push --force-with-lease origin homelab
git tag homelab-vX.Y.Z-1 && git push origin homelab-vX.Y.Z-1
gh workflow run homelab-image.yml -R psIQos/beszel -f ref=homelab-vX.Y.Z-1
```

Eigene Änderung ohne neues Release: Commit auf `homelab`, Tag `homelab-vX.Y.Z-<n+1>`, Image wie oben.

## Zurück zum offiziellen Image

Wieder `henrygd/beszel:<version>` verwenden. Die Tabelle `stats_fine` bleibt ungenutzt liegen (unter 1 MB) und kann im
PocketBase-Admin gelöscht werden.
