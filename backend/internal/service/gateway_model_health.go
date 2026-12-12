package service

import (
	"context"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type GatewayModelHealth struct {
	ID        string     `json:"id"`
	Status    string     `json:"status"`
	Source    string     `json:"source,omitempty"`
	CheckedAt *time.Time `json:"checked_at,omitempty"`
}

// This projection reads only the caller's group and never sends provider probes.
func (s *GatewayService) GetModelHealth(ctx context.Context, groupID *int64, platform string, ids []string) ([]GatewayModelHealth, error) {
	accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, groupID, domain.ConcretePlatformIDs(), s.cfg.SimpleModeGroupIsolationEnabled())
	if err != nil {
		return nil, err
	}
	result := make([]GatewayModelHealth, 0, len(ids))
	for _, id := range ids {
		item := GatewayModelHealth{ID: id, Status: "unknown"}
		var latest time.Time
		claimed, usable := false, false
		for i := range accounts {
			a := &accounts[i]
			if platform != "" && platform != PlatformComposite && a.Platform != platform && !mixedListingAccountAllowed(platform, a) {
				continue
			}
			if !accountWithoutHealthIsolation(a).IsModelSupported(id) {
				continue
			}
			claimed = true
			if a.IsHealthProbeModelBlocked(id) {
				continue
			}
			usable = true
			for _, observed := range observedAccountModels(*a, nil) {
				if !strings.EqualFold(observed.ModelID, id) || observed.Skipped || observed.Attempts == 0 || time.Since(observed.CheckedAt) >= time.Hour {
					continue
				}
				if healthProbeMediaModel(id) && !observed.Healthy && observed.Source != "real_request" {
					continue
				}
				// A successful route remains useful even if another route failed.
				if item.Status == "available" && !observed.Healthy {
					continue
				}
				if observed.CheckedAt.After(latest) || observed.Healthy && item.Status != "available" {
					latest = observed.CheckedAt
					item.CheckedAt = &latest
					item.Source = observed.Source
					item.Status = "recent_failure"
					if observed.Healthy {
						item.Status = "available"
					}
				}
			}
		}
		if claimed && !usable {
			item.Status = "isolated"
		}
		result = append(result, item)
	}
	return result, nil
}
