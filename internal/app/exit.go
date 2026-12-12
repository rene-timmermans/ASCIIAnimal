package app

import (
	"fmt"
	"time"

	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

const pauseLimit = 3

// consumeExitPause settles the one-shot choice for this pet.
func (t *Tamagotchi) consumeExitPause() bool {
	armed := t.PauseOnExit
	t.PauseOnExit = false
	if !armed || !t.IsAlive || t.PausesUsed >= pauseLimit {
		return false
	}
	t.PausesUsed++
	return true
}

func (a *App) quit() {
	if err := a.persistExit(); err != nil {
		a.showSaveError(err)
		return
	}
	a.TApp.Stop()
}

func (a *App) showSaveError(err error) {
	message := fmt.Sprintf(a.tr("Could not save your pet: %v\n\nThe game is still open. Cancel to continue playing."), err)
	if a.dismissSaveError != nil {
		a.modal.SetText(message)
		return
	}
	var previous tview.Primitive = a.TLayout
	previousModal := a.modal
	if previousModal != nil {
		previous = previousModal
	} else if a.activity != nil {
		previous = a.activity.view
	}
	focus := a.TApp.GetFocus()
	restore := func() {
		a.modal = previousModal
		a.trackModal(previousModal != nil)
		a.dismissSaveError = nil
		a.TApp.SetRoot(previous, true)
		if focus != nil {
			a.TApp.SetFocus(focus)
		}
	}
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{a.tr("Cancel")}).
		SetDoneFunc(func(_ int, _ string) { restore() })
	a.modal = modal
	a.trackModal(true)
	a.dismissSaveError = restore
	a.TApp.SetRoot(modal, true).SetFocus(modal)
}

func (a *App) persistExit() error {
	a.stateMu.Lock()
	if a.exiting {
		a.stateMu.Unlock()
		return nil
	}
	a.exiting = true
	pet := a.currentTamagotchi
	armed, used := pet.PauseOnExit, pet.PausesUsed
	paused := pet.consumeExitPause()
	a.stateMu.Unlock()

	a.updateConfigFromState()
	previous := a.Config.App
	now := time.Now()
	a.Config.App.LastLogin, a.Config.App.CurrentLogin = now, now
	a.Config.App.Paused = paused
	if err := config.SaveConfig(a.Config); err != nil {
		a.Config.App = previous
		a.stateMu.Lock()
		pet.PauseOnExit, pet.PausesUsed = armed, used
		a.exiting = false
		a.stateMu.Unlock()
		a.updateConfigFromState()
		return err
	}
	return nil
}
