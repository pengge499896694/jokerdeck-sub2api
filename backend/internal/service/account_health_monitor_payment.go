package service

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
)

const healthProbeFeeMultiplier = 1.05

type healthPaidContextKey struct{}

type PaidHealthProbeRequest struct {
	ID        string   `json:"id"`
	GroupID   int64    `json:"group_id"`
	Models    []string `json:"models"`
	MaxCharge float64  `json:"max_charge"`
	Confirmed bool     `json:"confirmed"`
}
type PaidHealthProbeQuote struct {
	GroupID    int64    `json:"group_id"`
	Models     []string `json:"models"`
	Accounts   int      `json:"accounts"`
	Tests      int      `json:"tests"`
	FeePercent int      `json:"fee_percent"`
	Note       string   `json:"note"`
}
type PaidHealthProbePayment struct {
	ID          string          `json:"id"`
	UserID      int64           `json:"-"`
	GroupID     int64           `json:"group_id"`
	Fingerprint string          `json:"-"`
	Status      string          `json:"status"`
	Reserved    float64         `json:"reserved"`
	Cost        float64         `json:"cost"`
	Fee         float64         `json:"fee"`
	Charged     float64         `json:"charged"`
	Result      json.RawMessage `json:"result"`
}
type HealthProbePaymentRepository interface {
	ListHistory(context.Context, int64, PaidHealthProbeHistoryFilter) (*PaidHealthProbeHistory, error)
	Reserve(context.Context, *PaidHealthProbePayment) (bool, error)
	Settle(context.Context, *PaidHealthProbePayment) error
	Get(context.Context, string, int64) (*PaidHealthProbePayment, error)
	Recover(context.Context) ([]int64, error)
	Revenue(context.Context) (float64, float64, error)
}
type paidHealthProbePlan struct {
	payment *PaidHealthProbePayment
	models  map[int64][]string
}

func (s *AccountHealthMonitorService) paidPlan(ctx context.Context, group Group, requested []string) (*PaidHealthProbeQuote, map[int64][]string, error) {
	config, state, err := s.read(ctx)
	if err != nil {
		return nil, nil, err
	}
	known := map[int64][]string{}
	for _, g := range state.Groups {
		if g.ID == group.ID {
			for _, a := range g.Accounts {
				for _, m := range a.Models {
					known[a.ID] = append(known[a.ID], m.ModelID)
				}
			}
		}
	}
	accounts, err := s.accounts.ListByGroup(ctx, group.ID)
	if err != nil {
		return nil, nil, err
	}
	wanted := map[string]bool{}
	for _, m := range requested {
		wanted[strings.TrimSpace(m)] = true
	}
	if len(wanted) > 300 {
		return nil, nil, infraerrors.BadRequest("INVALID_PROBE_MODELS", "select at most 300 models")
	}
	all := map[string]bool{}
	plans := map[int64][]string{}
	tests := 0
	for _, a := range accounts {
		if a.Status == StatusDisabled || (!a.Schedulable && !accountHealthAutoDisabled(&a)) || (a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now())) {
			continue
		}
		models := known[a.ID]
		for _, model := range observedAccountModels(a, nil) {
			models = append(models, model.ModelID)
		}
		if group.ModelAllowlistEnabled() {
			for _, model := range group.ModelAllowlist.Models {
				if accountWithoutHealthIsolation(&a).IsModelSupported(model) {
					models = append(models, model)
				}
			}
		}
		mapped := 0
		for model := range accountWithoutHealthIsolation(&a).GetModelMapping() {
			if !strings.Contains(model, "*") {
				models = append(models, model)
				mapped++
			}
		}
		// A user can start the first probe without waiting for an administrator's
		// scan. Discovery reads model metadata and does not send generation requests.
		if mapped == 0 && s.discover != nil {
			discoveryCtx, cancel := context.WithTimeout(ctx, time.Duration(config.TimeoutSeconds)*time.Second)
			discovered, discoverErr := s.discover(discoveryCtx, &a)
			cancel()
			if discoverErr == nil {
				models = append(models, discovered...)
			}
		}
		for _, m := range uniqueHealthModels(models) {
			if !group.ModelAllowlist.Allows(m) || healthProbeMediaModel(m) || s.pricing == nil {
				continue
			}
			p := s.pricing.GetIdentifiedModelPricing(accountHealthProbeUpstreamModel(&a, m))
			if p == nil || p.TokenPricingAbsent {
				continue
			}
			all[m] = true
			if len(wanted) == 0 || wanted[m] {
				plans[a.ID] = append(plans[a.ID], m)
				tests++
			}
		}
	}
	for model := range wanted {
		if !all[model] {
			return nil, nil, infraerrors.BadRequest("INVALID_PROBE_MODELS", "model is unavailable for paid probing in this group")
		}
	}
	models := []string{}
	for model := range all {
		models = append(models, model)
	}
	sort.Strings(models)
	if tests == 0 {
		return nil, nil, infraerrors.BadRequest("NO_PRICED_PROBE_MODELS", "no priced text models are available; wait for an administrator scan or configure model mappings and prices")
	}
	return &PaidHealthProbeQuote{GroupID: group.ID, Models: models, Accounts: len(plans), Tests: tests, FeePercent: 5, Note: "Only your confirmed maximum is reserved. Actual reported usage is charged plus 5%; unused balance is returned. Unknown usage is not estimated for billing. Media models are excluded."}, plans, nil
}

