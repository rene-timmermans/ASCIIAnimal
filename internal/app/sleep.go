package app

import (
	"fmt"
	"time"

	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

type SleepOption struct {
	Name       string
	Duration   time.Duration
	EnergyGain int
	HealthGain int
	Happiness  int
}

var sleepOptions = []SleepOption{
	{Name: "😴 Short Nap (30 min)", Duration: 30 * time.Minute, EnergyGain: 20, HealthGain: 5, Happiness: 5},
	{Name: "😪 Medium Sleep (2 hours)", Duration: 2 * time.Hour, EnergyGain: 50, HealthGain: 15, Happiness: 10},
	{Name: "😴 Long Sleep (6 hours)", Duration: 6 * time.Hour, EnergyGain: 80, HealthGain: 25, Happiness: 15},
	{Name: "😴 Full Night (8 hours)", Duration: 8 * time.Hour, EnergyGain: 100, HealthGain: 30, Happiness: 20},
}

func (a *App) generateSleepList(listSleep *tview.List) {
	defer preserveSelection(listSleep)()
	listSleep.Clear()

	t, ok := a.tamagotchiSnapshot()
	if !ok {
		listSleep.AddItem(a.tr("No tamagotchi available."), "", 0, nil)
		return
	}

	if !t.IsAlive {
		listSleep.AddItem(a.tr("Your tamagotchi has passed away... 💔"), "", 0, nil)
		listSleep.AddItem(a.tr("Cannot put a dead tamagotchi to sleep"), "", 0, nil)
		return
	}

	if t.Sleeping {
		listSleep.AddItem(a.sleepRemainingText(t), "", 0, nil)
		listSleep.AddItem(a.tr("Wake up — keep only the rest already earned"), "", 0, a.wakePet)
		listSleep.AddItem(a.tr("Other care waits until your pet wakes up."), "", 0, nil)
		return
	}
	listSleep.AddItem(a.tr("Sleep takes time; gains arrive gradually. Durations use the 50% pace."), "", 0, nil)
	listSleep.AddItem(a.tr("=== SLEEP OPTIONS ==="), "", 0, nil)
	listSleep.AddItem("", "", 0, nil) // Empty line

	for i, sleep := range sleepOptions {
		sleepIndex := i // Capture the index for the closure
		listSleep.AddItem(
			fmt.Sprintf(a.tr("%s (Energy: +%d, Health: +%d, Happiness: +%d)"),
				a.tr(sleep.Name), sleep.EnergyGain, sleep.HealthGain, sleep.Happiness),
			"",
			0,
			func() { a.startCare("sleep", sleepIndex) },
		)
	}

	listSleep.AddItem("", "", 0, nil) // Empty line
	listSleep.AddItem(a.tr("=== SLEEP INFO ==="), "", 0, nil)
	listSleep.AddItem(fmt.Sprintf(a.tr("Current Energy: %d/100"), t.Energy), "", 0, nil)
	listSleep.AddItem(fmt.Sprintf(a.tr("Current Health: %d/100"), t.Health), "", 0, nil)
	listSleep.AddItem(fmt.Sprintf(a.tr("Current Happiness: %d/100"), t.Happiness), "", 0, nil)
	listSleep.AddItem(fmt.Sprintf(a.tr("Last Sleep: %s"), t.LastSleep.Format("15:04")), "", 0, nil)

	// Show sleep recommendation
	if t.Energy < 30 {
		listSleep.AddItem("", "", 0, nil) // Empty line
		listSleep.AddItem(a.tr("💡 Recommendation: Your tamagotchi is tired!"), "", 0, nil)
		listSleep.AddItem(a.tr("   Consider a longer sleep to restore energy."), "", 0, nil)
	}
}

func (a *App) putTamagotchiToSleep(sleepIndex int) {
	if sleepIndex < 0 || sleepIndex >= len(sleepOptions) {
		return
	}

	sleep := sleepOptions[sleepIndex]
	now := time.Now()

	a.stateMu.Lock()
	if a.currentTamagotchi == nil || !a.currentTamagotchi.IsAlive || a.currentTamagotchi.Energy > 60 || a.currentTamagotchi.Sleeping {
		a.stateMu.Unlock()
		return
	}

	a.currentTamagotchi.Sleeping = true
	a.currentTamagotchi.Sleep = config.SleepState{Option: sleepIndex}
	a.currentTamagotchi.LastSleep = now
	a.stateMu.Unlock()
	a.updateConfigFromState()
	a.requestRefresh()
	a.addLocalizedEvent("SLEEP", "Started sleeping: %s.", translatedArgument(sleep.Name))
}

// Called under stateMu; proportional integer differences prevent duplicate
// rewards across saves, speed changes, short updates and early waking.
func (a *App) advanceSleepLocked(elapsed time.Duration) {
	t := a.currentTamagotchi
	if !t.Sleeping {
		return
	}
	s := sleepOptions[t.Sleep.Option]
	before := t.Sleep.Elapsed
	scaled := time.Duration(float64(elapsed) * float64(defaultUpdateInterval) / float64(a.updateInterval))
	t.Sleep.Elapsed = minDuration(s.Duration, before+scaled)
	gain := func(total int) int {
		return int(int64(total)*int64(t.Sleep.Elapsed)/int64(s.Duration)) - int(int64(total)*int64(before)/int64(s.Duration))
	}
	t.Energy = min(100, t.Energy+gain(s.EnergyGain))
	// Sleep does not heal through neglect or resurrect a pet.
	if needsMet(*t) {
		t.Health = min(100, t.Health+gain(s.HealthGain))
	}
	t.Happiness = min(moodCap(*t), t.Happiness+gain(s.Happiness))
	if t.Sleep.Elapsed >= s.Duration {
		t.Sleeping = false
		a.addLocalizedEvent("SLEEP", "Your pet woke up after %s.", translatedArgument(s.Name))
	}
}

func (a *App) sleepRemainingText(t Tamagotchi) string {
	a.stateMu.RLock()
	interval := a.updateInterval
	a.stateMu.RUnlock()
	remaining := sleepOptions[t.Sleep.Option].Duration - t.Sleep.Elapsed
	realRemaining := time.Duration(float64(remaining) * float64(interval) / float64(defaultUpdateInterval))
	return fmt.Sprintf(a.tr("Sleeping — remaining: %s (z: sleep menu)"), a.duration(realRemaining.Round(time.Second)))
}

func (a *App) wakePet() {
	a.stateMu.Lock()
	if a.currentTamagotchi == nil || !a.currentTamagotchi.Sleeping {
		a.stateMu.Unlock()
		return
	}
	a.currentTamagotchi.Sleeping = false
	a.stateMu.Unlock()
	a.addLocalizedEvent("SLEEP", "Woke up early; only elapsed rest counts.")
	a.updateConfigFromState()
	a.requestRefresh()
}

func (a *App) sleepPage() (title string, content tview.Primitive) {
	listSleep := a.viewsList["sleep"]
	if listSleep == nil {
		listSleep = getList()
		a.viewsList["sleep"] = listSleep
	}

	a.generateSleepList(listSleep)

	title = sleepSection
	return title, tview.NewFlex().
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(listSleep, 0, 1, true), 0, 1, true)
}

func (a *App) sleepingCareMenu(list *tview.List, t Tamagotchi) bool {
	if !t.Sleeping {
		return false
	}
	list.AddItem(a.sleepRemainingText(t), "", 0, nil)
	list.AddItem(a.tr("Other care waits until your pet wakes up."), "", 0, nil)
	list.AddItem(a.tr("Wake up — keep only the rest already earned"), "", 0, func() { a.wakePet(); a.returnToStatus() })
	return true
}
