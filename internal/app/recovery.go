package app

// Health itself is excluded: a sick pet can recover if its needs are met.
// Hunger is inverted: 60 hunger means 40% of its need for food is still met.
// A sick pet cannot feel happier than its health allows (healthMoodCap), so
// it is happy enough within sickMoodMargin of that ceiling; otherwise it could
// never recover, or only by playing again every time boredom costs a point.
func needsMet(t Tamagotchi) bool {
	happyEnough := t.Happiness >= min(40, healthMoodCap(t)-sickMoodMargin)
	return t.IsAlive && t.Hunger <= 60 && happyEnough && t.Energy >= 40 && t.Cleanliness >= 40 && ageCareLevel(t) >= 40
}

// sickMoodMargin is how far below its health's mood ceiling a sick pet may
// be and still recover: about four hours of boredom at normal speed.
const sickMoodMargin = 10

func (a *App) resetRecoveryIfNeededLocked() {
	if t := a.currentTamagotchi; t != nil && !needsMet(*t) {
		t.HealthyTicks = 0
	}
}

func (a *App) applyRecoveryLocked() {
	t := a.currentTamagotchi
	if t == nil {
		return
	}
	if !needsMet(*t) || t.Health >= 100 {
		t.HealthyTicks = 0
		return
	}
	t.HealthyTicks++
	// Five consecutive periods of good care: 24 minutes at normal speed.
	if t.HealthyTicks >= 5 {
		t.Health = min(100, t.Health+1)
		t.HealthyTicks = 0
	}
}

func (a *App) recoveryStatus(t Tamagotchi) string {
	if !t.IsAlive {
		return a.tr("Recovery: unavailable — your pet has passed away")
	}
	if t.Health >= 100 {
		return a.tr("Recovery: fully healthy")
	}
	if !needsMet(t) {
		return a.tr("Recovery: keep needs at least 40% (Hunger at most 60%)")
	}
	a.stateMu.RLock()
	interval := a.updateInterval
	a.stateMu.RUnlock()
	return a.tr("Recovery: +1 health per ") + a.duration(5*interval) + a.tr(" of sustained good care")
}
