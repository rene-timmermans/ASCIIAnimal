package app

import (
	"fmt"
	"math"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Piecewise geometric interpolation keeps both halves of the scale useful.
func hungerDuration(speed int) time.Duration {
	speed = max(0, min(100, speed))
	if speed == 0 {
		return 7 * 24 * time.Hour
	}
	if speed == 50 {
		return 8 * time.Hour
	}
	if speed == 100 {
		return 5 * time.Minute
	}
	low, high, fraction := float64(7*24*time.Hour), float64(8*time.Hour), float64(speed)/50
	if speed > 50 {
		low, high, fraction = float64(8*time.Hour), float64(5*time.Minute), float64(speed-50)/50
	}
	return time.Duration(low * math.Pow(high/low, fraction))
}

func preserveSelection(list *tview.List) func() {
	index := list.GetCurrentItem()
	return func() {
		if n := list.GetItemCount(); n > 0 {
			list.SetCurrentItem(min(index, n-1))
		}
	}
}

// Players choose the pace between these bounds: slow enough that a pet is
// raised over days of patient care rather than finished in an afternoon.
const playerSpeedMin, playerSpeedMax = 40, 60

// clampPlayerSpeed keeps a pace within the range players can choose.
func clampPlayerSpeed(speed int) int {
	return max(playerSpeedMin, min(playerSpeedMax, speed))
}

// setSpeed sets the pace as the Options page does: within the player range,
// or anywhere from 0 to 100% once the full range is unlocked this session.
func (a *App) setSpeed(speed int) {
	if !a.fullSpeedRange {
		speed = clampPlayerSpeed(speed)
	}
	a.applySpeed(speed)
}

// applySpeed sets any pace from 0 to 100 percent and rescales the running
// hunger timer.
func (a *App) applySpeed(speed int) {
	speed = max(0, min(100, speed))
	a.stateMu.Lock()
	interval := hungerDuration(speed) / 100
	// Preserve the fraction of a hunger point already elapsed.
	if a.updateInterval > 0 {
		a.timeAccumulator = time.Duration(float64(a.timeAccumulator) / float64(a.updateInterval) * float64(interval))
	}
	a.updateInterval = interval
	a.stateMu.Unlock()
	a.Config.App.SpeedPercent = speed
	a.saveSettings()
	a.requestRefresh()
}

func (a *App) toggleExitPause(list *tview.List) {
	a.stateMu.Lock()
	pet := a.currentTamagotchi
	if !pet.IsAlive || pet.PausesUsed >= pauseLimit {
		a.stateMu.Unlock()
		return
	}
	pet.PauseOnExit = !pet.PauseOnExit
	a.stateMu.Unlock()
	if err := a.saveSettings(); err != nil {
		a.stateMu.Lock()
		pet.PauseOnExit = !pet.PauseOnExit
		a.stateMu.Unlock()
		a.updateConfigFromState()
		a.showSaveError(err)
	}
	a.generateOptionsList(list)
}

func (a *App) generateOptionsList(list *tview.List) {
	defer preserveSelection(list)()
	list.Clear()
	list.AddItem(fmt.Sprintf(a.tr("Language: %s"), languageNames[normalizeLanguage(a.Config.App.Language)]), "", 0, func() { a.cycleLanguage(1) })
	for _, language := range languageCodes {
		code := language
		list.AddItem("  "+languageNames[code], "", 0, func() { a.setLanguage(code) })
	}
	list.AddItem("", "", 0, nil)
	pauseRow := -1
	if pet, ok := a.tamagotchiSnapshot(); ok && pet.IsAlive {
		var pause func()
		setting := a.tr("Off")
		if pet.PauseOnExit {
			setting = a.tr("On")
		}
		label := fmt.Sprintf(a.tr("Pause on next quit: %s (lives left: %d/%d)"), setting, pauseLimit-pet.PausesUsed, pauseLimit)
		pauseRow = list.GetItemCount()
		if pet.PausesUsed < pauseLimit {
			label += "   ← →"
			pause = func() { a.toggleExitPause(list) }
		}
		list.AddItem(label, "", 0, pause)
		list.AddItem("", "", 0, nil)
	}
	speed := a.Config.App.SpeedPercent
	hungerTime := a.duration(hungerDuration(speed))
	list.AddItem(fmt.Sprintf(a.tr("Speed: %d%%   ← slower / faster →   (+ / -)"), speed), "", 0, nil)
	list.AddItem(fmt.Sprintf(a.tr("Hunger 0 → 100: %s"), hungerTime), "", 0, nil)
	list.AddItem(fmt.Sprintf(a.tr("One game day: %s"), a.duration(gameDayDuration(speed))), "", 0, nil)
	list.AddItem(a.tr("Changes also affect age, energy, hygiene and neglect damage."), "", 0, nil)
	list.AddItem(a.tr("Animations keep their normal speed."), "", 0, nil)
	list.AddItem("", "", 0, nil)
	list.AddItem(fmt.Sprintf(a.tr("%s from full to starving"), hungerTime), "", 0, nil)
	list.AddItem("", "", 0, nil)
	list.AddItem(a.tr("Left/right or +/-: 1% | Page Up/Down: 10%"), "", 0, nil)
	list.AddItem(a.tr("Settings save immediately; 50% is the default."), "", 0, nil)
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		delta := 0
		switch event.Key() {
		case tcell.KeyLeft, tcell.KeyRight:
			delta = 1
			if event.Key() == tcell.KeyLeft {
				delta = -1
			}
			row := list.GetCurrentItem()
			if row <= len(languageCodes) {
				a.cycleLanguage(delta)
				return nil
			}
			if row == pauseRow {
				a.toggleExitPause(list)
				return nil
			}
		case tcell.KeyPgDn:
			delta = -10
		case tcell.KeyPgUp:
			delta = 10
		}
		switch event.Rune() {
		case '-':
			delta = -1
		case '+', '=':
			delta = 1
		}
		if delta != 0 {
			a.setSpeed(a.Config.App.SpeedPercent + delta)
			a.generateOptionsList(list)
			return nil
		}
		return event
	})
}

func (a *App) optionsPage() (string, tview.Primitive) {
	list := getList()
	a.viewsList["options"] = list
	a.generateOptionsList(list)
	return optionsSection, list
}
