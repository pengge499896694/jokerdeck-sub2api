package repository

import (
	entsql "entgo.io/ent/dialect/sql"
	"fmt"
)

// JSONPath datetime parsing with silent=true rejects malformed timestamps
// before PostgreSQL casts them. This also supports legacy snapshots whose
// freshness deadline was inferred from twice their initial probe interval.
func accountBillingExpiredFilter(s *entsql.Selector) {
	extra := s.C("extra")
	stamp := func(field string) string {
		return fmt.Sprintf("(jsonb_path_query_first(%s, '$.upstream_billing_probe.%s.datetime()', '{}'::jsonb, true) #>> '{}')::timestamptz", extra, field)
	}
	received, next, fresh := stamp("received_at"), stamp("next_probe_at"), stamp("fresh_until")
	status := extra + "->'upstream_billing_probe'->>'status'"
	deadline := fmt.Sprintf("CASE WHEN jsonb_typeof(%s->'upstream_billing_probe'->'fresh_until') = 'string' THEN %s ELSE CASE WHEN %s = 'ok' AND %s > %s THEN %s + 2 * (%s - %s) END END", extra, fresh, status, next, received, received, next, received)
	s.Where(entsql.ExprP(fmt.Sprintf(`%s->'upstream_billing_probe' IS NOT NULL AND COALESCE(%s,'') <> 'unsupported' AND
 CASE WHEN %s IS NULL THEN %s = 'ok'
 WHEN %s > NOW() + INTERVAL '5 minutes' THEN TRUE
 ELSE %s IS NULL OR %s <= %s OR NOW() > %s END`, extra, status, received, status, received, deadline, deadline, received, deadline)))
}
