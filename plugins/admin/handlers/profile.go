package handlers

import (
	"strings"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"plugins/admin/handlers/requests"
	"plugins/admin/models"
	"plugins/internal/uploads"
)

type Profile struct{}

type AccountInfo struct {
	ID           int64   `json:"id"`
	Username     string  `json:"username"`
	Email        *string `json:"email"`
	Avatar       *string `json:"avatar"`
	IsSuperAdmin bool    `json:"is_super_admin"`
}

func accountInfo(r *web.Request, admin *models.Admin) AccountInfo {
	return AccountInfo{
		ID: admin.ID, Username: admin.Username, Email: admin.Email,
		Avatar: avatarURL(r, admin.Avatar), IsSuperAdmin: admin.IsSuperAdmin,
	}
}

type UserProfile struct {
	AccountInfo
	Mobile     *string  `json:"mobile"`
	Department string   `json:"department"`
	Positions  []string `json:"positions"`
	RoleNames  []string `json:"role_names"`
}

func (Profile) Show(r *web.Request) *web.Response {
	return profileResponse(r, models.CurrentAdmin(r))
}

func (Profile) Update(r *web.Request) *web.Response {
	admin := models.CurrentAdmin(r)
	form, err := requests.ValidateProfile(r, admin.ID)
	if err != nil {
		return api.Fail(err)
	}
	values := db.Values{"username": form.Username, "email": form.Email, "mobile": form.Mobile}
	var uploaded string
	if form.Avatar != nil {
		uploaded, _, err = uploads.Store(r, form.Avatar, storage.Use("public"), uploads.Images, "avatar")
		if err != nil {
			return api.Fail(err)
		}
		values["avatar"] = uploaded
	} else if form.RemoveAvatar {
		values["avatar"] = nil
	}
	previous := admin.Avatar
	if err := model.Update(r, admin, values); err != nil {
		if uploaded != "" {
			deleteAvatar(r, uploaded)
		}
		return api.Fail(err)
	}
	if previous != nil && (uploaded != "" || form.RemoveAvatar) {
		deleteAvatar(r, *previous)
	}
	return profileResponse(r, admin)
}

func avatarURL(r *web.Request, key *string) *string {
	if key == nil || !strings.HasPrefix(*key, uploads.Images) {
		return nil
	}
	link, err := storage.Use("public").URL(r, *key)
	if err != nil {
		r.Report(err)
		return nil
	}
	return &link
}

func deleteAvatar(r *web.Request, path string) {
	if !strings.HasPrefix(path, uploads.Images) {
		return
	}
	if err := storage.Use("public").Delete(r, path); err != nil {
		r.Report(err)
	}
}

func profileResponse(r *web.Request, admin *models.Admin) *web.Response {
	if err := model.Load(db.Writer(r), admin, "department", "positions", "roles"); err != nil {
		return api.Fail(err)
	}
	var department string
	if admin.Department != nil {
		department = admin.Department.Name
	}
	positions := make([]string, len(admin.Positions))
	for i, position := range admin.Positions {
		positions[i] = position.Name
	}
	roles := make([]string, len(admin.Roles))
	for i, role := range admin.Roles {
		roles[i] = role.Name
	}
	return api.OK(UserProfile{
		AccountInfo: accountInfo(r, admin), Mobile: admin.Mobile,
		Department: department, Positions: positions, RoleNames: roles,
	}).WithHeader("Cache-Control", "no-store")
}
