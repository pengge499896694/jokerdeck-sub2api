package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type overviewSettings struct {
	service.SettingRepository
	state string
}

func TestPaidProbeHistoryRequiresAuthAndValidFilters(t *testing.T) {
	for _, tc := range []struct {
		query         string
		authenticated bool
		code          int
	}{
		{"?user_id=1", false, 401},
		{"?group_id=-1", true, 400},
		{"?start_time=invalid", true, 400},
		{"?start_time=2026-12-12T00:00:00Z&end_time=2026-12-11T00:00:00Z", true, 400},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/usage/group-probes"+tc.query, nil)
		if tc.authenticated {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		}
		(&AccountHealthMonitorHandler{}).PaidHistory(c)
		require.Equal(t, tc.code, w.Code)
	}
}

func (s *overviewSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{"account_health_monitor_state": s.state}, nil
}

func TestAccountHealthMonitorUserHandlerRequiresAuthAndGroupAuthorization(t *testing.T) {
	now := time.Now()
	state, err := json.Marshal(service.AccountHealthMonitorState{FinishedAt: &now, Groups: []service.AccountHealthMonitorGroup{
		{ID: 3, Name: "visible", Total: 20, Healthy: 10, Accounts: []service.AccountHealthMonitorAccount{{ID: 99, Name: "private-account", Error: "upstream-secret"}}},
		{ID: 9, Name: "hidden-group", Total: 4, Healthy: 4},
	}})
	require.NoError(t, err)
	for _, scenario := range []struct {
		name          string
		authenticated bool
		groups        []service.Group
		err           error
		code          int
	}{
		{name: "anonymous", code: 401},
		{name: "visible only", authenticated: true, groups: []service.Group{{ID: 3, Name: "visible"}}, code: 200},
		{name: "empty scope", authenticated: true, code: 200},
		{name: "authorization failure", authenticated: true, err: errors.New("authorization lookup failed"), code: 500},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", "/groups/health-monitor?group_id=9&user_id=1", nil)
			if scenario.authenticated {
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
			}
			authorizer := &channelMonitorV2GroupAuthorizerStub{groups: scenario.groups, err: scenario.err}
			h := &AccountHealthMonitorHandler{monitor: service.NewAccountHealthMonitorService(&overviewSettings{state: string(state)}, nil, nil, nil, nil, nil, nil), authorizer: authorizer}
			h.Overview(c)
			require.Equal(t, scenario.code, w.Code)
			if scenario.authenticated {
				require.Equal(t, []int64{42}, authorizer.calls)
			} else {
				require.Empty(t, authorizer.calls)
			}
			for _, secret := range []string{"private-account", "upstream-secret", "hidden-group", "accounts", "recipient", "smtp_configured"} {
				require.NotContains(t, w.Body.String(), secret)
			}
			if scenario.code == 200 {
				var body struct {
					Data service.AccountHealthMonitorOverview `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				require.Len(t, body.Data.Groups, len(scenario.groups))
				if len(body.Data.Groups) > 0 {
					require.Equal(t, 10, body.Data.Groups[0].Healthy)
					require.Equal(t, 20, body.Data.Groups[0].Total)
				}
			}
		})
	}
}
