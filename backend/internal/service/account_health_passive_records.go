package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type PassiveHealthRecordFilter struct {
	Kind      string
	Event     string
	Model     string
	AccountID int64
	GroupID   int64
	Start     *time.Time
	End       *time.Time
	Page      int
	PageSize  int
}

type PassiveHealthRecord struct {
	ID           int64     `json:"id"`
	AccountID    int64     `json:"account_id"`
	AccountName  string    `json:"account_name"`
	GroupNames   string    `json:"group_names"`
	Model        string    `json:"model"`
	Event        string    `json:"event"`
	TTFTMs       int       `json:"ttft_ms"`
	ThresholdMs  int       `json:"threshold_ms"`
	BreachStreak int       `json:"breach_streak"`
	BreachRatio  float64   `json:"breach_ratio"`
	Detail       string    `json:"detail"`
	CreatedAt    time.Time `json:"created_at"`
}

type PassiveHealthRecords struct {
	Config               PassiveHealthConfig   `json:"config"`
	Recipient            string                `json:"recipient"`
	NotificationGroupIDs []int64               `json:"notification_group_ids"`
	Items                []PassiveHealthRecord `json:"items"`
	Total                int64                 `json:"total"`
	Page                 int                   `json:"page"`
	PageSize             int                   `json:"page_size"`
}

func (s *AccountHealthMonitorService) ConfigurePassive(ctx context.Context, passive PassiveHealthConfig, recipient string, groupIDs []int64) (*AccountHealthMonitorView, error) {
	config, _, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	config.Passive = passive
	config.Recipient = recipient
	config.NotificationGroupIDs = groupIDs
	return s.Configure(ctx, config)
}

func passiveHealthRecordsQuery(f PassiveHealthRecordFilter) (string, string, []any, error) {
	table, timeColumn := "account_health_auto_events", "created_at"
	if f.Kind == "samples" {
		table, timeColumn = "account_health_ttft_samples", "sampled_at"
	} else if f.Kind != "events" {
		return "", "", nil, infraerrors.BadRequest("INVALID_PASSIVE_RECORD_KIND", "select events or samples")
	}
	conditions := []string{"TRUE"}
	args := []any{}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if f.AccountID > 0 {
		add("t.account_id = $%d", f.AccountID)
	}
	if f.GroupID > 0 {
		add("EXISTS (SELECT 1 FROM account_groups ag WHERE ag.account_id = t.account_id AND ag.group_id = $%d)", f.GroupID)
	}
	if f.Model != "" {
		add("t.model = $%d", f.Model)
	}
	if f.Event != "" {
		if f.Kind == "samples" {
			if f.Event != "normal" && f.Event != "breach" {
				return "", "", nil, infraerrors.BadRequest("INVALID_PASSIVE_EVENT", "select normal or breach")
			}
			add("t.breach = $%d", f.Event == "breach")
		} else {
			add("t.event = $%d", f.Event)
		}
	}
	if f.Start != nil {
		add("t."+timeColumn+" >= $%d", *f.Start)
	}
	if f.End != nil {
		add("t."+timeColumn+" < $%d", *f.End)
	}
	from := " FROM " + table + " t WHERE " + strings.Join(conditions, " AND ")
	name, event, ratio, detail := "t.account_name", "t.event", "t.breach_ratio", "t.detail"
	if f.Kind == "samples" {
		name = "COALESCE((SELECT a.name FROM accounts a WHERE a.id = t.account_id), '')"
		event = "CASE WHEN t.breach THEN 'breach' ELSE 'normal' END"
		ratio, detail = "0::double precision", "''"
	}
	selectSQL := "SELECT t.id, t.account_id, " + name + ", COALESCE((SELECT STRING_AGG(g.name, ', ' ORDER BY g.id) FROM account_groups ag JOIN groups g ON g.id = ag.group_id WHERE ag.account_id = t.account_id), ''), t.model, " + event + ", t.ttft_ms, t.threshold_ms, t.breach_streak, " + ratio + ", " + detail + ", t." + timeColumn + from + " ORDER BY t." + timeColumn + " DESC, t.id DESC"
	return selectSQL, "SELECT COUNT(*)" + from, args, nil
}

func (s *AccountHealthMonitorService) ListPassiveRecords(ctx context.Context, f PassiveHealthRecordFilter) (*PassiveHealthRecords, error) {
	query, countQuery, args, err := passiveHealthRecordsQuery(f)
	if err != nil {
		return nil, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	config, _, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	result := &PassiveHealthRecords{Config: config.Passive, Recipient: config.Recipient, NotificationGroupIDs: config.NotificationGroupIDs, Items: []PassiveHealthRecord{}, Page: f.Page, PageSize: f.PageSize}
	if s.db == nil {
		return nil, infraerrors.ServiceUnavailable("PASSIVE_RECORDS_UNAVAILABLE", "Passive monitoring records are unavailable")
	}
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&result.Total); err != nil {
		return nil, err
	}
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, f.PageSize, int64(f.Page-1)*int64(f.PageSize))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var record PassiveHealthRecord
		if err := rows.Scan(&record.ID, &record.AccountID, &record.AccountName, &record.GroupNames, &record.Model, &record.Event, &record.TTFTMs, &record.ThresholdMs, &record.BreachStreak, &record.BreachRatio, &record.Detail, &record.CreatedAt); err != nil {
			return nil, err
		}
		result.Items = append(result.Items, record)
	}
	return result, rows.Err()
}
