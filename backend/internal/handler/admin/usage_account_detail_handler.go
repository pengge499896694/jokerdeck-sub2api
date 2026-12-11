package admin

import (
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

const accountUsageDetailMaxRangeDays = 366

// AccountUsageDetail handles the per-account token consumption report.
// GET /api/v1/admin/usage/account-detail
//
// 过滤条件：user_id 或 email（至少一个）、api_key_id、model、start_date、end_date、timezone。
// 返回按「日期 + 用户 + API Key + 模型」聚合的 Token 与费用明细。
func (h *UsageHandler) AccountUsageDetail(c *gin.Context) {
	subject, authenticated := middleware.GetAuthSubjectFromContext(c)
	if !authenticated || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	role, _ := middleware.GetUserRoleFromContext(c)
	isAdmin := role == "admin"
	if !isAdmin && !strings.EqualFold(strings.TrimSpace(c.GetString(middleware.ContextKeyAuthEmail)), "hry@163.com") {
		response.Forbidden(c, "Account consumption detail is not available to this user")
		return
	}
	var userID int64
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		userID = id
	}

	email := strings.TrimSpace(c.Query("email"))
	if !isAdmin {
		if (userID > 0 && userID != subject.UserID) || (email != "" && !strings.EqualFold(email, "hry@163.com")) {
			response.Forbidden(c, "Only your own consumption detail is available")
			return
		}
		userID = subject.UserID
		email = ""
	}
	if userID <= 0 && email == "" {
		response.BadRequest(c, "user_id or email is required")
		return
	}

	var apiKeyID int64
	if raw := strings.TrimSpace(c.Query("api_key_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid api_key_id")
			return
		}
		apiKeyID = id
	}

	model := strings.TrimSpace(c.Query("model"))
	userTZ := strings.TrimSpace(c.Query("timezone"))

	startDateStr := strings.TrimSpace(c.Query("start_date"))
	endDateStr := strings.TrimSpace(c.Query("end_date"))
	if (startDateStr == "") != (endDateStr == "") {
		response.BadRequest(c, "start_date and end_date must be provided together")
		return
	}

	var startTime, endTime time.Time
	if startDateStr != "" {
		var err error
		startTime, err = timezone.ParseInUserLocation("2006-01-02", startDateStr, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid start_date format, use YYYY-MM-DD")
			return
		}
		endTime, err = timezone.ParseInUserLocation("2006-01-02", endDateStr, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid end_date format, use YYYY-MM-DD")
			return
		}
		// created_at < end 的口径，上边界取次日 00:00。
		endTime = endTime.AddDate(0, 0, 1)
	} else {
		now := timezone.NowInUserLocation(userTZ)
		endTime = timezone.StartOfDayInUserLocation(now, userTZ).AddDate(0, 0, 1)
		startTime = endTime.AddDate(0, 0, -30)
	}

	if !startTime.Before(endTime) {
		response.BadRequest(c, "start_date must be before or equal to end_date")
		return
	}
	if endTime.Sub(startTime) > accountUsageDetailMaxRangeDays*24*time.Hour {
		response.BadRequest(c, "date range exceeds 366 days")
		return
	}

	detail, err := h.usageService.GetAccountUsageDetail(c.Request.Context(), usagestats.AccountUsageDetailFilters{
		UserID:    userID,
		Email:     email,
		APIKeyID:  apiKeyID,
		Model:     model,
		StartTime: startTime,
		EndTime:   endTime,
	}, userTZ)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	if !isAdmin {
		detail.Summary.TotalAccountCost = 0
		for i := range detail.Rows {
			detail.Rows[i].AccountCost = 0
		}
	}
	response.Success(c, detail)
}
