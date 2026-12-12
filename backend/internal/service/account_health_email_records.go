package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const healthEmailRecordPrefix = "account_health_email_delivery:"
const healthEmailRecordLimit = 100

type HealthEmailRecord struct {
	ID         string     `json:"id"`
	Recipient  string     `json:"recipient"`
	Subject    string     `json:"subject"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	Error      string     `json:"error,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// Separate immutable IDs avoid lost appends while blue/green replicas overlap.
// Each record is stored in settings, sharing its durable backups and avoiding a
// schema migration. Only the newest 100 are retained; bodies are never stored.
func (s *AccountHealthMonitorService) HealthEmailRecords(ctx context.Context) ([]HealthEmailRecord, error) {
	values, err := s.settings.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	records := make([]HealthEmailRecord, 0)
	for key, value := range values {
		if !strings.HasPrefix(key, healthEmailRecordPrefix) {
			continue
		}
		var record HealthEmailRecord
		if err := json.Unmarshal([]byte(value), &record); err == nil {
			records = append(records, record)
		}
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt.Equal(records[j].CreatedAt) {
			return records[i].ID > records[j].ID
		}
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})
	return records, nil
}

func (s *AccountHealthMonitorService) saveHealthEmailRecord(ctx context.Context, record HealthEmailRecord) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.settings.Set(ctx, healthEmailRecordPrefix+record.ID, string(raw))
}

func (s *AccountHealthMonitorService) sendRecordedHealthEmail(ctx context.Context, to, subject, body, kind string) error {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return fmt.Errorf("create email delivery record: %w", err)
	}
	record := HealthEmailRecord{ID: hex.EncodeToString(nonce[:]), Recipient: to, Subject: subject, Kind: kind, Status: "sending", CreatedAt: time.Now().UTC()}
	if err := s.saveHealthEmailRecord(ctx, record); err != nil {
		return fmt.Errorf("save email delivery record: %w", err)
	}
	err := s.send(ctx, to, subject, body)
	finished := time.Now().UTC()
	record.FinishedAt = &finished
	record.Status = "success"
	if err != nil {
		record.Status = "failed"
		record.Error = s.safeHealthEmailError(ctx, err)
	}
	// Persist the outcome even when the HTTP client disconnected during SMTP.
	savedCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if saveErr := s.saveHealthEmailRecord(savedCtx, record); saveErr != nil {
		logger.LegacyPrintf("service.account_health_monitor", "email record save failed: id=%s err=%v", record.ID, saveErr)
	}
	if records, readErr := s.HealthEmailRecords(savedCtx); readErr == nil && len(records) > healthEmailRecordLimit {
		for _, old := range records[healthEmailRecordLimit:] {
			_ = s.settings.Delete(savedCtx, healthEmailRecordPrefix+old.ID)
		}
	}
	return err
}

func (s *AccountHealthMonitorService) safeHealthEmailError(ctx context.Context, err error) string {
	message := err.Error()
	if s.email != nil {
		if config, configErr := s.email.GetSMTPConfig(ctx); configErr == nil && config.Password != "" {
			message = strings.ReplaceAll(message, config.Password, "[redacted]")
		}
	}
	if strings.Contains(message, "535") {
		message = "SMTP 535：服务器拒绝了本次登录。巡检和告警使用已保存的邮箱设置；如果邮箱设置页测试成功，请先保存设置后重试。仍失败时请检查 SMTP 授权码、账号状态或登录频率。原始错误：" + message
	}
	return truncateHealthSweepMessage(message)
}
