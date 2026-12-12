package admin

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// These are ordinary JSON snapshots. Compress them here because the edge also
// serves streaming gateways and deliberately disables compression by default.
func respondHealthMonitorView(c *gin.Context, view *service.AccountHealthMonitorView) {
	c.Header("Cache-Control", "private, no-store")
	c.Writer.Header().Add("Vary", "Accept-Encoding")
	body, err := json.Marshal(response.Response{Code: 0, Message: "success", Data: view})
	if err != nil {
		response.InternalError(c, "无法生成巡检状态，请稍后重试")
		return
	}
	if len(body) >= 1024 && healthMonitorAcceptsGzip(c.GetHeader("Accept-Encoding")) {
		var compressed bytes.Buffer
		writer, _ := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
		_, writeErr := writer.Write(body)
		closeErr := writer.Close()
		if writeErr == nil && closeErr == nil && compressed.Len() < len(body) {
			body = compressed.Bytes()
			c.Header("Content-Encoding", "gzip")
		}
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func healthMonitorAcceptsGzip(header string) bool {
	wildcard := false
	for _, entry := range strings.Split(header, ",") {
		parts := strings.Split(entry, ";")
		encoding := strings.ToLower(strings.TrimSpace(parts[0]))
		if encoding != "gzip" && encoding != "*" {
			continue
		}
		quality := 1.0
		for _, parameter := range parts[1:] {
			key, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
			if ok && strings.EqualFold(key, "q") {
				q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if err != nil || !(q >= 0 && q <= 1) {
					quality = 0
				} else {
					quality = q
				}
			}
		}
		if encoding == "gzip" {
			return quality > 0
		}
		wildcard = quality > 0
	}
	return wildcard
}
