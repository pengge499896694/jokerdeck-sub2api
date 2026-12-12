package handler

import (
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// Observe once, then attach only sanitized facts to the authenticated user's
// request. No account identity enters the user record.
func observeUserPassiveAccountHealth(c *gin.Context, account *service.Account, model string, ttft *int, streaming bool) {
	record := service.ObservePassiveAccountHealth(account, model, ttft, streaming)
	key, ok := middleware.GetAPIKeyFromContext(c)
	if record != nil && ok && key != nil && key.User != nil {
		service.RecordUserPassive(key.User.ID, key.ID, key.Name, *record)
	}
}

func recordUserPassiveHTTP(c *gin.Context, status int) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.User == nil {
		return
	}
	seen := map[int]bool{}
	if raw, ok := c.Get(service.OpsUpstreamErrorsKey); ok {
		if events, ok := raw.([]*service.OpsUpstreamErrorEvent); ok {
			for _, ev := range events {
				if ev == nil {
					continue
				}
				code := ev.UpstreamStatusCode
				if (code != 404 && code != 403 && code != 503) || seen[code] {
					continue
				}
				seen[code] = true
				r := service.UserPassiveHTTPRecord(code, true, status >= 200 && status < 300)
				if ev.AtUnixMs > 0 {
					r.CreatedAt = time.UnixMilli(ev.AtUnixMs).UTC()
				}
				service.RecordUserPassive(key.User.ID, key.ID, key.Name, r)
			}
		}
	}
	if (status == 404 || status == 403 || status == 503) && !seen[status] {
		r := service.UserPassiveHTTPRecord(status, false, false)
		r.Kind = strconv.Itoa(status)
		service.RecordUserPassive(key.User.ID, key.ID, key.Name, r)
	}
}
