package enums

type ExcelStatus int

const (
	ExcelPending   ExcelStatus = 1
	ExcelRunning   ExcelStatus = 2
	ExcelCompleted ExcelStatus = 3
	ExcelFailed    ExcelStatus = 4
)
