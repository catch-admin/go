package requests

type OverviewQuery struct {
	View string `json:"view,omitzero" description:"dashboard 仅返回工作台所需的监控摘要"`
}
