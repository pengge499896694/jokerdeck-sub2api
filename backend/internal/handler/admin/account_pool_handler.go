package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GetAccountPoolCoverage reads the whole selected group, independent of account
// table pagination, without making any upstream or billable request.
func (h *AccountHandler) GetAccountPoolCoverage(c *gin.Context) {
	var req struct {
		GroupID int64    `json:"group_id" binding:"required,gt=0"`
		Models  []string `json:"models" binding:"max=2000,dive,max=200"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请选择分组，模型数最多 2000 个")
		return
	}
	group, err := h.adminService.GetGroup(c.Request.Context(), req.GroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	accounts, err := h.adminService.ListAccountsForSchedulerScoreFilter(c.Request.Context(), "", "", "", "", req.GroupID, "")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, service.BuildAccountPoolCoverage(group, accounts, req.Models))
}
