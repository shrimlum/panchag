package muhurta

import "time"

// 1-based indices into a 15-part daytime for Dur Muhurtam.
var durMuhurtamSlot = map[time.Weekday][]int{
	time.Sunday:    {8, 11},
	time.Monday:    {7, 10},
	time.Tuesday:   {2, 9},
	time.Wednesday: {5, 11},
	time.Thursday:  {6, 12},
	time.Friday:    {4, 8},
	time.Saturday:  {3, 10},
}
