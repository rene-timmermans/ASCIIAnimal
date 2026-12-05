package app

import "time"

// The simulation still runs at 100 ms. Only queue a terminal redraw when the
// visible animation can change. Game input and explicit refreshes bypass this
// schedule, so lower idle redraw rates do not slow controls or the game clock.
// Call while holding uiMu.
func (a *App) animationDueLocked(now time.Time, pet Tamagotchi) bool {
	if a.uiModal {
		return false
	}
	var period time.Duration
	switch {
	case a.activityActive:
		period = 100 * time.Millisecond
	case (a.uiSection == "" || a.uiSection == statusSection) && pet.IsAlive:
		period = 400 * time.Millisecond
		if pet.Sleeping {
			period = 250 * time.Millisecond
		}
	case pet.Sleeping && (a.uiSection == sleepSection || a.uiSection == feedSection || a.uiSection == playSection || a.uiSection == hygieneSection):
		period = time.Second
	default:
		return false
	}
	frame := now.UnixNano() / int64(period)
	if period == a.animationPeriod && frame == a.animationFrame {
		return false
	}
	a.animationPeriod, a.animationFrame = period, frame
	return true
}

func (a *App) trackModal(visible bool) {
	a.uiMu.Lock()
	a.uiModal = visible
	a.uiMu.Unlock()
}
