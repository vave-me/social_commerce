package domain

import (
	"time"
)

// StadiumV1 snapshot
type StadiumV1 struct {
	Name       string
	City       string
	Country    string
	Capacity   int64
	Location   *Location
	Sections   []StadiumSection
	ImageURL   string
	Facilities []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SnapshotName implements es.Snapshot
func (StadiumV1) SnapshotName() string { return "tickets.StadiumV1" }