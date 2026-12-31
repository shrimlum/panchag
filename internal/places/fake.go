package places

import "context"

// FakeGeocoder returns fixed results (tests / offline demos).
type FakeGeocoder struct {
	Results []Place
	Err     error
}

// Search implements Geocoder.
func (f FakeGeocoder) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	_ = ctx
	_ = query
	_ = limit
	if f.Err != nil {
		return nil, f.Err
	}
	return append([]Place(nil), f.Results...), nil
}
