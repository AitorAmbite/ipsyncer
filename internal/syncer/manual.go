package syncer

import (
	"context"
	"errors"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

var ErrNoSyncTarget = errors.New("no DNS target to synchronize")

type manualSync struct {
	revision int64
	running  bool
}

// RequestSync queues one check for the target displayed by the caller.
func (s *Service) RequestSync(ctx context.Context, zoneID, recordID string, revision int64) error {
	cfg, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		return err
	}
	if cfg.Target == nil {
		return ErrNoSyncTarget
	}
	if cfg.Target.ZoneID != zoneID || cfg.Target.RecordID != recordID || cfg.TargetRevision != revision {
		return store.ErrConflict
	}
	if cfg.InvalidReason != "" {
		return cloudflare.ErrInvalidRecord
	}
	if _, _, err := s.zoneConfig(ctx, zoneID); err != nil {
		return err
	}
	if err := s.rateLimited(); err != nil {
		return err
	}

	s.manualMu.Lock()
	defer s.manualMu.Unlock()
	if s.manual == nil || s.manual.revision < cfg.TargetRevision {
		s.manual = &manualSync{revision: cfg.TargetRevision}
		s.notify()
	}
	return nil
}

func (s *Service) ManualStatus(revision int64) string {
	s.manualMu.Lock()
	defer s.manualMu.Unlock()
	if s.manual == nil || s.manual.revision != revision {
		return ""
	}
	if s.manual.running {
		return "running"
	}
	return "queued"
}

func (s *Service) startManual(revision int64, ready bool) bool {
	s.manualMu.Lock()
	defer s.manualMu.Unlock()
	if s.manual == nil || s.manual.revision > revision {
		return false
	}
	if !ready || s.manual.revision < revision {
		s.manual = nil
		return false
	}
	s.manual.running = true
	return true
}

func (s *Service) finishManual(revision int64) {
	s.manualMu.Lock()
	defer s.manualMu.Unlock()
	if s.manual != nil && s.manual.revision == revision {
		s.manual = nil
	}
}
