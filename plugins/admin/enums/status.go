// Package enums defines the values stored and exposed by the admin plugin.
package enums

type Status int

const (
	StatusEnabled  Status = 1
	StatusDisabled Status = 2
)

func (s Status) Toggle() Status {
	if s == StatusEnabled {
		return StatusDisabled
	}
	return StatusEnabled
}
