package domain

import "time"

// Event names
const (
	StadiumCreatedEvent = "tickets.StadiumCreated"
)

// StadiumCreated event payload
type StadiumCreated struct {
	StadiumID  string
	Name       string
	City       string
	Country    string
	Capacity   int64
	Location   Location
	Sections   []StadiumSection
	ImageURL   string
	Facilities []string
	CreatedAt  time.Time
}

// Key implements registry.Registerable
func (StadiumCreated) Key() string { return StadiumCreatedEvent }