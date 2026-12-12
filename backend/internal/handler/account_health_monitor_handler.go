package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type healthMonitorGroupAuthorizer interface {
	GetAvailableGroups(context.Context, int64) ([]service.Group, error)
}

func (h *AccountHealthMonitorHandler) UserPassiveRecords(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "请登录后查看")
		return
	}
	page, size := response.ParsePagination(c)
	result, err := h.monitor.ListUserPassiveRecords(c.Request.Context(), subject.UserID, c.DefaultQuery("kind", "ttft"), page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	response.Success(c, result)
}

func (h *AccountHealthMonitorHandler) PaidHistory(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, size := response.ParsePagination(c)
	filter := service.PaidHealthProbeHistoryFilter{Pagination: pagination.PaginationParams{Page: page, PageSize: size}}
	if value := c.Query("group_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid group filter")
			return
		}
		filter.GroupID = id
	}
	for key, target := range map[string]**time.Time{"start_time": &filter.Start, "end_time": &filter.End} {
		if value := c.Query(key); value != "" {
			parsed, err := time.Parse(time.RFC3339, value)
			if err != nil {
				response.BadRequest(c, "Invalid time filter")
				return
			}
			*target = &parsed
		}
	}
	if filter.Start != nil && filter.End != nil && !filter.Start.Before(*filter.End) {
		response.BadRequest(c, "Invalid time range")
		return
	}
	result, err := h.monitor.ListPaidProbeHistory(c.Request.Context(), subject.UserID, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *AccountHealthMonitorHandler) paidGroup(c *gin.Context, id int64) (int64, *service.Group) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return 0, nil
	}
	groups, err := h.authorizer.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return 0, nil
	}
	for _, g := range groups {
		if g.ID == id {
			return subject.UserID, &g
		}
	}
	response.Forbidden(c, "Group is not available to this user")
	return 0, nil
}
func (h *AccountHealthMonitorHandler) QuotePaid(c *gin.Context) {
	id, err := strconv.ParseInt(c.Query("group_id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Select a group")
		return
	}
	_, group := h.paidGroup(c, id)
	if group == nil {
		return
	}
	quote, err := h.monitor.QuotePaidProbe(c.Request.Context(), *group, nil)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quote)
}
func (h *AccountHealthMonitorHandler) RunPaid(c *gin.Context) {
	var request service.PaidHealthProbeRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.GroupID <= 0 {
		response.BadRequest(c, "Invalid paid probe request")
		return
	}
	userID, group := h.paidGroup(c, request.GroupID)
	if group == nil {
		return
	}
	job, err := h.monitor.RunPaidProbe(c.Request.Context(), userID, *group, request)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}
func (h *AccountHealthMonitorHandler) PaidResult(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	job, err := h.monitor.GetPaidProbe(c.Request.Context(), c.Param("id"), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}

type AccountHealthMonitorHandler struct {
	monitor    *service.AccountHealthMonitorService
	authorizer healthMonitorGroupAuthorizer
}

func NewAccountHealthMonitorHandler(sweep *service.AccountHealthSweepService, apiKeys *service.APIKeyService) *AccountHealthMonitorHandler {
	return &AccountHealthMonitorHandler{monitor: sweep.Monitor, authorizer: apiKeys}
}

func (h *AccountHealthMonitorHandler) Overview(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groups, err := h.authorizer.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	view, err := h.monitor.GetOverview(c.Request.Context(), groups)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, view)
}
