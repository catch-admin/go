package handlers

import (
	"context"
	"strconv"
	"strings"

	"go.catchadmin.com/catchadmin/access"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/excel"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Position struct{}

type PositionOptions struct{}

type PositionOption struct {
	ID     int64        `json:"id"`
	Name   string       `json:"name"`
	Status enums.Status `json:"status"`
}

func positionQuery(f requests.PositionOptionFilters) *model.Builder[models.Position] {
	return model.Query[models.Position]().Scope(f.Apply).OrderBy("sort").OrderBy("id")
}

func (Position) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.PositionFilters]()
	if err != nil {
		return api.Fail(err)
	}
	return api.Page(positionQuery(f.PositionOptionFilters).Paginate(db.Writer(r), f.Page()))
}

func (PositionOptions) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.PositionOptionFilters]()
	if err != nil {
		return api.Fail(err)
	}
	items, err := positionQuery(f).Select("id", "name", "status").Get[PositionOption](db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(items)
}

func (Position) Show(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(position)
}

func (Position) Store(r *web.Request) *web.Response {
	form, err := r.WithContext(db.Writer(r)).Validate[requests.StorePosition]()
	if err != nil {
		return api.Fail(err)
	}
	position, err := createPosition(r, form)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(position)
}

func createPosition(ctx context.Context, form requests.StorePosition) (models.Position, error) {
	var position models.Position
	id, err := strconv.ParseInt(access.Current(ctx).ID, 10, 64)
	if err != nil {
		return position, err
	}
	position = models.Position{
		Name: form.Name, Code: form.Code.Value, Description: form.Description.Value,
		Sort: form.Sort.Value, Status: form.Status.Value, CreatorID: id,
	}
	err = model.Create(ctx, &position)
	return position, err
}

func (Position) Update(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	form, err := requests.ValidatePositionUpdate(r, position.ID)
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Update(r, &position, db.Values{
		"name": form.Name, "code": form.Code, "description": form.Description, "sort": form.Sort,
	}); err != nil {
		return api.Fail(err)
	}
	return api.OK(position)
}

func (Position) Destroy(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Delete(r, &position); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func (Position) Enable(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	status := position.Status.Toggle()
	if err := model.Update(r, &position, db.Values{"status": status}); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

type PositionRow struct {
	Name        string  `excel:"岗位名称"`
	Code        *string `excel:"岗位编码"`
	Description *string `excel:"岗位描述"`
	Sort        int32   `excel:"排序"`
	Status      string  `excel:"状态"`
}

func (Position) Name() string { return "岗位" }

func (Position) TaskName(ctx context.Context) string {
	return lang.Get(ctx, "admin.account.position")
}

func (Position) Import(ctx context.Context, row PositionRow) error {
	var form requests.StorePosition
	form.Name = strings.TrimSpace(row.Name)
	form.Code = validation.Sometimes[*string]{Value: optionalText(row.Code), Present: true}
	form.Description = validation.Sometimes[*string]{Value: optionalText(row.Description), Present: true}
	form.Sort = validation.Sometimes[int32]{Value: row.Sort, Present: true}
	var messages []string
	form.Status.Present = true
	switch strings.TrimSpace(row.Status) {
	case "", "启用":
		form.Status.Value = enums.StatusEnabled
	case "禁用":
		form.Status.Value = enums.StatusDisabled
	}

	invalid, err := validation.Validate(db.Writer(ctx), &form)
	if err != nil {
		return err
	}
	for _, field := range invalid {
		messages = append(messages, field.Messages...)
	}
	if len(messages) > 0 {
		return excel.Reject(strings.Join(messages, "；"))
	}
	_, err = createPosition(ctx, form)
	return err
}

func (Position) Query(_ context.Context, f requests.PositionFilters) (*model.Builder[models.Position], error) {
	return positionQuery(f.PositionOptionFilters), nil
}

func (Position) Map(p models.Position) PositionRow {
	status := "启用"
	if p.Status == enums.StatusDisabled {
		status = "禁用"
	}
	return PositionRow{Name: p.Name, Code: p.Code, Description: p.Description, Sort: p.Sort, Status: status}
}

func optionalText(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}
