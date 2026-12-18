package port

// IDGenerator creates unique identifiers for new aggregates.
type IDGenerator interface {
	NewID() string
}
