package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

func TestExitChoicePersistsAndControlsOfflineAgeAndNeeds(t *testing.T) {
	for _, paused := range []bool{false, true} {
		t.Run(fmt.Sprint(paused), func(t *testing.T) {
			a := testApp(t)
			a.currentTamagotchi.Hunger = 0
			a.currentTamagotchi.AgeTicks = 30
			a.timeAccumulator = a.updateInterval / 2
			before := *a.currentTamagotchi
			if err := a.persistExit(paused); err != nil {
				t.Fatal(err)
			}
			loaded, err := config.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			if loaded.App.Paused != paused {
				t.Fatal("exit choice not saved")
			}
			loaded.App.CurrentLogin = loaded.App.LastLogin.Add(2 * a.updateInterval)
			b := testApp(t)
			b.Config = loaded
			b.initializeStateFromConfig()
			after := *b.currentTamagotchi
			ticks := int64(2)
			if paused {
				ticks = 0
			}
			if after.AgeTicks != before.AgeTicks+ticks || after.Hunger != before.Hunger+int(ticks) || after.Energy != before.Energy-int(ticks) {
				t.Fatalf("pause=%v: age %d hunger %d energy %d", paused, after.AgeTicks, after.Hunger, after.Energy)
			}
			if b.timeAccumulator != a.updateInterval/2 {
				t.Fatal("partial tick lost")
			}
			if b.Config.App.Paused {
				t.Fatal("did not resume current session")
			}
			b.applyOfflineProgress()
			if b.currentTamagotchi.AgeTicks != after.AgeTicks {
				t.Fatal("offline time applied twice")
			}
		})
	}
}
func TestExitCancelAndDialogInEveryLanguage(t *testing.T) {
	for _, code := range languageCodes {
		a := testApp(t)
		a.Config.App.Language = code
		a.startGame(0)
		before := *a.currentTamagotchi
		a.showExitModal()
		if a.modal == nil {
			t.Fatal("activity has no exit choice")
		}
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		screen.SetSize(80, 24)
		a.modal.SetRect(0, 0, 80, 24)
		a.modal.Draw(screen)
		screen.Show()
		cells, _, _ := screen.GetContents()
		var text strings.Builder
		for _, c := range cells {
			if len(c.Runes) > 0 {
				text.WriteRune(c.Runes[0])
			}
		}
		for _, label := range []string{a.tr("Pause"), a.tr("Keep living"), a.tr("Cancel")} {
			if !strings.Contains(text.String(), label) {
				t.Fatalf("%s missing visible exit choice %q", code, label)
			}
		}
		a.modal.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(_ tview.Primitive) {})
		screen.Fini()
		if a.modal != nil || a.activity == nil || *a.currentTamagotchi != before || a.exiting {
			t.Fatal("cancel changed pet or interrupted activity")
		}
	}
}
func TestFailedExitSaveKeepsGameOpenAndDoesNotOverwrite(t *testing.T) {
	a := testApp(t)
	if err := a.persistExit(true); err != nil {
		t.Fatal(err)
	}
	a.exiting = false
	path := filepath.Join(a.Config.App.SaveDirectory, "config.yml")
	changed := []byte("invalid replacement")
	if err := os.WriteFile(path, changed, 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.persistExit(true); err == nil {
		t.Fatal("exit ignored failed save")
	}
	if a.exiting || a.Config.App.Paused {
		t.Fatal("failed save froze the game")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(changed) {
		t.Fatal("failed save replaced data")
	}
}

func TestExitButtonsAndCtrlCCapture(t *testing.T) {
	for _, paused := range []bool{true, false} {
		t.Run(fmt.Sprint(paused), func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			cfg, err := config.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			a := NewApp(cfg)
			defer close(a.done)
			captured := a.TApp.GetInputCapture()(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone))
			if captured != nil || a.modal == nil {
				t.Fatal("Ctrl+C bypassed exit question")
			}
			handler := a.modal.InputHandler()
			focus := func(p tview.Primitive) { a.TApp.SetFocus(p) }
			if !paused {
				handler(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), focus)
			}
			handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), focus)
			saved, err := config.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			if !a.exitConfirmed || saved.App.Paused != paused {
				t.Fatalf("button did not persist pause=%v", paused)
			}
		})
	}
}
