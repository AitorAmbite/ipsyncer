package syncer

import (
	"context"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func (s *Service) AddTarget(ctx context.Context, t store.Target, revision, generation int64) (store.WatchedTarget, int64, error) {
	cfg, token, err := s.zoneConfig(ctx, t.ZoneID)
	if err != nil {
		return store.WatchedTarget{}, 0, err
	}
	if err = s.rateLimited(); err != nil {
		return store.WatchedTarget{}, 0, err
	}
	record, err := s.cf.Record(ctx, token, t.ZoneID, t.RecordID)
	s.recordRateLimit(err)
	if err != nil {
		return store.WatchedTarget{}, 0, err
	}
	if record.Name != t.Name {
		return store.WatchedTarget{}, 0, store.ErrConflict
	}
	if err = s.acquire(ctx); err != nil {
		return store.WatchedTarget{}, 0, err
	}
	defer s.release()
	saved, revision, err := store.AddTarget(ctx, s.db, t, revision, cfg.Version, generation)
	if err == nil {
		s.notify()
	}
	return saved, revision, err
}
func (s *Service) RemoveTarget(ctx context.Context, t store.Target, generation int64) (int64, error) {
	if err := s.acquire(ctx); err != nil {
		return 0, err
	}
	defer s.release()
	revision, err := store.RemoveTarget(ctx, s.db, t, generation)
	if err == nil {
		s.notify()
	}
	return revision, err
}
