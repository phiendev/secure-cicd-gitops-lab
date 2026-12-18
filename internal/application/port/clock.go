package port

import "time"

// Clock provides the current time. Implemented in the platform layer.
type Clock interface {
	Now() time.Time
}
