package enums

type DataRange int

const (
	DataRangeUnset                    DataRange = 0
	DataRangeAll                      DataRange = 1
	DataRangeCustom                   DataRange = 2
	DataRangeSelf                     DataRange = 3
	DataRangeDepartment               DataRange = 4
	DataRangeDepartmentAndDescendants DataRange = 5
)
