package admin

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

// ApplyUpstreamModels is one bounded sync/update operation. The bulk UI uses
// three workers and per-account outcomes, so one bad upstream cannot hide the
// successful updates of other accounts or turn a large batch into an HTTP timeout.
func (h *AccountHandler) ApplyUpstreamModels(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	var req struct {
		Mode string `json:"mode" binding:"required,oneof=replace merge"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请选择同步更新或合并新增")
		return
	}
	if h.accountTestService == nil {
		response.InternalError(c, "Account test service is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	account, err := h.adminService.GetAccount(ctx, id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	// Use the live list endpoint directly. Configured fallback IDs and registry
	// defaults must never be mistaken for a successful upstream refresh.
	models, err := h.accountTestService.FetchUpstreamSupportedModels(ctx, account)
	if err != nil {
		var syncErr *service.UpstreamModelSyncError
		if errors.As(err, &syncErr) {
			response.Error(c, http.StatusBadGateway, syncErr.SafeMessage())
		} else {
			response.Error(c, http.StatusBadGateway, "获取上游模型失败，现有配置未修改")
		}
		return
	}
	latest, err := h.adminService.GetAccount(ctx, id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	before, _ := json.Marshal(account.Credentials)
	after, _ := json.Marshal(latest.Credentials)
	if string(before) != string(after) {
		response.Error(c, http.StatusConflict, "同步期间账号凭据已改变，请重新同步")
		return
	}
	mapping, result, err := service.BuildUpstreamSyncedMapping(latest.GetModelMapping(), models, req.Mode)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if _, err := h.adminService.UpdateAccount(ctx, id, &service.UpdateAccountInput{Credentials: map[string]any{"model_mapping": mapping}}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	result.AccountID = id
	result.Name = latest.Name
	response.Success(c, result)
}
