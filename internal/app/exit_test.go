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
			a.currentTamagotchi.PauseOnExit = paused
			if err := a.persistExit(); err != nil {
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

func selectPauseOption(t *testing.T, a *App, armed bool, remaining int) {
	t.Helper()
	setting := a.tr("Off")
	if armed {
		setting = a.tr("On")
	}
	label := fmt.Sprintf(a.tr("Pause on next quit: %s (lives left: %d/%d)"), setting, remaining, pauseLimit)
	list := a.viewsList["options"]
	items := list.FindItems(label, "", false, false)
	if len(items) != 1 {
		t.Fatalf("missing pause setting %q", label)
	}
	list.SetCurrentItem(items[0])
	list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) { a.TApp.SetFocus(p) })
}

func TestPauseArrowsChangeOnlyPause(t *testing.T) {
	a := testApp(t)
	a.setLanguage("nl")
	list := a.viewsList["options"]
	rows := list.FindItems("Pauze bij volgende afsluiting:", "", false, false)
	if len(rows) != 1 {
		t.Fatal("missing pause setting")
	}
	list.SetCurrentItem(rows[0])
	for _, step := range []struct {
		key   tcell.Key
		label string
		armed bool
	}{
		{tcell.KeyLeft, "Aan", true},
		{tcell.KeyLeft, "Uit", false},
		{tcell.KeyRight, "Aan", true},
		{tcell.KeyRight, "Uit", false},
	} {
		list.InputHandler()(tcell.NewEventKey(step.key, 0, tcell.ModNone), nil)
		text, _ := list.GetItemText(list.GetCurrentItem())
		want := fmt.Sprintf("Pauze bij volgende afsluiting: %s (levens over: 3/3)", step.label)
		if !strings.HasPrefix(text, want) {
			t.Fatalf("after %v the selected row reads %q, want %q", step.key, text, want)
		}
		cfg, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Tamagotchi.PauseOnExit != step.armed || cfg.Tamagotchi.PausesUsed != 0 || cfg.App.SpeedPercent != 50 {
			t.Fatal("pause arrow saved an incorrect pause, life count or pace")
		}
	}
	a.currentTamagotchi.PausesUsed = pauseLimit
	a.generateOptionsList(list)
	for _, key := range []tcell.Key{tcell.KeyLeft, tcell.KeyRight} {
		list.InputHandler()(tcell.NewEventKey(key, 0, tcell.ModNone), nil)
		if a.currentTamagotchi.PauseOnExit || a.Config.App.SpeedPercent != 50 {
			t.Fatal("arrow on an exhausted pause setting changed the pause or pace")
		}
	}
}

func TestOneExplicitPausePerExitAndThreePerPet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for i, step := range []struct {
		set, undo, wantPaused bool
		used                  int
	}{
		{false, false, false, 0}, // Plain Ctrl+C.
		{true, true, false, 0},   // Change your mind before quitting.
		{true, false, true, 1},
		{false, false, false, 1}, // Previous choice has expired.
		{true, false, true, 2},
		{true, false, true, 3},
		{true, false, false, 3}, // A fourth attempt is unavailable.
	} {
		cfg, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		a := NewApp(cfg)
		capture := a.TApp.GetInputCapture()
		capture(tcell.NewEventKey(tcell.KeyRune, 'o', tcell.ModNone))
		left := pauseLimit - cfg.Tamagotchi.PausesUsed
		if step.set {
			selectPauseOption(t, a, false, left)
		}
		if step.undo {
			selectPauseOption(t, a, true, left)
		}
		if i%2 == 0 {
			a.startGame(0)
			capture(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone))
		} else {
			capture(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone))
		}
		close(a.done)
		if a.modal != nil || !a.exiting {
			t.Fatalf("step %d: quit did not exit immediately", i)
		}
		// Run also persists after the UI stops. This must not spend a second life.
		if err := a.persistExit(); err != nil {
			t.Fatal(err)
		}
		saved, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if saved.App.Paused != step.wantPaused || saved.Tamagotchi.PausesUsed != step.used || saved.Tamagotchi.PauseOnExit {
			t.Fatalf("step %d: paused=%t used=%d armed=%t", i, saved.App.Paused, saved.Tamagotchi.PausesUsed, saved.Tamagotchi.PauseOnExit)
		}
	}
	a := testApp(t)
	a.initializeStateFromConfig()
	a.restartTamagotchi()
	a.generateOptionsList(a.viewsList["options"])
	selectPauseOption(t, a, false, 3)
	if !a.currentTamagotchi.PauseOnExit || a.currentTamagotchi.PausesUsed != 0 {
		t.Fatal("new egg did not get its own three lives")
	}
	a.restartTamagotchi()
	if a.currentTamagotchi.PauseOnExit {
		t.Fatal("new egg inherited the previous pet's armed pause")
	}
}

func TestInterruptedSessionHonorsArmedPauseOnce(t *testing.T) {
	a := testApp(t)
	selectPauseOption(t, a, false, 3)
	saved, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Tamagotchi.PauseOnExit || saved.Tamagotchi.PausesUsed != 0 {
		t.Fatal("arming should save the choice without spending a life during play")
	}
	saved.App.CurrentLogin = saved.App.LastLogin.Add(2 * a.updateInterval)
	b := testApp(t)
	b.Config = saved
	b.initializeStateFromConfig()
	if b.currentTamagotchi.AgeTicks != a.currentTamagotchi.AgeTicks || b.currentTamagotchi.PausesUsed != 1 || b.currentTamagotchi.PauseOnExit {
		t.Fatal("interrupted session did not honor the one-shot pause")
	}
	if err := b.persistExit(); err != nil || b.Config.App.Paused || b.Config.Tamagotchi.PausesUsed != 1 {
		t.Fatal("next exit reused the pause", err)
	}
}

func TestFailedExitSaveKeepsPauseAvailableForRetry(t *testing.T) {
	a := testApp(t)
	selectPauseOption(t, a, false, 3)
	path := filepath.Join(a.Config.App.SaveDirectory, "config.yml")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := []byte("invalid replacement")
	if err := os.WriteFile(path, changed, 0600); err != nil {
		t.Fatal(err)
	}
	a.quit()
	if a.exiting || a.Config.App.Paused || a.modal == nil || !a.currentTamagotchi.PauseOnExit || a.currentTamagotchi.PausesUsed != 0 {
		t.Fatal("failed save closed the game or consumed the pause")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(changed) {
		t.Fatal("failed save replaced data", err)
	}
	a.dismissSaveError()
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	a.quit()
	if a.modal != nil || !a.exiting || !a.Config.App.Paused || a.Config.Tamagotchi.PausesUsed != 1 {
		t.Fatal("retry failed to consume exactly one pause")
	}
}
