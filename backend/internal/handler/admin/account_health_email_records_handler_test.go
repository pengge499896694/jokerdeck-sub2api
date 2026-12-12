package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerEmailRecordSettings struct {
	service.SettingRepository
	values map[string]string
}

func (s *handlerEmailRecordSettings) GetAll(context.Context) (map[string]string, error) {
	return s.values, nil
}

func (s *handlerEmailRecordSettings) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func TestBatchDeleteMonitorEmailRecords(t *testing.T) {
	id := strings.Repeat("a", 32)
	for _, test := range []struct {
		name, auth, body, status string
		actor                    int64
		code, deleted            int
	}{
		{"selected record", "jwt", `{"ids":["` + id + `","` + id + `"]}`, "failed", 1, 200, 1},
		{"empty selection", "jwt", `{"ids":[]}`, "failed", 1, 400, 0},
		{"invalid id", "jwt", `{"ids":["smtp_host"]}`, "failed", 1, 400, 0},
		{"malformed body", "jwt", `{`, "failed", 1, 400, 0},
		{"sending", "jwt", `{"ids":["` + id + `"]}`, "sending", 1, 409, 0},
		{"admin API key", "admin_api_key", `{"ids":["` + id + `"]}`, "failed", 1, 403, 0},
		{"scoped API key", "scoped_admin_api_key", `{"ids":["` + id + `"]}`, "failed", 1, 403, 0},
		{"missing actor", "jwt", `{"ids":["` + id + `"]}`, "failed", 0, 403, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			raw, err := json.Marshal(service.HealthEmailRecord{ID: id, Status: test.status})
			require.NoError(t, err)
			key := "account_health_email_delivery:" + id
			settings := &handlerEmailRecordSettings{values: map[string]string{key: string(raw), "smtp_host": "smtp.example.com"}}
			sweep := service.NewAccountHealthSweepService(nil, nil, nil, nil)
			sweep.Monitor = service.NewAccountHealthMonitorService(settings, nil, nil, nil, nil, nil, nil)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/health-monitor/email-records/batch-delete", strings.NewReader(test.body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set("auth_method", test.auth)
			c.Set("user", struct{ UserID int64 }{UserID: test.actor})
			NewAccountHealthSweepHandler(sweep).BatchDeleteMonitorEmailRecords(c)
			require.Equal(t, test.code, w.Code, w.Body.String())
			require.Equal(t, "smtp.example.com", settings.values["smtp_host"])
			if test.deleted > 0 {
				require.NotContains(t, settings.values, key)
				require.JSONEq(t, `{"code":0,"message":"success","data":{"deleted":1}}`, w.Body.String())
			} else {
				require.Contains(t, settings.values, key)
			}
		})
	}
}
