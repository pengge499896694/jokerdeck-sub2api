package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

// History reads the durable payment ledger, so refunds and charges always match
// settlement and never perform a second balance deduction.
type PaidHealthProbeHistoryRecord struct {
	ID        string    `json:"id"`
	GroupID   int64     `json:"group_id"`
	GroupName string    `json:"group_name"`
	Status    string    `json:"status"`
	Tokens    int64     `json:"tokens"`
	Reserved  float64   `json:"reserved"`
	Charged   float64   `json:"charged"`
	Refunded  float64   `json:"refunded"`
	CreatedAt time.Time `json:"created_at"`
}

type PaidHealthProbeHistory struct {
	Items        []PaidHealthProbeHistoryRecord `json:"items"`
	Total        int64                          `json:"total"`
	Page         int                            `json:"page"`
	PageSize     int                            `json:"page_size"`
	TotalCharged float64                        `json:"total_charged"`
	TotalTokens  int64                          `json:"total_tokens"`
}

type PaidHealthProbeHistoryFilter struct {
	Pagination pagination.PaginationParams
	GroupID    int64
	Start      *time.Time
	End        *time.Time
}

func (s *AccountHealthMonitorService) ListPaidProbeHistory(ctx context.Context, userID int64, filter PaidHealthProbeHistoryFilter) (*PaidHealthProbeHistory, error) {
	if userID <= 0 {
		return nil, infraerrors.Forbidden("PAID_PROBE_HISTORY_FORBIDDEN", "user authentication is required")
	}
	if s.payments == nil {
		return nil, infraerrors.BadRequest("PAID_PROBE_UNAVAILABLE", "paid probes are unavailable")
	}
	return s.payments.ListHistory(ctx, userID, filter)
}
