package syncer

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

var (
	ErrNotConfigured   = errors.New("Cloudflare is not configured")
	ErrZoneOutOfScope  = errors.New("zone is outside the configured scope")
	ErrInvalidInterval = errors.New("invalid synchronization interval")
)

type Service struct {
	db       *sql.DB
	cf       *cloudflare.Client
	key      []byte
	ipClient *http.Client
	gate     chan struct{}
	wake     chan struct{}
	after    func(time.Duration) (<-chan time.Time, func())

	rateMu     sync.Mutex
	retryAfter time.Time

	manualMu sync.Mutex
	manual   *manualSync
}

func New(db *sql.DB, cf *cloudflare.Client, key []byte) *Service {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Service{
		db: db, cf: cf, key: key,
		ipClient: &http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		gate: make(chan struct{}, 1), wake: make(chan struct{}, 1),
		after: func(wait time.Duration) (<-chan time.Time, func()) {
			timer := time.NewTimer(wait)
			return timer.C, func() { timer.Stop() }
		},
	}
}

func (s *Service) acquire(ctx context.Context) error {
	select {
	case s.gate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) release() { <-s.gate }

func (s *Service) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) SetInterval(ctx context.Context, minutes int64) error {
	if minutes <= 0 || minutes > store.MaxIntervalMinutes {
		return ErrInvalidInterval
	}
	updated, err := store.SaveSyncInterval(ctx, s.db, minutes)
	if updated {
		s.notify()
	}
	return err
}

func includesZone(cfg store.CloudflareConfig, zoneID string) bool {
	for _, zone := range cfg.Zones {
		if zone.ID == zoneID {
			return true
		}
	}
	return false
}

func (s *Service) zoneConfig(ctx context.Context, zoneID string) (store.CloudflareConfig, string, error) {
	cfg, err := store.LoadCloudflare(ctx, s.db)
	if errors.Is(err, sql.ErrNoRows) || len(s.key) != 32 {
		return cfg, "", ErrNotConfigured
	}
	if err != nil {
		return cfg, "", err
	}
	if !includesZone(cfg, zoneID) {
		return cfg, "", ErrZoneOutOfScope
	}
	token, err := cfg.Token(s.key)
	return cfg, token, err
}

func (s *Service) Records(ctx context.Context, zoneID, query string, page int) ([]cloudflare.DNSRecord, int, error) {
	_, token, err := s.zoneConfig(ctx, zoneID)
	if err != nil {
		return nil, 0, err
	}
	if err := s.rateLimited(); err != nil {
		return nil, 0, err
	}
	records, pages, err := s.cf.ListRecords(ctx, token, zoneID, query, page)
	s.recordRateLimit(err)
	return records, pages, err
}

func (s *Service) SetTarget(ctx context.Context, target *store.Target) (*store.Target, error) {
	var version, revision int64
	if target != nil {
		settings, err := store.LoadSyncConfig(ctx, s.db)
		if err != nil {
			return nil, err
		}
		revision = settings.TargetRevision
		cfg, token, err := s.zoneConfig(ctx, target.ZoneID)
		if err != nil {
			return nil, err
		}
		if err := s.rateLimited(); err != nil {
			return nil, err
		}
		record, err := s.cf.Record(ctx, token, target.ZoneID, target.RecordID)
		s.recordRateLimit(err)
		if err != nil {
			return nil, err
		}
		if record.Name != target.Name {
			return nil, store.ErrConflict
		}
		target = &store.Target{ZoneID: target.ZoneID, RecordID: record.ID, Name: record.Name}
		version = cfg.Version
	}
	if err := s.acquire(ctx); err != nil {
		return nil, err
	}
	defer s.release()
	updated, err := store.SaveSyncTarget(ctx, s.db, target, version, revision)
	if updated {
		s.notify()
	}
	return target, err
}

func (s *Service) SaveCloudflare(ctx context.Context, cred cloudflare.Credential, zones []cloudflare.Zone, result cloudflare.Result, version int64) error {
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer s.release()
	err := store.SaveCloudflare(ctx, s.db, s.key, cred, zones, result, version)
	if err == nil {
		s.notify()
	}
	return err
}

func (s *Service) UpdateCloudflareValidation(ctx context.Context, result cloudflare.Result, version int64) error {
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer s.release()
	return store.UpdateCloudflareValidation(ctx, s.db, result, version)
}

func (s *Service) rateLimited() error {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	if time.Now().Before(s.retryAfter) {
		return &cloudflare.APIError{Status: http.StatusTooManyRequests, RetryAfter: s.retryAfter}
	}
	return nil
}

func (s *Service) recordRateLimit(err error) {
	var upstream *cloudflare.APIError
	if errors.As(err, &upstream) && upstream.Status == http.StatusTooManyRequests {
		s.rateMu.Lock()
		if upstream.RetryAfter.After(s.retryAfter) {
			s.retryAfter = upstream.RetryAfter
		}
		s.rateMu.Unlock()
	}
}
