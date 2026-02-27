package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type DeviceData struct {
	ent.Schema
}

func (DeviceData) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique().
			Comment("数据唯一标识"),
		field.String("device_id").
			Comment("设备唯一标识"),
		field.String("product_key").
			Comment("产品Key"),
		field.String("device_key").
			Comment("设备Key"),
		field.String("data_type").
			Default("telemetry").
			Comment("数据类型"),
		field.JSON("payload", map[string]interface{}{}).
			Comment("数据载荷"),
		field.Int64("timestamp").
			Comment("时间戳"),
		field.Text("raw_payload").
			Optional().
			Comment("原始数据"),
	}
}

func (DeviceData) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", Device.Type).
			Ref("data").
			Field("device_id").
			Unique().
			Required(),
	}
}

func (DeviceData) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("device_id", "timestamp"),
		index.Fields("product_key", "device_key"),
		index.Fields("timestamp"),
	}
}
