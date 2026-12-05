package app

import (
	"testing"
	"time"
)

func TestRedrawSchedulePreservesAnimationRates(t *testing.T) {
	for _, tc := range []struct {
		name, section               string
		active, modal, alive, sleep bool
		want                        int
	}{
		{name: "idle", section: statusSection, alive: true, want: 25},
		{name: "sleeping", section: statusSection, alive: true, sleep: true, want: 40},
		{name: "game", section: playSection, active: true, alive: true, want: 100},
		{name: "static menu", section: optionsSection, alive: true, want: 0},
		{name: "sleep countdown", section: sleepSection, alive: true, sleep: true, want: 10},
		{name: "quit question", section: statusSection, modal: true, alive: true, want: 0},
		{name: "dead", section: statusSection, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &App{uiSection: tc.section, activityActive: tc.active, uiModal: tc.modal}
			pet := Tamagotchi{IsAlive: tc.alive, Sleeping: tc.sleep}
			before := pet
			start := time.Unix(1000, 0)
			count := 0
			for i := 0; i < 100; i++ {
				if a.animationDueLocked(start.Add(time.Duration(i)*100*time.Millisecond), pet) {
					count++
				}
			}
			if count != tc.want {
				t.Fatalf("redraws per 10s: %d want %d", count, tc.want)
			}
			if pet != before {
				t.Fatal("display schedule changed game state")
			}
		})
	}
}
