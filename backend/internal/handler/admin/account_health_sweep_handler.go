package admin

import (
	"reflect"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// AccountHealthSweepHandler exposes the group health sweep endpoints.
type AccountHealthSweepHandler struct {
	sweepService *service.AccountHealthSweepService
}

// NewAccountHealthSweepHandler creates a new handler.
func NewAccountHealthSweepHandler(sweepService *service.AccountHealthSweepService) *AccountHealthSweepHandler {
	return &AccountHealthSweepHandler{sweepService: sweepService}
}

type createHealthSweepRequest struct {
	GroupID         int64  `json:"group_id" binding:"required"`
	Concurrency     int    `json:"concurrency"`
	SlowThresholdMs int    `json:"slow_threshold_ms"`
	TimeoutMs       int    `json:"timeout_ms"`
	ModelID         string `json:"model_id"`
}

type applyHealthSweepRequest struct {
	Verdict      string  `json:"verdict" binding:"required"`
	AccountIDs   []int64 `json:"account_ids"`
	Action       string  `json:"action" binding:"required"`
	ConfirmCount int     `json:"confirm_count"`
	DryRun       bool    `json:"dry_run"`
}

// Create starts a sweep and returns immediately with its id.
// POST /api/v1/admin/accounts/health-sweep
func (h *AccountHealthSweepHandler) Create(c *gin.Context) {
	var req createHealthSweepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	sweep, err := h.sweepService.CreateAndStart(c.Request.Context(), service.CreateAccountHealthSweepInput{
		GroupID:         req.GroupID,
		Concurrency:     req.Concurrency,
		SlowThresholdMs: req.SlowThresholdMs,
		TimeoutMs:       req.TimeoutMs,
		ModelID:         req.ModelID,
		CreatedBy:       currentActorID(c),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Created(c, sweep)
}

// Get returns the sweep, its progress and the per-account buckets.
// GET /api/v1/admin/accounts/health-sweep/:id
func (h *AccountHealthSweepHandler) Get(c *gin.Context) {
	sweepID, ok := parseHealthSweepID(c)
	if !ok {
		return
	}

	detail, err := h.sweepService.GetDetail(c.Request.Context(), sweepID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// Apply disables or deletes accounts from a bucket.
// POST /api/v1/admin/accounts/health-sweep/:id/apply
func (h *AccountHealthSweepHandler) Apply(c *gin.Context) {
	sweepID, ok := parseHealthSweepID(c)
	if !ok {
		return
	}

	var req applyHealthSweepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	result, err := h.sweepService.ApplySweep(c.Request.Context(), service.ApplyHealthSweepInput{
		SweepID:      sweepID,
		Verdict:      req.Verdict,
		AccountIDs:   req.AccountIDs,
		Action:       req.Action,
		ConfirmCount: req.ConfirmCount,
		DryRun:       req.DryRun,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, result)
}

func parseHealthSweepID(c *gin.Context) (int64, bool) {
	sweepID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || sweepID <= 0 {
		response.BadRequest(c, "Invalid sweep ID")
		return 0, false
	}
	return sweepID, true
}

// currentActorID reads the authenticated admin id for audit attribution.
// The admin auth middleware stores middleware.AuthSubject{UserID} under the
// "user" context key; reflection keeps this handler package from importing the
// middleware package (and its dependency graph) just for one field.
func currentActorID(c *gin.Context) int64 {
	value, ok := c.Get("user")
	if !ok || value == nil {
		return 0
	}
	reflectValue := reflect.ValueOf(value)
	if reflectValue.Kind() != reflect.Struct {
		return 0
	}
	field := reflectValue.FieldByName("UserID")
	if !field.IsValid() || field.Kind() != reflect.Int64 {
		return 0
	}
	return field.Int()
}
