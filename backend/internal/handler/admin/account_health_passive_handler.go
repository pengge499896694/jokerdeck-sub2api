package admin

import (
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHealthSweepHandler) GetPassiveMonitor(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	page, size := response.ParsePagination(c)
	f := service.PassiveHealthRecordFilter{Kind: c.DefaultQuery("kind", "events"), Event: c.Query("event"), Model: c.Query("model"), Page: page, PageSize: size}
	for key, target := range map[string]*int64{"account_id": &f.AccountID, "group_id": &f.GroupID} {
		if raw := c.Query(key); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				response.BadRequest(c, "Invalid record filter")
				return
			}
			*target = id
		}
	}
	for key, target := range map[string]**time.Time{"start_time": &f.Start, "end_time": &f.End} {
		if raw := c.Query(key); raw != "" {
			value, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				response.BadRequest(c, "Invalid time filter")
				return
			}
			*target = &value
		}
	}
	if f.Start != nil && f.End != nil && !f.Start.Before(*f.End) {
		response.BadRequest(c, "Invalid time range")
		return
	}
	result, err := h.sweepService.Monitor.ListPassiveRecords(c.Request.Context(), f)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *AccountHealthSweepHandler) ConfigurePassiveMonitor(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	var request struct {
		Config               service.PassiveHealthConfig `json:"config"`
		Recipient            string                      `json:"recipient"`
		NotificationGroupIDs []int64                     `json:"notification_group_ids"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "Invalid passive monitor configuration")
		return
	}
	result, err := h.sweepService.Monitor.ConfigurePassive(c.Request.Context(), request.Config, request.Recipient, request.NotificationGroupIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}
