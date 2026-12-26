package commands

// Keep command output safe while preserving both errors for callers.
type commandError struct {
	kind, cause error
}

func (e *commandError) Error() string { return e.kind.Error() }

func (e *commandError) Unwrap() []error { return []error{e.kind, e.cause} }
