package bs

import "errors"

// ErrOutOfRange is returned when an AD/BS date falls outside the loaded civil tables
// or is otherwise not representable (invalid day-of-month, before epoch, unknown year).
var ErrOutOfRange = errors.New("bs date out of supported range")
