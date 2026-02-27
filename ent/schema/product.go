package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Product struct {
	ent.Schema
}

func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique().
			Comment("产品唯一标识"),
		field.String("name").
			Comment("产品名称"),
		field.String("product_type").
			Comment("产品类型"),
		field.Text("description").
			Optional().
			Comment("产品描述"),
		field.String("manufacturer").
			Optional().
			Comment("制造商"),
		field.String("model").
			Optional().
			Comment("型号"),
		field.JSON("specifications", map[string]interface{}{}).
			Optional().
			Comment("产品规格"),
		field.JSON("metadata", map[string]interface{}{}).
			Optional().
			Comment("产品元数据"),
		field.Bool("enabled").
			Default(true).
			Comment("是否启用"),
		field.Int64("created_at").
			DefaultFunc(func() int64 { return 0 }).
			Comment("创建时间"),
		field.Int64("updated_at").
			DefaultFunc(func() int64 { return 0 }).
			Comment("更新时间"),
	}
}

func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("devices", Device.Type),
	}
}