func (s *AccountHealthMonitorService) QuotePaidProbe(ctx context.Context, group Group, models []string) (*PaidHealthProbeQuote, error) {
	quote, _, err := s.paidPlan(ctx, group, models)
	return quote, err
}

func (s *AccountHealthMonitorService) RunPaidProbe(ctx context.Context, userID int64, group Group, request PaidHealthProbeRequest) (*PaidHealthProbePayment, error) {
	if s.payments == nil {
		return nil, infraerrors.BadRequest("PAID_PROBE_UNAVAILABLE", "paid probes are unavailable")
	}
	parsed, err := uuid.Parse(request.ID)
	if err != nil || parsed.String() != request.ID || !request.Confirmed || request.MaxCharge < .01 || request.MaxCharge > 10 || math.IsNaN(request.MaxCharge) || math.IsInf(request.MaxCharge, 0) {
		return nil, infraerrors.BadRequest("INVALID_PAID_PROBE", "confirm the charge and provide a UUID and maximum of 0.01–10 balance units")
	}
	request.Models = uniqueHealthModels(request.Models)
	request.MaxCharge = QuantizeUsageBillingAmount(request.MaxCharge)
	data, _ := json.Marshal(struct {
		GroupID   int64
		Models    []string
		MaxCharge float64
	}{group.ID, request.Models, request.MaxCharge})
	fingerprint := HashUsageRequestPayload(data)
	if saved, getErr := s.payments.Get(ctx, request.ID, userID); getErr == nil {
		if saved.Fingerprint != fingerprint {
			return nil, infraerrors.Conflict("PAID_PROBE_CONFLICT", "request ID was already used for different parameters")
		}
		return saved, nil
	} else if !infraerrors.IsNotFound(getErr) {
		return nil, getErr
	}
	_, plans, err := s.paidPlan(ctx, group, request.Models)
	if err != nil {
		return nil, err
	}
	p := &PaidHealthProbePayment{ID: request.ID, UserID: userID, GroupID: group.ID, Fingerprint: fingerprint, Status: "reserved", Reserved: request.MaxCharge, Result: json.RawMessage(`{}`)}
	plan := &paidHealthProbePlan{payment: p, models: plans}
	if err = s.startScan(ctx, true, group.ID, plan); err != nil {
		return nil, err
	}
	return p, nil
}

func healthProbeSettlement(p *PaidHealthProbePayment, usage HealthProbeUsage) {
	p.Cost = QuantizeUsageBillingAmount(math.Max(0, usage.CostUSD))
	p.Charged = QuantizeUsageBillingAmount(math.Min(p.Reserved, p.Cost*healthProbeFeeMultiplier))
	p.Fee = QuantizeUsageBillingAmount(math.Max(0, p.Charged-math.Min(p.Cost, p.Charged)))
}

func (s *AccountHealthMonitorService) invalidateProbeBalance(id int64) {
	if s.invalidateBalance == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.invalidateBalance(ctx, id); err != nil {
		logger.LegacyPrintf("service.account_health_monitor", "invalidate probe balance: %v", err)
	}
}
func (s *AccountHealthMonitorService) settleProbePayment(p *PaidHealthProbePayment) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = s.payments.Settle(ctx, p)
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		logger.LegacyPrintf("service.account_health_monitor", "settle paid probe %s: %v", p.ID, err)
	}
	s.invalidateProbeBalance(p.UserID)
}
func (s *AccountHealthMonitorService) GetPaidProbe(ctx context.Context, id string, userID int64) (*PaidHealthProbePayment, error) {
	if s.payments == nil {
		return nil, infraerrors.BadRequest("PAID_PROBE_UNAVAILABLE", "paid probes are unavailable")
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, infraerrors.BadRequest("INVALID_PAID_PROBE", "invalid probe identifier")
	}
	return s.payments.Get(ctx, id, userID)
}
