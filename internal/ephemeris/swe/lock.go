//go:build cgo && swiss

package swe

import "runtime"

// lock pins the goroutine to one OS thread for the Swiss critical section.
// On Linux, Swiss Ephemeris keeps sidereal mode in thread-local storage, and a
// mutex alone does not stop the Go scheduler from hopping threads between
// swe_set_sid_mode and swe_calc_ut.
func (c *Client) lock() {
	runtime.LockOSThread()
	c.mu.Lock()
}

func (c *Client) unlock() {
	c.mu.Unlock()
	runtime.UnlockOSThread()
}
