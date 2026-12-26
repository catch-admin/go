package routes

import (
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"plugins/admin/handlers"
	"plugins/admin/middleware"
)

const positionOptions = "permission.positions.options"

func PermissionActions() map[string]string {
	actions := Excel.templateActions()
	actions[positionOptions] = "permission.positions.index"
	return actions
}

func Admin(route *routing.Router) {
	admin := handlers.Admin{}
	guest := route.Middleware(middleware.IPAllowlist{})
	cookies := laravelmiddleware.EncryptCookies{}
	guest.Middleware(cookies).Get("/auth/captcha", handlers.Captcha{}.Show).Name("admin.captcha")
	guest.Middleware(middleware.LoginThrottle{}, cookies).Post("/auth/login", handlers.Login).Name("admin.login")

	signedIn := route.Middleware(middleware.Authenticate{})
	signedIn.Get("/config", handlers.Config{}.Show).Name("admin.config")
	signedIn.Get("/user/login-logs", handlers.MyLoginLog{}.Index).Name("admin.login-logs.index")
	signedIn.Get("/user/info", admin.Profile).Name("admin.info")
	signedIn.Get("/user/profile", handlers.Profile{}.Show).Name("admin.profile.show")
	signedIn.Put("/user/profile", handlers.Profile{}.Update).Name("admin.profile.update")
	signedIn.Put("/user/password", handlers.Password{}.Update).Name("admin.password.update")
	signedIn.Post("/auth/logout", handlers.Logout).Name("admin.logout")

	authorized := signedIn.Middleware(middleware.OperationLog{}, middleware.Permission{})
	permission := authorized.Name("permission.")

	menu := handlers.Menu{}
	permission.Get("/menus", menu.Index).Name("menus.index")
	permission.Get("/menus/{id}", menu.Show).Name("menus.show")
	permission.Post("/menus", menu.Store).Name("menus.store")
	permission.Put("/menus/{id}", menu.Update).Name("menus.update")
	permission.Delete("/menus/{id}", menu.Destroy).Name("menus.destroy")

	role := handlers.Role{}
	permission.Get("/roles", role.Index).Name("roles.index")
	permission.Get("/roles/{id}", role.Show).Name("roles.show")
	permission.Post("/roles", role.Store).Name("roles.store")
	permission.Put("/roles/{id}", role.Update).Name("roles.update")
	permission.Put("/roles/{id}/data-range", handlers.RoleDataRange{}.Update).Name("roles.data-range")
	permission.Delete("/roles/{id}", role.Destroy).Name("roles.destroy")

	permission.Get("/admins", admin.Index).Name("admins.index")
	permission.Post("/admins", admin.Store).Name("admins.store")
	permission.Put("/admins/{id}", admin.Update).Name("admins.update")
	permission.Delete("/admins/{id}", admin.Destroy).Name("admins.destroy")

	department := handlers.Department{}
	permission.Get("/departments", department.Index).Name("departments.index")
	permission.Get("/departments/{id}", department.Show).Name("departments.show")
	permission.Post("/departments", department.Store).Name("departments.store")
	permission.Put("/departments/{id}", department.Update).Name("departments.update")
	permission.Delete("/departments/{id}", department.Destroy).Name("departments.destroy")
	permission.Put("/departments/enable/{id}", department.Enable).Name("departments.enable")

	Excel.Routes(signedIn, authorized)

	position := handlers.Position{}
	permission.Get("/positions", position.Index).Name("positions.index")
	signedIn.Middleware(middleware.Permission{Action: PermissionActions()[positionOptions]}).
		Get("/positions/options", handlers.PositionOptions{}.Index).Name(positionOptions)
	permission.Get("/positions/{id}", position.Show).Name("positions.show")
	permission.Post("/positions", position.Store).Name("positions.store")
	permission.Put("/positions/{id}", position.Update).Name("positions.update")
	permission.Delete("/positions/{id}", position.Destroy).Name("positions.destroy")
	permission.Put("/positions/enable/{id}", position.Enable).Name("positions.enable")

}
