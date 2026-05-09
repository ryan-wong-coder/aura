package access

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidReference means a subject, object, relation, or permission is malformed.
	ErrInvalidReference = errors.New("access invalid reference")
	// ErrStoreUnavailable means the external authorization store is unavailable.
	ErrStoreUnavailable = errors.New("access store unavailable")
)

// ErrorCode maps access errors to stable API codes.
func ErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrInvalidReference):
		return "access_invalid_reference"
	case errors.Is(err, ErrStoreUnavailable):
		return "access_store_unavailable"
	default:
		return "access_unknown_error"
	}
}

func invalidReference(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidReference, reason)
}
