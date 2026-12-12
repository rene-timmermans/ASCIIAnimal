package app

import (
	"github.com/rene-timmermans/asciianimal/internal/config"
	"time"
)

type Tamagotchi struct {
	PauseOnExit      bool
	PausesUsed       int
	Sleep            config.SleepState
	Sleeping         bool
	Died             time.Time
	AgeTicks         int64
	artHeightLimit   int  // temporary drawing budget, never saved
	compactArt       bool // transient viewport choice; never part of a save
	Species          string
	HealthyTicks     int
	Cleanliness      int
	GroomTicks       int
	DiaperDayTicks   int
	DiaperEventCount int
	DiaperNextEvent  int
	DiaperEvents     [5]int
	Diaper           int
	LastChange       time.Time
	Grooming         int
	CareTicks        int
	SatedTicks       float64 // ticks a freshly fed pet stays full (Hunger 0)
	BoredTicks       int     // ticks towards the next point of boredom
	LastWash         time.Time
	LastBrush        time.Time
	Name             string
	Age              int
	Hunger           int
	Happiness        int
	Health           int
	Energy           int
	Weight           float64
	Stage            string
	Created          time.Time
	LastFed          time.Time
	LastPlay         time.Time
	LastSleep        time.Time
	IsAlive          bool
	DeathCause       string // starvation, overfeeding, dirt, diaper or brushing
}

type GameEvent struct {
	MessageKey  string
	MessageArgs []any
	Type        string
	Message     string
	Timestamp   time.Time
}

type Food struct {
	Treat      bool
	Name       string
	Nutrition  int
	Happiness  int
	Energy     int
	WeightGain float64
}
