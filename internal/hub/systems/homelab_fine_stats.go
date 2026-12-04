package systems

// Homelab-Erweiterung (psIQos/beszel, HL-159): feine Messwerte für die Zeitbereiche 5 und 15 Minuten.
//
// Der Hub holt die Werte sonst nur einmal pro Minute. Zusätzlich fragt dieser Worker alle Systeme, die gerade
// erreichbar sind, alle fineInterval ab und legt das Ergebnis in die eigene Tabelle stats_fine. Die
// Beszel-Tabellen (system_stats, container_stats) bleiben unverändert, damit Upstream-Migrationen nicht
// kollidieren. Der Agent führt seine Deltas (CPU, Netz, Platten, Container) je Abfrage-Intervall getrennt,
// der zusätzliche Takt verfälscht also die Minutenwerte nicht.

import (
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"github.com/henrygd/beszel/internal/common"
)

const (
	// FineStatsCollection ist die Tabelle für die feinen Werte (Migration homelab_stats_fine).
	FineStatsCollection = "stats_fine"
	// fineInterval ist der Abstand der feinen Abfragen.
	fineInterval = 10 * time.Second
	// fineRetention ist die Aufbewahrung, etwas länger als der größte Bereich (15 min).
	fineRetention = 16 * time.Minute
	// fineCleanupEvery: alte Werte jede Minute löschen (6 × 10 s).
	fineCleanupEvery = 6
)

// fineFetching merkt sich Systeme mit laufender feiner Abfrage, damit ein langsamer Agent nicht mehrfach
// gleichzeitig gefragt wird.
var fineFetching sync.Map

// startFineStatsWorker startet den Worker. Er endet mit dem Kontext des SystemManagers.
func (sm *SystemManager) startFineStatsWorker() {
	go func() {
		ticker := time.NewTicker(fineInterval)
		defer ticker.Stop()
		for n := 1; ; n++ {
			select {
			case <-sm.ctx.Done():
				return
			case <-ticker.C:
				sm.fetchFineStats()
				if n%fineCleanupEvery == 0 {
					sm.deleteOldFineStats()
				}
			}
		}
	}()
}

// fetchFineStats fragt alle erreichbaren Systeme einmal ab, jedes in einer eigenen Goroutine.
func (sm *SystemManager) fetchFineStats() {
	for _, sys := range sm.systems.GetAll() {
		if sys.GetStatus() != up {
			continue
		}
		if _, busy := fineFetching.LoadOrStore(sys.Id, true); busy {
			continue
		}
		go func(sys *System) {
			defer fineFetching.Delete(sys.Id)
			sm.saveFineStats(sys)
		}(sys)
	}
}

func (sm *SystemManager) saveFineStats(sys *System) {
	data, err := sys.fetchDataFromAgent(common.DataRequestOptions{CacheTimeMs: uint16(fineInterval / time.Millisecond)})
	if err != nil || data == nil {
		return
	}
	sanitizeNilEntries(data)
	migrateDeprecatedFields(data, false)

	collection, err := sm.hub.FindCachedCollectionByNameOrId(FineStatsCollection)
	if err != nil {
		sm.hub.Logger().Error("stats_fine fehlt", "err", err)
		return
	}
	record := core.NewRecord(collection)
	record.Set("system", sys.Id)
	record.Set("stats", data.Stats)
	if len(data.Containers) > 0 {
		record.Set("containers", data.Containers)
	}
	if err := sm.hub.SaveNoValidate(record); err != nil {
		sm.hub.Logger().Error("stats_fine speichern", "system", sys.Id, "err", err)
	}
}

// deleteOldFineStats löscht Werte, die älter als fineRetention sind.
func (sm *SystemManager) deleteOldFineStats() {
	cutoff := time.Now().UTC().Add(-fineRetention).Format(types.DefaultDateLayout)
	_, err := sm.hub.DB().NewQuery("DELETE FROM " + FineStatsCollection + " WHERE created < {:cutoff}").
		Bind(dbx.Params{"cutoff": cutoff}).Execute()
	if err != nil {
		sm.hub.Logger().Error("stats_fine aufräumen", "err", err)
	}
}
