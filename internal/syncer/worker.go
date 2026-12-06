package syncer

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/store"
)

// Run owns the only synchronization loop in this process.
func (s *Service) Run(ctx context.Context) {
	var ticks <-chan time.Time
	stop := func() {}
	defer func() { stop() }()
	var previousRevision, previousIntegration int64 = -1, -1
	due := true
	for ctx.Err() == nil {
		cfg, err := store.LoadSyncConfig(ctx, s.db)
		integration, integrationErr := store.LoadCloudflare(ctx, s.db)
		if err != nil || (integrationErr != nil && !errors.Is(integrationErr, sql.ErrNoRows)) {
			if ctx.Err() == nil {
				log.Print("no se pudo leer la configuración de sincronización")
			}
			stop()
			ticks, stop = s.after(5 * time.Second)
		} else {
			ready := cfg.Target != nil && cfg.InvalidReason == "" && len(s.key) == 32 && includesZone(integration, cfg.Target.ZoneID)
			manual := s.startManual(cfg.TargetRevision, ready)
			switch {
			case !ready:
				stop()
				ticks = nil
				due = true
			case due || manual || cfg.ScheduleRevision != previousRevision || integration.Version != previousIntegration:
				stop()
				previousRevision, previousIntegration = cfg.ScheduleRevision, integration.Version
				if err := s.check(ctx, cfg, integration); err != nil && ctx.Err() == nil {
					log.Print("no se pudo guardar el resultado de sincronización")
				}
				if manual {
					s.finishManual(cfg.TargetRevision)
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
