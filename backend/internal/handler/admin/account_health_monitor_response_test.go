package admin

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHealthMonitorSnapshotCompressionRetainsEveryModelAndError(t *testing.T) {
	view := &service.AccountHealthMonitorView{Config: service.DefaultAccountHealthMonitorConfig()}
	for i := 0; i < 100; i++ {
		view.State.Groups = append(view.State.Groups, service.AccountHealthMonitorGroup{
			ID: int64(i + 1), Name: "巡检分组", Accounts: []service.AccountHealthMonitorAccount{{
				ID: int64(i + 1), Name: "账号", Error: "上游返回了明确的失败信息", Models: []service.AccountModelHealthResult{{ModelID: "gpt-test-model", Healthy: true, Attempts: 1}},
			}},
		})
	}
	var plain []byte
	for _, encoding := range []string{"identity", "gzip"} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/api/v1/admin/accounts/health-monitor", nil)
		c.Request.Header.Set("Accept-Encoding", encoding)
		respondHealthMonitorView(c, view)
		require.Equal(t, 200, w.Code)
		require.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		body := w.Body.Bytes()
		if encoding == "identity" {
			require.Empty(t, w.Header().Get("Content-Encoding"))
			plain = append([]byte(nil), body...)
		} else {
			require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
			require.Less(t, len(body), len(plain)/4)
			reader, err := gzip.NewReader(w.Body)
			require.NoError(t, err)
			body, err = io.ReadAll(reader)
			require.NoError(t, err)
			require.NoError(t, reader.Close())
			require.Equal(t, plain, body)
		}
		var decoded struct {
			Code int                              `json:"code"`
			Data service.AccountHealthMonitorView `json:"data"`
		}
		require.NoError(t, json.Unmarshal(body, &decoded))
		require.Zero(t, decoded.Code)
		require.Equal(t, view.State.Groups, decoded.Data.State.Groups)
	}
}

func TestHealthMonitorGzipNegotiation(t *testing.T) {
	for _, header := range []string{"gzip", "br, gzip", "GZIP; q=0.5", "*;q=1"} {
		require.True(t, healthMonitorAcceptsGzip(header), header)
	}
	for _, header := range []string{"", "identity", "gzip;q=0", "gzip;q=0, *;q=1", "gzip;q=bad", "gzip;q=NaN", "gzip;q=2"} {
		require.False(t, healthMonitorAcceptsGzip(header), header)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/admin/accounts/health-monitor", nil)
	c.Request.Header.Set("Accept-Encoding", "gzip")
	respondHealthMonitorView(c, &service.AccountHealthMonitorView{})
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.True(t, strings.HasPrefix(w.Body.String(), "{"))
}
