package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Device struct {
	ent.Schema
}

func (Device) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique().
			Comment("设备唯一标识"),
		field.String("name").
			Comment("设备名称"),
		field.String("device_type").
			Comment("设备类型"),
		field.String("protocol").
			Comment("通信协议"),
		field.String("endpoint").
			Comment("设备端点"),
		field.Text("description").
			Optional().
			Comment("设备描述"),
		field.String("status").
			Default("offline").
			Comment("设备状态"),
		field.String("product_id").
			Optional().
			Comment("关联产品ID"),
		field.String("product_key").
			Optional().
			Comment("产品Key"),
		field.String("device_key").
			Optional().
			Comment("设备Key"),
		field.JSON("config", map[string]interface{}{}).
			Optional().
			Comment("设备配置"),
		field.JSON("metadata", map[string]interface{}{}).
			Optional().
			Comment("设备元数据"),
		field.Bool("enabled").
			Default(false).
			Comment("是否启用"),
		field.Int64("created_at").
			DefaultFunc(func() int64 { return 0 }).
			Comment("创建时间"),
		field.Int64("updated_at").
			DefaultFunc(func() int64 { return 0 }).
			Comment("更新时间"),
	}
}

func (Device) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("product", Product.Type).
			Ref("devices").
			Field("product_id").
			Unique(),
		edge.To("data", DeviceData.Type),
	}
}
