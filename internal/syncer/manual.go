package syncer

import (
	"context"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

var ErrNoSyncTarget = errors.New("no DNS target to synchronize")
var ErrManualBusy = errors.New("another manual synchronization is pending")

type manualSync struct {
	revision int64
	running  bool
}

func (s *Service) RequestSync(ctx context.Context, zoneID, recordID string, revision int64) error {
	c, err := store.LoadTargets(ctx, s.db)
	if err != nil {
		return err
	}
	found := false
	for _, t := range c.Targets {
		if t.Revision == revision && t.ZoneID == zoneID && t.RecordID == recordID {
			if t.InvalidReason != "" {
				return cloudflare.ErrInvalidRecord
			}
			found = true
		}
	}
	if !found {
		return store.ErrConflict
	}
	if _, _, err = s.zoneConfig(ctx, zoneID); err != nil {
		return err
	}
	if err = s.rateLimited(); err != nil {
		return err
	}
	s.manualMu.Lock()
	defer s.manualMu.Unlock()
	if s.manual != nil && s.manual.revision != revision {
		return ErrManualBusy
	}
	if s.manual == nil {
		s.manual = &manualSync{revision: revision}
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
	if s.manual == nil || s.manual.revision != revision {
		return false
	}
	if !ready {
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
