package electional

import "errors"

var (
	// ErrBirthDateRequired is returned when a purpose needs birth_date.
	ErrBirthDateRequired = errors.New("birth_date required")
	// ErrUnknownPurpose is returned for an unknown purpose id.
	ErrUnknownPurpose = errors.New("unknown purpose")
	// ErrUnsupportedMonthPurpose is returned when /muhurta/month is used for a non year-calendar purpose.
	ErrUnsupportedMonthPurpose = errors.New("month scan unsupported for purpose")
)
