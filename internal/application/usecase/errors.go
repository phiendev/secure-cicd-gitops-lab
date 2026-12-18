package usecase

import "errors"

// ErrFindingIDRequired is returned when a use case receives a blank finding id.
var ErrFindingIDRequired = errors.New("finding id is required")
