package admin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerMonitorSettings struct{ service.SettingRepository }

func (*handlerMonitorSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func TestAccountHealthMonitorHandlerRequiresLoggedInAdministrator(t *testing.T) {
	for _, method := range []string{"", "admin_api_key", "scoped_admin_api_key", "jwt"} {
		t.Run(method, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", "/admin/accounts/health-monitor", nil)
			c.Set("auth_method", method)
			c.Set("user", struct{ UserID int64 }{UserID: 1})
			sweep := service.NewAccountHealthSweepService(nil, nil, nil, nil)
			sweep.Monitor = service.NewAccountHealthMonitorService(&handlerMonitorSettings{}, nil, nil, nil, nil, nil, nil)
			h := NewAccountHealthSweepHandler(sweep)
			h.GetMonitor(c)
			if method == "jwt" {
				require.Equal(t, 200, w.Code)
				require.Contains(t, w.Body.String(), "499896694@qq.com")
			} else {
				require.Equal(t, 403, w.Code)
			}
		})
	}
}

func TestAccountModelsExcludeIsolatedAndPermitRecoveryCatalog(t *testing.T) {
	for _, include := range []bool{false, true} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		path := "/models"
		if include {
			path += "?include_blocked=true"
		}
		c.Request = httptest.NewRequest("GET", path, nil)
		account := &service.Account{Platform: service.PlatformOpenAI, Extra: map[string]any{service.AccountHealthBlockedModelsKey: []string{"gpt-6.1-sol"}}}
		respondHealthFilteredModels(c, account, []openai.Model{{ID: "gpt-6.1-sol"}, {ID: "gpt-6.2sol"}})
		var body struct {
			Data []openai.Model `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		if include {
			require.Len(t, body.Data, 2)
		} else {
			require.Len(t, body.Data, 1)
			require.Equal(t, "gpt-6.2sol", body.Data[0].ID)
		}
	}
}
