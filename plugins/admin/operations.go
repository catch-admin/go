package admin

import (
	"go.catchadmin.com/catchadmin/exceltask"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tree"

	"plugins/admin/auth"
	"plugins/admin/handlers"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

func operations() []plugin.Operation {
	return []plugin.Operation{
		{Route: "admin.captcha", Summary: "登录页配置和验证码", Description: "获取允许的登录方式和品牌信息，启用验证码时同时返回验证码图片。", Response: handlers.LoginChallenge{}},
		{Route: "admin.login", Summary: "管理员登录", Description: "启用验证码时需提交 captcha。", Body: requests.Login{}, Response: auth.LoginResult{}},
		{Route: "admin.logout", Summary: "退出登录", Description: "结束当前登录会话。"},
		{Route: "admin.config", Summary: "登录后的客户端配置", Description: "读取当前客户端所需的时区、品牌、登录方式、密码规则和上传限制。", Response: handlers.ClientConfig{}},
		{Route: "admin.info", Summary: "当前账号与菜单权限", Description: "查询本人账号信息、可见菜单和操作权限。", Response: handlers.UserInfo{}},
		{Route: "admin.profile.show", Summary: "个人资料", Description: "查看本人的联系方式、所属部门、岗位和角色。", Response: handlers.UserProfile{}},
		{Route: "admin.profile.update", Summary: "更新个人资料", Description: "省略邮箱或手机号会清空对应值。", Body: requests.Profile{}, Response: handlers.UserProfile{}},
		{Route: "admin.password.update", Summary: "修改本人密码", Description: "验证当前密码后更新密码并重置登录会话。", Body: requests.Password{}},
		{Route: "admin.login-logs.index", Summary: "本人登录日志", Description: "按账号、IP 和登录结果分页查看本人的登录记录。", Query: requests.LoginLogFilters{}, Response: models.LoginLog{}, Page: true},

		{Route: "permission.admins.index", Summary: "管理员列表", Description: "按用户名、邮箱或手机号搜索可见账号。指定部门时包含所有下级部门的管理员。", Query: requests.AdminFilters{}, Response: models.Admin{}, Page: true},
		{Route: "permission.admins.store", Summary: "新增管理员", Description: "创建后台账号并分配角色和岗位。", Body: requests.StoreAdmin{}, Response: models.Admin{}},
		{Route: "permission.admins.update", Summary: "编辑管理员", Description: "提交角色或岗位列表会替换对应关联。修改密码或禁用账号会重置其登录会话。", Body: requests.UpdateAdmin{}, Response: models.Admin{}},
		{Route: "permission.admins.destroy", Summary: "删除管理员", Description: "按账号 ID 删除，不能删除超级管理员。"},

		{Route: "permission.departments.index", Summary: "部门管理列表", Description: "按名称和状态筛选部门树，保留匹配部门的上级节点。", Query: requests.DepartmentFilters{}, Response: []*tree.Node[models.Department]{}},
		{Route: "permission.departments.show", Summary: "查询部门详情", Description: "按部门 ID 读取上级、负责人、联系方式和当前状态。", Response: models.Department{}},
		{Route: "permission.departments.store", Summary: "新增部门", Description: "同一上级下部门名称须唯一。", Body: requests.DepartmentForm{}, Response: models.Department{}},
		{Route: "permission.departments.update", Summary: "编辑部门", Description: "名称必填，省略其他字段保留原值。负责人、手机或邮箱传 null 可清空。", Body: requests.DepartmentForm{}, Response: models.Department{}},
		{Route: "permission.departments.destroy", Summary: "删除部门", Description: "只能删除没有下级部门且未关联管理员和角色的部门。"},
		{Route: "permission.departments.enable", Summary: "切换部门启用状态", Description: "先查询部门详情，已达到目标状态时跳过。此操作反转当前状态，并将所有下级部门设为同一状态。"},

		{Route: "permission.roles.index", Summary: "角色列表", Description: "按上下级关系返回角色树。", Response: []*tree.Node[models.Role]{}},
		{Route: "permission.roles.show", Summary: "角色详情", Description: "读取角色及其已分配的权限 ID 和数据范围内的部门 ID。", Response: handlers.RoleDetail{}},
		{Route: "permission.roles.store", Summary: "新增角色", Description: "子角色的权限须在上级角色的授权范围内。", Body: requests.Role{}, Response: models.Role{}},
		{Route: "permission.roles.update", Summary: "编辑角色", Description: "提交权限列表会替换角色授权，移除的权限也会从下级角色收回。", Body: requests.Role{}, Response: models.Role{}},
		{Route: "permission.roles.data-range", Summary: "设置角色数据权限", Description: "仅更新数据范围。自定义范围须提交完整部门列表，切换到其他范围会清空部门关联。", Body: requests.RoleDataRange{}},
		{Route: "permission.roles.destroy", Summary: "删除角色", Description: "删除前须先处理下级角色。"},

		{Route: "permission.menus.index", Summary: "菜单列表", Description: "返回菜单树和可用权限标识，供配置页面和按钮权限。", Response: handlers.MenuList{}},
		{Route: "permission.menus.show", Summary: "菜单详情", Description: "按节点 ID 查询路由、组件与权限配置。", Response: models.Permission{}},
		{Route: "permission.menus.store", Summary: "新增菜单", Description: "创建目录、页面、操作按钮、内嵌页面或外链。", Body: requests.Menu{}, Response: models.Permission{}},
		{Route: "permission.menus.update", Summary: "编辑菜单", Description: "类型和标题必填，省略其他字段保留原值。节点类型和权限标识不可修改。变更启用状态会同步到所有下级节点。", Body: requests.Menu{}, Response: models.Permission{}},
		{Route: "permission.menus.destroy", Summary: "删除菜单", Description: "仅可删除没有子节点的菜单。"},

		{Route: "permission.positions.index", Name: "PositionList", Summary: "岗位列表", Description: "按名称和状态分页查询岗位。", Query: requests.PositionFilters{}, Response: models.Position{}, Page: true},
		{Route: "permission.positions.options", Name: "PositionOptionList", Summary: "岗位选项", Description: "返回不分页的岗位 ID、名称和状态，供分配岗位时选择。", Query: requests.PositionOptionFilters{}, Response: []handlers.PositionOption{}},
		{Route: "permission.positions.show", Name: "PositionDetail", Summary: "岗位详情", Description: "按岗位 ID 读取编码、说明、排序和状态。", Response: models.Position{}},
		{Route: "permission.positions.store", Name: "CreatePosition", Summary: "新增岗位", Description: "创建岗位，提供的岗位编码须唯一。", Body: requests.StorePosition{}, Response: models.Position{}},
		{Route: "permission.positions.update", Name: "UpdatePosition", Summary: "编辑岗位", Description: "名称必填，省略其他字段保留原值。编码或说明传 null 可清空。启停需单独操作。", Body: requests.UpdatePosition{}, Response: models.Position{}},
		{Route: "permission.positions.destroy", Name: "DeletePosition", Summary: "删除岗位", Description: "按岗位 ID 删除记录。如需临时停用，请使用岗位启停操作。"},
		{Route: "permission.positions.enable", Name: "TogglePosition", Summary: "启停岗位", Description: "反转该岗位的当前状态。先查询详情，已达到目标状态时跳过。"},
		{Route: "permission.positions.template", Summary: "下载岗位导入模板", Description: "获取用于批量导入岗位的 Excel 工作簿。", Download: exceltask.XLSXContentType},
		{Route: "permission.positions.import", Summary: "提交岗位导入", Description: "上传 Excel 并创建导入任务。", Body: requests.ExcelUpload{}, Response: exceltask.Submission{}},
		{Route: "permission.positions.export", Summary: "提交岗位导出", Description: "按岗位名称和状态筛选并创建导出任务。", Body: requests.PositionFilters{}, Response: exceltask.Submission{}},
	}
}
