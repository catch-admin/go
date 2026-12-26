package system

import (
	"go.catchadmin.com/catchadmin/exceltask"
	"go.catchadmin.com/catchadmin/plugin"

	"plugins/admin/auth"
	adminrequests "plugins/admin/handlers/requests"
	adminmodels "plugins/admin/models"
	"plugins/internal/settings"
	"plugins/system/files"
	"plugins/system/handlers"
	"plugins/system/handlers/requests"
	"plugins/system/internal/disks"
	"plugins/system/internal/storageconfig"
	"plugins/system/models"
)

func operations() []plugin.Operation {
	return []plugin.Operation{
		{Route: "permission.settings.index", Summary: "读取系统设置", Description: "查询基础、登录、安全、操作日志和上传配置，修改前先读取当前值。", Response: handlers.SettingsDetail{}},
		{Route: "permission.settings.update", Name: "UpdateBasicSettings", When: "group=basic", Summary: "按分组更新系统设置", Description: "用路径参数 group 选择分组，按对应分支提交完整配置：basic 基础设置、login 登录设置、security 安全设置、operation_log 操作日志、upload 上传设置。", Body: settings.Basic{}, Response: settings.Basic{}},
		{Route: "permission.settings.update", Name: "UpdateLoginSettings", When: "group=login", Body: settings.Login{}, Response: settings.Login{}},
		{Route: "permission.settings.update", Name: "UpdateSecuritySettings", When: "group=security", Body: settings.Security{}, Response: settings.Security{}},
		{Route: "permission.settings.update", Name: "UpdateLogSettings", When: "group=operation_log", Body: settings.OperationLog{}, Response: settings.OperationLog{}},
		{Route: "permission.settings.update", Name: "UpdateUploadSettings", When: "group=upload", Body: settings.Upload{}, Response: settings.Upload{}},
		{Route: "admin.captcha-preview", Summary: "预览登录验证码", Description: "按给定样式生成验证码预览，不保存登录设置。", Body: settings.Captcha{}, Response: auth.Captcha{}},
		{Route: "permission.login-logs.index", Summary: "登录日志", Description: "按账号、IP 和登录结果分页查询可见范围内的登录记录。", Query: adminrequests.LoginLogFilters{}, Response: adminmodels.LoginLog{}, Page: true},
		{Route: "permission.plugins.index", Summary: "插件列表", Description: "查询插件标识、依赖关系与启用状态。", Response: []handlers.PluginView{}},
		{Route: "permission.plugins.enable", Summary: "启用插件", Description: "按插件标识启用已注册插件，先确认依赖状态。"},
		{Route: "permission.plugins.disable", Summary: "停用插件", Description: "按插件标识停用插件，先检查依赖该插件的其他插件。"},

		{Route: "permission.operation-logs.index", Summary: "操作日志列表", Description: "默认查询本人操作，scope 传 all 可查看权限范围内的操作记录。", Query: requests.OperationLogFilters{}, Response: handlers.OperationLogRow{}, Page: true},
		{Route: "admin.notifications.index", Summary: "本人通知列表", Description: "按类别和未读状态分页查询，支持指定通知编号上限。", Query: requests.NotificationFilters{}, Response: models.Notification{}, Page: true},
		{Route: "admin.notifications.summary", Summary: "本人通知摘要", Description: "查询未读数量，可按通知类别统计。", Query: requests.NotificationSummaryFilters{}, Response: handlers.NotificationSummaryResponse{}},
		{Route: "admin.notifications.read", Summary: "标记本人通知已读", Description: "按通知 ID 将单条消息标为已读。", Response: models.Notification{}},
		{Route: "admin.notifications.read-all", Summary: "批量标记本人通知已读", Description: "仅处理编号不超过 through_id 的通知，可限定类别。", Body: requests.NotificationRange{}, Response: handlers.NotificationReadCount{}},

		{Route: "admin.excel-tasks.index", Summary: "本人导入导出记录", Description: "查询当前账号的 Excel 任务进度和执行结果。", Response: models.ExcelTask{}, Page: true},
		{Route: "permission.excel-tasks.download", Summary: "下载任务结果", Description: "按任务 ID 下载本人的 Excel 结果文件。", Download: exceltask.XLSXContentType},

		{Route: "permission.upload.file", Summary: "上传文件", Description: "将文件上传到指定目录。", Body: requests.Upload{}, Response: handlers.UploadResponse{}},
		{Route: "permission.upload.image", Summary: "上传图片", Description: "按图片上传设置处理图片并保存到指定目录。", Body: requests.Upload{}, Response: handlers.UploadResponse{}},
		{Route: "permission.files.index", Summary: "文件列表", Description: "按目录、名称、文件类型和存储厂商分页查询可见文件。", Query: requests.FileFilters{}, Response: handlers.FileRow{}, Page: true},
		{Route: "permission.files.summary", Summary: "文件目录和统计", Description: "按筛选条件汇总文件数量和目录信息。", Query: requests.FileSearch{}, Response: handlers.FileSummaryResponse{}},
		{Route: "permission.files.show", Summary: "文件详情", Description: "按文件 ID 获取文件属性与存储信息。", Response: handlers.FileDetail{}},
		{Route: "permission.files.download", Name: "FileContent", Summary: "读取文件或生成分享链接", Description: "传 share_minutes 时生成本地私有文件的限时分享链接。", Query: requests.FileContentQuery{}, Download: "*/*"},
		{Route: "permission.files.download", Name: "FileShare", When: "share_minutes", Query: files.ShareQuery{}, Response: ""},
		{Route: "permission.files.update", Summary: "重命名文件", Description: "修改文件的显示名称。", Body: requests.RenameFile{}},
		{Route: "permission.files.move", Summary: "移动文件", Description: "将指定文件 ID 列表批量移到目标目录。", Body: requests.MoveFiles{}, Response: handlers.FileChangeResult{}},
		{Route: "permission.files.destroy", Summary: "删除文件", Description: "按文件 ID 列表批量删除文件。", Body: requests.FileIDs{}, Response: handlers.FileChangeResult{}},
		{Route: "permission.file-folders.store", Summary: "新建目录", Description: "在指定父目录下创建子目录。", Body: requests.FileFolder{}, Response: models.FileFolder{}},
		{Route: "permission.file-folders.update", Summary: "编辑目录", Description: "可修改目录名称和上级目录。", Body: requests.FileFolder{}, Response: models.FileFolder{}},
		{Route: "permission.file-folders.destroy", Summary: "删除目录", Description: "仅可删除没有子目录和有效文件的空目录。"},

		{Route: "permission.file-storage-providers.index", Summary: "存储厂商和地域", Description: "列出配置存储连接时可选的厂商和区域。", Response: []disks.Provider{}},
		{Route: "permission.file-storages.index", Summary: "存储列表", Description: "读取存储配置、版本号和默认存储状态。", Response: []handlers.StorageRow{}},
		{Route: "permission.file-storage-checks.store", Summary: "检测存储连接", Description: "按 action 和厂商填写连接参数，保存或启用存储时使用检测返回的 check_id。", Body: requests.StorageCheck{}, Response: storageconfig.CheckResult{}},
		{Route: "permission.file-storage-checks.complete", Summary: "确认直传检测", Description: "提交直传测试文件的上传结果，完成存储连接检测。", Body: requests.CompleteStorageCheck{}, Response: storageconfig.CheckResult{}},
		{Route: "permission.file-storages.store", Summary: "新增存储", Description: "提交 create 检测返回的 check_id 创建存储。", Body: requests.StoreStorage{}, Response: handlers.StorageSaved{}},
		{Route: "permission.file-storages.update", Summary: "编辑存储", Description: "提交 edit 检测返回的 check_id 和当前配置版本。", Body: requests.UpdateStorage{}, Response: handlers.StorageSaved{}},
		{Route: "permission.file-storages.default", Summary: "切换默认存储", Description: "指定目标存储以及原默认存储的编号和版本。", Body: storageconfig.DefaultChange{}, Response: handlers.StorageID{}},
		{Route: "permission.file-storages.status", Summary: "启停文件存储", Description: "启用须提交 enable 检测返回的 check_id 并返回存储信息，停用返回 null。", Body: requests.StorageStatus{}, Response: (*handlers.StorageSaved)(nil)},

		{Route: "permission.schedule-handlers.index", Summary: "定时任务处理器", Description: "查询可用于创建定时任务的处理器标识和名称。", Response: map[string]string{}},
		{Route: "permission.schedules.index", Summary: "定时任务列表", Description: "按任务名称、处理器和启用状态筛选计划任务。", Query: requests.ScheduleFilters{}, Response: models.Schedule{}, Page: true},
		{Route: "permission.schedules.store", Summary: "新增定时任务", Description: "选择已注册的处理器并指定 Cron 表达式和运行参数。新任务默认停用。", Body: requests.ScheduleForm{}, Response: models.Schedule{}},
		{Route: "permission.schedules.update", Summary: "编辑定时任务", Description: "名称、处理器和执行周期必填。省略运行参数或调度选项保留原值。运行参数传空字符串可清空。更改状态请使用启停接口。", Body: requests.ScheduleForm{}, Response: models.Schedule{}},
		{Route: "permission.schedules.enable", Summary: "启停定时任务", Description: "设置任务是否按计划自动运行。", Body: requests.StatusForm{}},
		{Route: "permission.schedules.destroy", Summary: "删除定时任务", Description: "按任务 ID 删除计划任务。"},
		{Route: "permission.schedule-runs.index", Summary: "定时任务执行记录", Description: "按任务、触发方式、执行结果和开始时间分页查询运行历史。", Query: requests.ScheduleRunFilters{}, Response: models.ScheduleRun{}, Page: true},
		{Route: "permission.schedule-runs.store", Summary: "立即执行定时任务", Description: "按任务 ID 手动触发一次执行，无需等待下次调度。"},

		{Route: "permission.dicts.index", Summary: "数据字典列表", Description: "按字典名称、编码和状态分页查询。", Query: requests.DictFilters{}, Response: models.Dict{}, Page: true},
		{Route: "permission.dicts.options", Summary: "字典选项和当前值回显", Description: "按字典编码查询可选项，可传入已有值用于表单回显。", Query: requests.DictOptionFilters{}, Response: []models.DictOption{}},
		{Route: "permission.dicts.store", Summary: "新增数据字典", Description: "新字典默认启用。创建后可按其 ID 添加字典项。", Body: requests.StoreDict{}, Response: models.Dict{}},
		{Route: "permission.dicts.update", Summary: "编辑数据字典", Description: "更新名称或说明，编码不可修改。更改状态请使用启停接口。", Body: requests.DictForm{}, Response: models.Dict{}},
		{Route: "permission.dicts.enable", Summary: "启停数据字典", Description: "按字典 ID 设置目标状态。", Body: requests.StatusForm{}},
		{Route: "permission.dicts.destroy", Summary: "删除数据字典", Description: "只能删除空字典。存在字典项时返回 409。"},

		{Route: "permission.dict-items.index", Summary: "字典项列表", Description: "按字典 ID 查询明细，支持标签模糊搜索和值精确匹配。", Query: requests.DictItemFilters{}, Response: models.DictItem{}, Page: true},
		{Route: "permission.dict-items.store", Summary: "新增字典项", Description: "在路径参数 dict 指定的字典中添加标签和值。新字典项默认启用。", Body: requests.DictItemFields[string]{}, Response: models.DictItem{}},
		{Route: "permission.dict-items.update", Summary: "编辑字典项", Description: "所属字典和字典值不可修改。更改状态请使用启停接口。", Body: requests.DictItemForm{}, Response: models.DictItem{}},
		{Route: "permission.dict-items.enable", Summary: "启停字典项", Description: "按字典 ID 和字典项 ID 设置目标状态。", Body: requests.StatusForm{}},
		{Route: "permission.dict-items.destroy", Summary: "删除字典项", Description: "删除指定字典中的单个选项。"},
	}
}
