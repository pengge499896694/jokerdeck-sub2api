package admin

import (
	"reflect"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHealthSweepHandler) monitorAuthorized(c *gin.Context) bool {
	// This switch controls every account and external notifications. Scoped and
	// master API keys may not mutate it; require the logged-in administrator.
	if currentActorID(c) <= 0 || c.GetString("auth_method") != "jwt" {
		response.Forbidden(c, "Only a logged-in administrator may manage automatic group checks")
		return false
	}
	if h.sweepService == nil || h.sweepService.Monitor == nil {
		response.InternalError(c, "Health monitor is unavailable")
		return false
	}
	return true
}

func (h *AccountHealthSweepHandler) GetMonitor(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	view, err := h.sweepService.Monitor.Get(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	respondHealthMonitorView(c, view)
}

func (h *AccountHealthSweepHandler) ConfigureMonitor(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	current, err := h.sweepService.Monitor.Get(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	config := current.Config
	if err := c.ShouldBindJSON(&config); err != nil {
		response.BadRequest(c, "Invalid monitor configuration")
		return
	}
	view, err := h.sweepService.Monitor.Configure(c.Request.Context(), config)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	respondHealthMonitorView(c, view)
}

func (h *AccountHealthSweepHandler) RunMonitor(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	var request struct {
		GroupID int64  `json:"group_id"`
		Mode    string `json:"mode"`
	}
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&request); err != nil || request.GroupID < 0 || (request.Mode != "" && request.Mode != "free" && request.Mode != "full") || (request.Mode == "free" && request.GroupID != 0) {
			response.BadRequest(c, "Invalid group selection")
			return
		}
	}
	var err error
	if request.Mode == "free" {
		err = h.sweepService.Monitor.RunFreeNow(c.Request.Context())
	} else if request.GroupID > 0 {
		err = h.sweepService.Monitor.RunGroup(c.Request.Context(), request.GroupID)
	} else if request.Mode == "full" {
		err = h.sweepService.Monitor.RunNow(c.Request.Context())
	} else {
		err = h.sweepService.Monitor.RunConfiguredNow(c.Request.Context())
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"started": true})
}

func (h *AccountHealthSweepHandler) SendMonitorTestEmail(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	var request struct {
		Recipient string `json:"recipient"`
		Subject   string `json:"subject"`
		Body      string `json:"body"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "Invalid test email")
		return
	}
	if err := h.sweepService.Monitor.SendTestEmail(c.Request.Context(), request.Recipient, request.Subject, request.Body); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"sent": true})
}

func (h *AccountHealthSweepHandler) GetMonitorEmailRecords(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	items, err := h.sweepService.Monitor.HealthEmailRecords(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if len(items) > 100 {
		items = items[:100]
	}
	response.Success(c, gin.H{"items": items})
}

func (h *AccountHealthSweepHandler) BatchDeleteMonitorEmailRecords(c *gin.Context) {
	if !h.monitorAuthorized(c) {
		return
	}
	var request struct {
		IDs []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "邮件发送记录选择无效")
		return
	}
	deleted, err := h.sweepService.Monitor.DeleteHealthEmailRecords(c.Request.Context(), request.IDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": deleted})
}

func respondHealthFilteredModels(c *gin.Context, account *service.Account, models any) {
	if c.Query("include_blocked") == "true" {
		response.Success(c, models)
		return
	}
	value := reflect.ValueOf(models)
	if value.Kind() != reflect.Slice {
		response.Success(c, models)
		return
	}
	filtered := reflect.MakeSlice(value.Type(), 0, value.Len())
	for i := 0; i < value.Len(); i++ {
		model := value.Index(i)
		field := model.FieldByName("ID")
		if field.IsValid() && field.Kind() == reflect.String && account.IsHealthProbeModelBlocked(field.String()) {
			continue
		}
		filtered = reflect.Append(filtered, model)
	}
	response.Success(c, filtered.Interface())
}
