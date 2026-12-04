package migrations

// Homelab-Erweiterung (psIQos/beszel, HL-159): eigene Tabelle für die feinen Werte der Zeitbereiche 5 und
// 15 Minuten (internal/hub/systems/homelab_fine_stats.go). Eigene Tabelle statt neuer Typen in system_stats,
// damit Upstream-Migrationen an den Beszel-Tabellen nicht mit dieser Änderung kollidieren.

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		if _, err := app.FindCollectionByNameOrId("stats_fine"); err == nil {
			return nil
		}
		systems, err := app.FindCollectionByNameOrId("systems")
		if err != nil {
			return err
		}
		collection := core.NewBaseCollection("stats_fine")
		collection.Fields.Add(
			&core.RelationField{Name: "system", CollectionId: systems.Id, MaxSelect: 1, Required: true, CascadeDelete: true},
			&core.JSONField{Name: "stats", MaxSize: 2_000_000, Required: true},
			&core.JSONField{Name: "containers", MaxSize: 2_000_000},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		collection.AddIndex("idx_stats_fine_system_created", false, "`system`, `created`", "")
		collection.AddIndex("idx_stats_fine_created", false, "`created`", "")
		// Leseregel setzt hub/collections.go wie für system_stats (nur Nutzer des Systems)
		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("stats_fine")
		if err != nil {
			return nil
		}
		return app.Delete(collection)
	})
}
