package app

import (
	"fmt"
	"time"

	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

func (a *App) showExitModal() {
	if a.modal != nil {
		return
	}
	var previous tview.Primitive = a.TLayout
	if a.activity != nil {
		previous = a.activity.view
	}
	focus := a.TApp.GetFocus()
	restore := func() {
		a.modal = nil
		a.trackModal(false)
		a.cancelExit = nil
		a.TApp.SetRoot(previous, true)
		if focus != nil {
			a.TApp.SetFocus(focus)
		}
	}
	modal := tview.NewModal().
		SetText(a.tr("When you close the game, should your pet keep living or pause?\n\nKeep living: age and needs continue while the game is closed.\nPause: no time passes until you return.")).
		AddButtons([]string{a.tr("Pause"), a.tr("Keep living"), a.tr("Cancel")})
	modal.SetDoneFunc(func(index int, _ string) {
		if index != 0 && index != 1 {
			restore()
			return
		}
		if err := a.persistExit(index == 0); err != nil {
			modal.SetText(fmt.Sprintf(a.tr("Could not save your pet: %v\n\nThe game is still open. Cancel to continue playing."), err))
			return
		}
		a.exitConfirmed = true
		a.TApp.Stop()
	})
	a.modal = modal
	a.trackModal(true)
	a.cancelExit = restore
	a.TApp.SetRoot(modal, true).SetFocus(modal)
}

func (a *App) persistExit(paused bool) error {
	a.stateMu.Lock()
	a.exiting = true
	a.stateMu.Unlock()
	a.updateConfigFromState()
	now := time.Now()
	a.Config.App.LastLogin, a.Config.App.CurrentLogin = now, now
	a.Config.App.Paused = paused
	if err := config.SaveConfig(a.Config); err != nil {
		a.Config.App.Paused = false
		a.stateMu.Lock()
		a.exiting = false
		a.stateMu.Unlock()
		return err
	}
	return nil
}
