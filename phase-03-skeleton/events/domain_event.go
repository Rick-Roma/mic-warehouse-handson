// Package events holds the past-tense domain events of the Warehouse BC.
//
// Events are plain, immutable facts carrying primitive payloads only. They do
// NOT import the entities package: this keeps the dependency direction
// entities -> events (the aggregate records events) and avoids an import cycle.
// Nothing here publishes or serializes an event; a later layer (CP5) drains the
// aggregate's pending events and publishes them.
package events

import "time"

// DomainEvent is the common contract every Warehouse fact satisfies.
// Kept deliberately tiny: a name for routing/logging and the instant it happened.
type DomainEvent interface {
	// EventName returns the past-tense event name, e.g. "ArticleCreated".
	EventName() string
	// OccurredAt is the moment the fact was recorded by the aggregate.
	OccurredAt() time.Time
}
