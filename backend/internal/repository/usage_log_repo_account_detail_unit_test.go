package repository

import (
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

func TestBuildAccountUsageDetailQueryEmailOnly(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	query, args, err := buildAccountUsageDetailQuery(usagestats.AccountUsageDetailFilters{
		Email:     " hry@163.com ",
		StartTime: start,
		EndTime:   end,
	}, "Asia/Shanghai")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(args) != 4 {
		t.Fatalf("expected 4 args, got %d: %#v", len(args), args)
	}
	if args[2] != "hry@163.com" {
		t.Fatalf("expected trimmed email arg, got %#v", args[2])
	}
	if args[3] != "Asia/Shanghai" {
		t.Fatalf("expected timezone arg, got %#v", args[3])
	}

	for _, want := range []string{
		"TO_CHAR(ul.created_at AT TIME ZONE $4, 'YYYY-MM-DD')",
		"LOWER(u.email) = LOWER($3)",
		"GROUP BY 1, 2, 3, 4, 5, 6, 7",
		"ORDER BY usage_date DESC, account_cost DESC, requests DESC",
	} {
		if !strings.Contains(query, want) {
			t.Fatalf("query missing %q:\n%s", want, query)
		}
	}
}

func TestBuildAccountUsageDetailQueryAllFilters(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	query, args, err := buildAccountUsageDetailQuery(usagestats.AccountUsageDetailFilters{
		UserID:    42,
		Email:     "hry@163.com",
		APIKeyID:  7,
		Model:     "claude-sonnet-5-5",
		StartTime: start,
		EndTime:   end,
	}, "Asia/Shanghai")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(args) != 7 {
		t.Fatalf("expected 7 args, got %d: %#v", len(args), args)
	}

	for _, want := range []string{
		"ul.user_id = $3",
		"LOWER(u.email) = LOWER($4)",
		"ul.api_key_id = $5",
		accountUsageDetailModelExpr + " = $6",
		"AT TIME ZONE $7",
	} {
		if !strings.Contains(query, want) {
			t.Fatalf("query missing %q:\n%s", want, query)
		}
	}
}

func TestBuildAccountUsageDetailQueryRequiresAccount(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	if _, _, err := buildAccountUsageDetailQuery(usagestats.AccountUsageDetailFilters{
		StartTime: start,
		EndTime:   end,
	}, ""); err == nil {
		t.Fatal("expected error when neither user_id nor email is provided")
	}
}

func TestBuildAccountUsageDetailQueryRejectsInvalidRange(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	if _, _, err := buildAccountUsageDetailQuery(usagestats.AccountUsageDetailFilters{
		Email:     "hry@163.com",
		StartTime: start,
		EndTime:   end,
	}, ""); err == nil {
		t.Fatal("expected error for reversed time range")
	}
}
