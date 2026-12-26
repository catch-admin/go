package settings

import (
	"context"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type OperationLog struct {
	Enabled                bool     `json:"enabled" description:"是否记录操作日志"`
	RecordParams           bool     `json:"record_params" description:"是否记录请求参数"`
	MaxBytes               int      `json:"max_bytes" description:"参数记录字节上限"`
	ExcludeFields          []string `json:"exclude_fields" description:"排除的参数名"`
	Methods                []string `json:"methods" description:"记录的 HTTP 方法"`
	ExcludeActions         []string `json:"exclude_actions" description:"排除的操作标识"`
	SlowMS                 int      `json:"slow_ms" description:"慢请求阈值，毫秒"`
	OperationRetentionDays int      `json:"operation_retention_days" description:"操作日志保留天数"`
	LoginRetentionDays     int      `json:"login_retention_days" description:"登录日志保留天数"`
}

// SystemLogActions labels signed-in System routes that have no role permission.
var SystemLogActions = map[string]string{
	"permission.dicts.options":        "读取字典选项",
	"permission.excel-tasks.download": "下载 Excel",
	"permission.upload.file":          "上传文件",
	"permission.upload.image":         "上传图片",
}

var logMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

var LogOptions = laravel.Once(func(ctx context.Context) (OperationLog, error) {
	return Read(ctx, "operation_log", OperationLog{
		Enabled:        true,
		RecordParams:   true,
		MaxBytes:       5000,
		ExcludeFields:  []string{},
		Methods:        slices.Clone(logMethods),
		ExcludeActions: []string{},
	})
})

func (f *OperationLog) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required),
		rule.Field(&f.RecordParams, rule.Required),
		rule.Field(&f.MaxBytes, rule.Required, rule.Min(1), rule.Max(65536)),
		rule.Field(&f.ExcludeFields, rule.Present, rule.Max(64), rule.Each(rule.Required, rule.Max(128))),
		rule.Field(&f.Methods, rule.Required.Message("system.settings.method_required"), rule.Max(len(logMethods)), rule.Each(rule.Required, rule.In(logMethods...), rule.Distinct)),
		rule.Field(&f.ExcludeActions, rule.Present, rule.Max(256), rule.Each(rule.Required, rule.Max(191), rule.Regex(`^[a-zA-Z][a-zA-Z0-9_.-]*$`), rule.Distinct)),
		rule.Field(&f.SlowMS, rule.Required, rule.Min(0), rule.Max(86400000)),
		rule.Field(&f.OperationRetentionDays, rule.Required, rule.Min(0), rule.Max(3650)),
		rule.Field(&f.LoginRetentionDays, rule.Required, rule.Min(0), rule.Max(3650)),
	)
}

// PruningLogs lets dependent plugins protect source logs by moving a cutoff earlier.
// A zero cutoff disables pruning for that stream.
type PruningLogs struct {
	LoginBefore, OperationBefore time.Time
}

func (*PruningLogs) AtDispatch() bool { return true }
