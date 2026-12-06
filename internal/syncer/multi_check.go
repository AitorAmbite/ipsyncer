package syncer

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"time"
)

func (s *Service) checkTargets(ctx context.Context, targets []store.WatchedTarget, integration store.CloudflareConfig, manual bool) error {
	kind := "periodic"
	if manual {
		kind = "manual"
	}
	cycle, err := store.StartCycle(ctx, s.db, kind, len(targets))
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(cleanup, "UPDATE sync_collection SET status='interrupted',finished_at=? WHERE cycle_id=? AND status='running'", time.Now().UTC().Format(time.RFC3339Nano), cycle)
	}()
	ip, ipErr := s.publicIP(ctx)
	for _, t := range targets {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		result := store.SyncResult{}
		checkErr := ipErr
		if ipErr == nil {
			result.PublicIP = ip.String()
		}
		if checkErr == nil && t.InvalidReason != "" {
			result.Reason = t.InvalidReason
			result.Status = "error"
		}
		if checkErr == nil && result.Reason == "" {
			checkCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
			token, tokenErr := integration.Token(s.key)
			checkErr = tokenErr
			if checkErr == nil {
				checkErr = s.rateLimited()
			}
			if checkErr == nil && !includesZone(integration, t.ZoneID) {
				result.Reason = "zone_out_of_scope"
				result.Status = "error"
			}
			if checkErr == nil && result.Reason == "" {
				var record cloudflare.DNSRecord
				record, checkErr = s.cf.Record(checkCtx, token, t.ZoneID, t.RecordID)
				s.recordRateLimit(checkErr)
				if checkErr == nil && record.Name != t.Name {
					checkErr = cloudflare.ErrInvalidRecord
				}
				if checkErr == nil {
					result.Status = "unchanged"
					if record.Content != ip.String() {
						checkErr = s.acquire(checkCtx)
						if checkErr == nil {
							current, e := store.LoadTarget(checkCtx, s.db, t.Revision)
							checkErr = e
							found := e == nil && current.InvalidReason == "" && current.Name == t.Name
							if errors.Is(e, sql.ErrNoRows) {
								checkErr = errSuperseded
							}
							currentCF, e := store.LoadCloudflare(checkCtx, s.db)
							if checkErr == nil {
								checkErr = e
							}
							if checkErr == nil && (!found || !bytes.Equal(currentCF.Nonce, integration.Nonce) || !includesZone(currentCF, t.ZoneID)) {
								checkErr = errSuperseded
							}
							if checkErr == nil {
								checkErr = s.rateLimited()
							}
							if checkErr == nil {
								checkErr = s.cf.UpdateContent(checkCtx, token, t.ZoneID, t.RecordID, t.Name, ip)
								s.recordRateLimit(checkErr)
								var upstream *cloudflare.APIError
								if errors.As(checkErr, &upstream) && (upstream.Status == 0 || upstream.Status >= 500) {
									checkErr = errWriteUnconfirmed
								}
							}
							s.release()
						}
						if checkErr == nil {
							result.Status = "updated"
						}
					}
				}
			}
			cancel()
		}
		if errors.Is(checkErr, errSuperseded) {
			if _, err = s.db.ExecContext(ctx, "UPDATE sync_collection SET target_count=target_count-1 WHERE cycle_id=?", cycle); err != nil {
				return err
			}
			continue
		}
		if checkErr != nil {
			result.Status = "error"
			result.Reason = checkError(checkErr)
		}
		result.CheckedAt = time.Now().UTC()
		if err = s.acquire(ctx); err != nil {
			return err
		}
		currentCF, e := store.LoadCloudflare(ctx, s.db)
		if e == nil && bytes.Equal(currentCF.Nonce, integration.Nonce) {
			e = store.SaveTargetResult(ctx, s.db, t.Revision, currentCF.Version, cycle, !manual, result)
		} else if e == nil {
			_, e = s.db.ExecContext(ctx, "UPDATE sync_collection SET target_count=target_count-1 WHERE cycle_id=?", cycle)
		}
		s.release()
		if e != nil {
			return e
		}
	}
	return store.FinishCycle(ctx, s.db, cycle)
}
