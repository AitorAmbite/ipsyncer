package syncer

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"log"
	"time"
)

func (s *Service) Run(ctx context.Context) {
	var ticks <-chan time.Time
	stop := func() {}
	defer func() { stop() }()
	var previousRevision, previousIntegration int64 = -1, -1
	due := true
	for ctx.Err() == nil {
		cfg, err := store.LoadSyncConfig(ctx, s.db)
		collection, e := store.LoadTargets(ctx, s.db)
		integration, ie := store.LoadCloudflare(ctx, s.db)
		if err != nil || e != nil || (ie != nil && !errors.Is(ie, sql.ErrNoRows)) {
			log.Print("no se pudo leer configuración de sincronización")
			stop()
			ticks, stop = s.after(5 * time.Second)
		} else {
			ready := false
			for _, t := range collection.Targets {
				if t.InvalidReason == "" && includesZone(integration, t.ZoneID) && len(s.key) == 32 {
					ready = true
				}
			}
			var manualTarget *store.WatchedTarget
			s.manualMu.Lock()
			if s.manual != nil {
				for _, t := range collection.Targets {
					if t.Revision == s.manual.revision && t.InvalidReason == "" && includesZone(integration, t.ZoneID) {
						v := t
						manualTarget = &v
					}
				}
				if manualTarget == nil {
					s.manual = nil
				}
			}
			s.manualMu.Unlock()
			switch {
			case !ready:
				stop()
				ticks = nil
				due = true
			case manualTarget != nil || due || cfg.ScheduleRevision != previousRevision || integration.Version != previousIntegration:
				stop()
				previousRevision, previousIntegration = cfg.ScheduleRevision, integration.Version
				targets := collection.Targets
				manual := manualTarget != nil
				if manual {
					targets = []store.WatchedTarget{*manualTarget}
					s.startManual(manualTarget.Revision, true)
				}
				if err = s.checkTargets(ctx, targets, integration, manual); err != nil && ctx.Err() == nil {
					log.Print("no se pudo guardar resultado de sincronización")
				}
				if manual {
					s.finishManual(manualTarget.Revision)
				}
				ticks, stop = s.after(time.Duration(cfg.IntervalMinutes) * time.Minute)
				due = false
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			due = true
		case <-s.wake:
		}
	}
}
