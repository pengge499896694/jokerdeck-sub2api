package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AccountHealthSweep 定义分组账号体检任务的 schema。
//
// 一次体检 = 一个任务：对某个分组下的全部账号并发探活，把结果按
// failed / slow / healthy / skipped 分桶，供管理端一键停用或删除。
// 任务异步执行，前端轮询进度与结果。
type AccountHealthSweep struct {
	ent.Schema
}

func (AccountHealthSweep) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "account_health_sweeps"},
	}
}

func (AccountHealthSweep) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("group_id"),
		// group_name 是体检发起时刻的分组名快照：分组被删后任务仍可读。
		field.String("group_name").MaxLen(100).Default(""),
		field.Enum("status").
			Values("pending", "running", "completed", "failed", "cancelled").
			Default("pending"),
		field.Int("concurrency").Default(5),
		field.Int("slow_threshold_ms").Default(20000),
		field.Int("timeout_ms").Default(30000),
		// model_id 为空表示使用各平台的默认测试模型。
		field.String("model_id").MaxLen(100).Optional().Nillable(),
		field.JSON("account_model_ids", map[string]string{}).
			Default(map[string]string{}).
			SchemaType(map[string]string{"postgres": "jsonb"}),
		field.Int("total").Default(0),
		field.Int("succeeded").Default(0),
		field.Int("failed_count").Default(0),
		field.Int("slow_count").Default(0),
		field.Int("healthy_count").Default(0),
		field.Int("skipped_count").Default(0),
		field.String("error_message").
			Optional().
			Nillable().
			SchemaType(map[string]string{"postgres": "text"}),
		field.Int64("created_by").Default(0),
		field.Time("started_at").Optional().Nillable(),
		field.Time("finished_at").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (AccountHealthSweep) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("items", AccountHealthSweepItem.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (AccountHealthSweep) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id", "created_at"),
		index.Fields("created_at"),
	}
}
