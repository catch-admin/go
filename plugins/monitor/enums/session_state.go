package enums

type SessionState string

const (
	SessionActive  SessionState = "active"
	SessionIdle    SessionState = "idle"
	SessionUnknown SessionState = "unknown"
)

func (s SessionState) Valid() bool {
	return s == SessionActive || s == SessionIdle || s == SessionUnknown
}

type ActivitySource string

const (
	ActivityUnknown   ActivitySource = "unknown"
	ActivityLogin     ActivitySource = "login"
	ActivityOperation ActivitySource = "operation"
)

type UserScope string

const (
	UserScopeSelf UserScope = "self"
	UserScopeAll  UserScope = "all"
)
