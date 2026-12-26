package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/system/enums"
)

func createAdminExcelTasks(ctx context.Context) error {
	return schema.Create(ctx, "admin_excel_tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("type").Length(16)
		table.String("action")
		table.Text("params")
		table.TinyInteger("status").Default(int(enums.ExcelPending))
		table.Integer("total").Default(0)
		table.Integer("succeeded").Default(0)
		table.Integer("failed").Default(0)
		table.String("disk").Length(64)
		table.String("source").Default("")
		table.String("output").Default("")
		table.String("error").Default("")
		table.BigInteger("creator_id").Unsigned()
		table.Timestamps()
		table.Index("creator_id", "id")
	})
}
