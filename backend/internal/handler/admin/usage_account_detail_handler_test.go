package admin

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type detailPermissionRepo struct {
	service.UsageLogRepository
	filters []usagestats.AccountUsageDetailFilters
}

func (r *detailPermissionRepo) GetAccountUsageDetail(_ context.Context, f usagestats.AccountUsageDetailFilters, _ string) (*usagestats.AccountUsageDetailResponse, error) {
	r.filters = append(r.filters, f)
	return &usagestats.AccountUsageDetailResponse{Summary: usagestats.AccountUsageDetailSummary{TotalAccountCost: 7}, Rows: []usagestats.AccountUsageDetailRow{{UserID: f.UserID, Model: "example-model", AccountCost: 7, ActualCost: 10}}}, nil
}

func TestAccountUsageDetailPermissionAndOwnScope(t *testing.T) {
	for _, tc := range []struct {
		name, role, email, query string
		code                     int
		userID                   int64
	}{
		{"ordinary user", "user", "other@example.com", "", 403, 0},
		{"enterprise own", "user", "HRY@163.COM", "", 200, 42},
		{"enterprise other ID", "user", "hry@163.com", "?user_id=99", 403, 0},
		{"enterprise other email", "user", "hry@163.com", "?email=other@example.com", 403, 0},
		{"administrator", "admin", "admin@example.com", "?user_id=99", 200, 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &detailPermissionRepo{}
			h := &UsageHandler{usageService: service.NewUsageService(repo, nil, nil, nil)}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", "/usage/account-detail"+tc.query, nil)
			c.Set("user", middleware.AuthSubject{UserID: 42})
			c.Set("user_role", tc.role)
			c.Set(middleware.ContextKeyAuthEmail, tc.email)
			h.AccountUsageDetail(c)
			require.Equal(t, tc.code, w.Code, w.Body.String())
			if tc.code == 200 {
				require.Equal(t, tc.userID, repo.filters[0].UserID)
				if tc.role != "admin" {
					require.Contains(t, w.Body.String(), `"account_cost":0`)
				}
			} else {
				require.Empty(t, repo.filters)
			}
		})
	}
}
