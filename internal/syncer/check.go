package syncer

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/netip"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

var errSuperseded = errors.New("synchronization configuration changed")

func (s *Service) check(ctx context.Context, cfg store.SyncConfig, integration store.CloudflareConfig) error {
	cycle, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	result, err := s.checkRecord(cycle, cfg, integration)
	if errors.Is(err, errSuperseded) || ctx.Err() != nil {
		return nil
	}
	result.CheckedAt = time.Now().UTC()
	if err != nil {
		result.Status = "error"
		result.Reason = checkError(err)
	}
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer s.release()
	current, err := store.LoadCloudflare(ctx, s.db)
	if err != nil {
		return err
	}
	// Revalidation changes diagnostic metadata while retaining the credential and its scope.
	if !bytes.Equal(current.Nonce, integration.Nonce) {
		return nil
	}
	if result.Reason == "record_unavailable" {
		return store.BlockSyncTarget(ctx, s.db, cfg.TargetRevision, current.Version, result)
	}
	return store.SaveSyncResult(ctx, s.db, cfg.TargetRevision, current.Version, result)
}

func (s *Service) checkRecord(ctx context.Context, cfg store.SyncConfig, integration store.CloudflareConfig) (store.SyncResult, error) {
	var result store.SyncResult
	target := cfg.Target
	token, err := integration.Token(s.key)
	if err != nil {
		return result, err
	}
	if err := s.rateLimited(); err != nil {
		return result, err
	}
	ip, err := s.publicIP(ctx)
	if err != nil {
		return result, err
	}
	result.PublicIP = ip.String()
	record, err := s.cf.Record(ctx, token, target.ZoneID, target.RecordID)
	s.recordRateLimit(err)
	if err != nil {
		return result, err
	}
	if record.Name != target.Name {
		return result, cloudflare.ErrInvalidRecord
	}
	if record.Content == result.PublicIP {
		result.Status = "unchanged"
		return result, nil
	}
	if err := s.updateRecord(ctx, cfg, integration.Nonce, token, ip); err != nil {
		return result, err
	}
	result.Status = "updated"
	return result, nil
}

func (s *Service) updateRecord(ctx context.Context, cfg store.SyncConfig, nonce []byte, token string, ip netip.Addr) error {
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer s.release()
	current, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		return err
	}
	if current.TargetRevision != cfg.TargetRevision {
		return errSuperseded
	}
	integration, err := store.LoadCloudflare(ctx, s.db)
	if err != nil {
		return err
	}
	if !bytes.Equal(integration.Nonce, nonce) || !includesZone(integration, cfg.Target.ZoneID) {
		return errSuperseded
	}
	if err := s.rateLimited(); err != nil {
		return err
	}
	err = s.cf.UpdateContent(ctx, token, cfg.Target.ZoneID, cfg.Target.RecordID, cfg.Target.Name, ip)
	s.recordRateLimit(err)
	var upstream *cloudflare.APIError
	if errors.As(err, &upstream) && (upstream.Status == 0 || upstream.Status >= 500) {
		return errWriteUnconfirmed
	}
	return err
}

var errWriteUnconfirmed = errors.New("DNS write unconfirmed")

func checkError(err error) string {
	switch {
	case errors.Is(err, errPublicIP):
		return "public_ip_unavailable"
	case errors.Is(err, store.ErrProtection):
		return "configuration_unavailable"
	case errors.Is(err, errWriteUnconfirmed):
		return "write_unconfirmed"
	case errors.Is(err, cloudflare.ErrInvalidRecord):
		return "record_unavailable"
	}
	var upstream *cloudflare.APIError
	if errors.As(err, &upstream) {
		switch upstream.Status {
		case http.StatusNotFound:
			return "record_unavailable"
		case http.StatusUnauthorized, http.StatusForbidden:
			return "cloudflare_access_denied"
		case http.StatusTooManyRequests:
			return "rate_limited"
		}
	}
	return "temporary"
}
