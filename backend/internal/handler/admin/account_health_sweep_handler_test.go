package admin

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// --- stubs ---------------------------------------------------------------

type handlerSweepRepo struct {
	mu    sync.Mutex
	sweep *service.AccountHealthSweep
	items []service.AccountHealthSweepItem
}

func (r *handlerSweepRepo) CreateSweep(_ context.Context, s *service.AccountHealthSweep) (*service.AccountHealthSweep, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s.ID = 7
	r.sweep = s
	return s, nil
}

func (r *handlerSweepRepo) GetSweep(_ context.Context, _ int64) (*service.AccountHealthSweep, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sweep == nil {
		return nil, service.ErrAccountHealthSweepNotFound
	}
	copyOf := *r.sweep
	return &copyOf, nil
}

func (r *handlerSweepRepo) UpdateSweep(_ context.Context, s *service.AccountHealthSweep) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copyOf := *s
	r.sweep = &copyOf
	return nil
}

func (r *handlerSweepRepo) ListItems(_ context.Context, _ int64) ([]service.AccountHealthSweepItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]service.AccountHealthSweepItem, len(r.items))
	copy(out, r.items)
	return out, nil
}

func (r *handlerSweepRepo) SaveItem(_ context.Context, item *service.AccountHealthSweepItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, *item)
	return nil
}

func (r *handlerSweepRepo) RecoverInterruptedSweeps(context.Context, string) (int64, error) {
	return 0, nil
}
func (r *handlerSweepRepo) DeleteSweepsBefore(context.Context, time.Time) (int64, error) {
	return 0, nil
}

type handlerAccountRepo struct {
	service.AccountRepository
	accounts  map[int64]*service.Account
	deleted   []int64
	runProbes func(ctx context.Context, accountID int64, modelID string) (*service.ScheduledTestResult, error)
}

func (r *handlerAccountRepo) ListByGroup(context.Context, int64) ([]service.Account, error) {
	out := make([]service.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		out = append(out, *account)
	}
	return out, nil
}

func (r *handlerAccountRepo) GetByIDs(_ context.Context, ids []int64) ([]*service.Account, error) {
	out := make([]*service.Account, 0, len(ids))
	for _, id := range ids {
		if account, ok := r.accounts[id]; ok {
			out = append(out, account)
		}
	}
	return out, nil
}

func (r *handlerAccountRepo) SetSchedulable(context.Context, int64, bool) error { return nil }

func (r *handlerAccountRepo) Delete(_ context.Context, id int64) error {
	r.deleted = append(r.deleted, id)
	return nil
}

func (r *handlerAccountRepo) ListShadowsByParent(context.Context, int64) ([]*service.Account, error) {
	return nil, nil
}

func newSweepRouter(t *testing.T) (*gin.Engine, *service.AccountHealthSweepService, *handlerSweepRepo, *handlerAccountRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	sweepRepo := &handlerSweepRepo{}
	accountRepo := &handlerAccountRepo{
		accounts: map[int64]*service.Account{
			1: {ID: 1, Name: "bad", Platform: service.PlatformOpenAI, Status: service.StatusActive, Schedulable: true},
		},
	}
	svc := service.NewAccountHealthSweepService(sweepRepo, accountRepo, nil, nil)
	svc.SetProbeForTest(func(ctx context.Context, accountID int64, modelID string) (*service.ScheduledTestResult, error) {
		return &service.ScheduledTestResult{
			Status:       "failed",
			ErrorMessage: "API returned 403: forbidden",
			HTTPStatus:   403,
		}, nil
	})

	handler := NewAccountHealthSweepHandler(svc)
	router := gin.New()
	router.POST("/accounts/health-sweep", handler.Create)
	router.GET("/accounts/health-sweep/:id", handler.Get)
	router.POST("/accounts/health-sweep/:id/apply", handler.Apply)
	return router, svc, sweepRepo, accountRepo
}

func doSweepJSON(t *testing.T, router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	return rec
}

// --- tests ---------------------------------------------------------------

func TestHealthSweepHandlerCreateRejectsMissingGroup(t *testing.T) {
	router, _, _, _ := newSweepRouter(t)
	rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", `{}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHealthSweepHandlerCreateUsesAccountSelection(t *testing.T) {
	router, _, repo, accounts := newSweepRouter(t)
	accounts.accounts[2] = &service.Account{ID: 2, Name: "selected", Platform: service.PlatformOpenAI, Status: service.StatusActive, Schedulable: true}
	rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", `{"group_id":3,"account_ids":[2],"account_model_ids":{"2":"gpt-test"}}`)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 7)
		return current != nil && current.Status == service.HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)
	items, err := repo.ListItems(context.Background(), 7)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, int64(2), items[0].AccountID)
}

func TestHealthSweepHandlerCreateRejectsEmptyOrForeignSelection(t *testing.T) {
	for _, body := range []string{`{"group_id":3,"account_ids":[]}`, `{"group_id":3,"account_ids":[99]}`} {
		router, _, repo, _ := newSweepRouter(t)
		rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", body)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Nil(t, repo.sweep)
	}
}

func TestHealthSweepHandlerRejectsInvalidSweepID(t *testing.T) {
	router, _, _, _ := newSweepRouter(t)
	rec := doSweepJSON(t, router, http.MethodGet, "/accounts/health-sweep/abc", "")
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHealthSweepHandlerApplyDryRunDoesNotDelete(t *testing.T) {
	router, _, sweepRepo, accountRepo := newSweepRouter(t)

	rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", `{"group_id":3}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	// Wait for the async sweep to reach a terminal state.
	require.Eventually(t, func() bool {
		current, _ := sweepRepo.GetSweep(context.Background(), 7)
		return current != nil && current.Status == service.HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	rec = doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep/7/apply",
		`{"verdict":"failed","action":"delete","dry_run":true}`)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "would_affect")
	require.Empty(t, accountRepo.deleted, "dry run must not delete accounts")
}

func TestHealthSweepHandlerApplyRejectsCommunityConfirmMismatch(t *testing.T) {
	router, _, sweepRepo, accountRepo := newSweepRouter(t)

	rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", `{"group_id":3}`)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Eventually(t, func() bool {
		current, _ := sweepRepo.GetSweep(context.Background(), 7)
		return current != nil && current.Status == service.HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	rec = doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep/7/apply",
		`{"verdict":"failed","action":"delete","confirm_count":9}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Empty(t, accountRepo.deleted)
}

func TestHealthSweepHandlerApplyRejectsUnknownAction(t *testing.T) {
	router, _, sweepRepo, _ := newSweepRouter(t)
	rec := doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep", `{"group_id":3}`)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Eventually(t, func() bool {
		current, _ := sweepRepo.GetSweep(context.Background(), 7)
		return current != nil && current.Status == service.HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	rec = doSweepJSON(t, router, http.MethodPost, "/accounts/health-sweep/7/apply",
		`{"verdict":"failed","action":"explode","confirm_count":1}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
