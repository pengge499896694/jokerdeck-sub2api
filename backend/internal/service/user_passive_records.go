package service

import (
	"context"
	"sync/atomic"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Explicit user-facing allowlist. Never store account identity or upstream text.
type UserPassiveRecord struct {
	ID           string    `json:"id"`
	KeyName      string    `json:"key_name"`
	Kind         string    `json:"kind"`
	Event        string    `json:"event"`
	TTFTMs       int       `json:"ttft_ms"`
	ThresholdMs  int       `json:"threshold_ms"`
	BreachStreak int       `json:"breach_streak"`
	Detail       string    `json:"detail"`
	CreatedAt    time.Time `json:"created_at"`
}
type UserPassiveRecords struct {
	Items    []UserPassiveRecord `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}
type UserPassiveRecordStore interface {
	Append(context.Context, int64, int64, UserPassiveRecord) error
	List(context.Context, int64, string, int, int) (*UserPassiveRecords, error)
}
type userPassiveJob struct {
	userID, keyID int64
	record        UserPassiveRecord
}
type UserPassiveRecorder struct {
	store UserPassiveRecordStore
	queue chan userPassiveJob
}

var activeUserPassiveRecorder atomic.Pointer[UserPassiveRecorder]

func NewUserPassiveRecorder(store UserPassiveRecordStore) *UserPassiveRecorder {
	r := &UserPassiveRecorder{store: store, queue: make(chan userPassiveJob, 2048)}
	go func() {
		for job := range r.queue {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_ = r.store.Append(ctx, job.userID, job.keyID, job.record)
			cancel()
		}
	}()
	return r
}
func SetActiveUserPassiveRecorder(r *UserPassiveRecorder) { activeUserPassiveRecorder.Store(r) }
func RecordUserPassive(userID, keyID int64, keyName string, record UserPassiveRecord) {
	r := activeUserPassiveRecorder.Load()
	if r == nil || userID <= 0 || keyID <= 0 {
		return
	}
	if len(keyName) > 256 {
		keyName = string([]rune(keyName)[:min(64, len([]rune(keyName)))])
	}
	record.KeyName = keyName
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now().UTC()
	}
	select {
	case r.queue <- userPassiveJob{userID, keyID, record}:
	default:
	}
}
func (s *AccountHealthMonitorService) ListUserPassiveRecords(ctx context.Context, userID int64, kind string, page, size int) (*UserPassiveRecords, error) {
	if userID <= 0 {
		return nil, infraerrors.Forbidden("INVALID_USER", "请登录后查看")
	}
	if kind != "ttft" && kind != "404" && kind != "403" && kind != "503" {
		return nil, infraerrors.BadRequest("INVALID_PASSIVE_KIND", "请选择首字耗时、404、403 或 503")
	}
	if page < 1 || page > 10000 || size < 1 || size > 100 {
		return nil, infraerrors.BadRequest("INVALID_PAGE", "分页参数无效")
	}
	if s.userPassive == nil {
		return nil, infraerrors.ServiceUnavailable("PASSIVE_RECORDS_UNAVAILABLE", "监控记录暂不可用，请稍后重试")
	}
	return s.userPassive.List(ctx, userID, kind, page, size)
}

// Only report observed facts; a successful final response proves recovery, not
// account disabling. Request/policy rejections must not claim health isolation.
func UserPassiveHTTPRecord(status int, upstream, recovered bool) UserPassiveRecord {
	r := UserPassiveRecord{Kind: "503", Event: "请求未完成", Detail: "服务暂时不可用，本次请求未能完成，请稍后重试。"}
	switch status {
	case 404:
		r.Kind, r.Event, r.Detail = "404", "模型或路由不可用", "当前请求的模型或接口不可用，请检查当前分组支持的模型与调用路径。"
		if !upstream {
			r.Event, r.Detail = "本地拦截", "本站在本地拒绝了不存在的模型或接口，本次未因该错误向上游重试。"
		}
	case 403:
		r.Kind, r.Event, r.Detail = "403", "权限拒绝", "请求被拒绝；系统区分凭据失效与请求内容限制，对确认为凭据故障的来源暂停调度。"
	case 503:
		if upstream {
			r.Detail = "上游服务暂时不可用；系统按错误策略处理调度，对服务故障暂停调度，对请求限制保留原有策略。"
		}
	}
	if upstream && recovered {
		r.Event = "已恢复响应"
		r.Detail += " 本次请求最终已成功返回。"
	}
	return r
}
