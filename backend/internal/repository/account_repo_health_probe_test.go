package repository

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestHealthProbeSchedulingRespectsManualStopAtomically(t *testing.T) {
	for _, affected := range []int64{0, 1} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("enabled=%v/affected=%d", enabled, affected), func(t *testing.T) {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer db.Close()
				client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
				mock.ExpectExec(`(?s)UPDATE accounts SET schedulable = \$1.*jsonb_build_object\('health_probe_auto_disabled', NOT \$1::boolean\).*status IN \('active', 'error'\).*expires_at > NOW\(\).*AND \(schedulable = TRUE OR extra->>'health_probe_auto_disabled' = 'true'\)`).WithArgs(enabled, int64(1)).WillReturnResult(sqlmock.NewResult(0, affected))
				if affected > 0 {
					mock.ExpectExec(regexp.QuoteMeta("INSERT INTO scheduler_outbox")).WithArgs(service.SchedulerOutboxEventAccountChanged, int64(1), nil, nil, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
				}
				repo := newAccountRepositoryWithSQL(client, db, nil)
				applied, err := repo.SetHealthProbeSchedulable(context.Background(), 1, enabled)
				require.NoError(t, err)
				require.Equal(t, affected > 0, applied)
				require.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}

func TestManualSchedulingClearsHealthRecoveryOwnership(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	mock.ExpectExec(`(?s)UPDATE accounts SET schedulable = \$1.*"health_probe_auto_disabled":false.*WHERE id = \$2 AND deleted_at IS NULL`).WithArgs(false, int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO scheduler_outbox")).WithArgs(service.SchedulerOutboxEventAccountChanged, int64(1), nil, nil, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	repo := newAccountRepositoryWithSQL(client, db, nil)
	require.NoError(t, repo.SetSchedulable(context.Background(), 1, false))
	require.NoError(t, mock.ExpectationsWereMet())
}
