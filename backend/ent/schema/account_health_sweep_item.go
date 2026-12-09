package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AccountHealthSweepItem 定义体检明细的 schema：每个账号一行。
//
// verdict 是分桶结论：
//   - healthy：探活成功且耗时低于慢阈值
//   - slow：探活成功但耗时达到慢阈值
//   - failed：探活报错（含超时/传输层失败）
//   - skipped：体检开始前账号已不可调度/已停用，未发请求
type AccountHealthSweepItem struct {
	ent.Schema
}

func (AccountHealthSweepItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "account_health_sweep_items"},
	}
}

func (AccountHealthSweepItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("sweep_id"),
		field.Int64("account_id"),
		// account_name / platform 是快照：账号被删除后结果仍可读。
		field.String("account_name").MaxLen(100).Default(""),
		field.String("platform").MaxLen(50).Default(""),
		// snapshot_* 记录体检发起时刻的账号状态，处置前用于漂移检查。
		field.Bool("snapshot_schedulable").Default(true),
		field.String("snapshot_status").MaxLen(20).Default(""),
		field.Enum("verdict").
			Values("healthy", "slow", "failed", "skipped").
			Default("skipped"),
		// http_status 为空表示未拿到响应（传输层失败/未发请求）。
		field.Int("http_status").Optional().Nillable(),
		field.Int("latency_ms").Default(0),
		field.String("error_category").MaxLen(40).Default(""),
		field.String("error_message").
			Default("").
			SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.String("probe_model").MaxLen(100).Default(""),
		field.Time("finished_at").Default(time.Now),
	}
}

func (AccountHealthSweepItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sweep", AccountHealthSweep.Type).
			Ref("items").
			Field("sweep_id").
			Unique().
			Required(),
	}
}

func (AccountHealthSweepItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sweep_id", "account_id").Unique(),
		index.Fields("sweep_id", "verdict"),
	}
}
