package places

// StaticTimezone is a fixed timezone returned for all coordinates (tests / fallbacks).
type StaticTimezone struct {
	Name string
}

// Lookup implements TimezoneLookup.
func (s StaticTimezone) Lookup(lat, lon float64) (string, error) {
	_ = lat
	_ = lon
	return s.Name, nil
}

// FuncTimezone adapts a function to TimezoneLookup.
type FuncTimezone func(lat, lon float64) (string, error)

// Lookup implements TimezoneLookup.
func (f FuncTimezone) Lookup(lat, lon float64) (string, error) {
	return f(lat, lon)
}
