package model

import "time"

type Entry struct {
	UserId string
	Name   string
	// UserRpName is the role-play character name, empty until the player sets
	// it in game; Name stays the join key into stats.
	UserRpName  string
	TotalHours  float64
	TotalDeaths int
	TotalKills  int
	// LastOnline is the latest last-online mark across the player's stats
	// documents; nil when the game has not recorded one.
	LastOnline *time.Time
}
