package clock

import "time"

// System is the production clock implementation.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }
