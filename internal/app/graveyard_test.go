package app

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

func TestMemorialSurvivesEncryptedSaveReloadAndRestart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := testApp(t)
	p := a.currentTamagotchi
	p.Hunger = 100
	p.Health = 1
	a.advanceTime(a.updateInterval)
	if len(a.memorials) != 1 || a.memorials[0].Name != p.Name || a.memorials[0].Cause != "starvation" || a.memorials[0].Died.IsZero() {
		t.Fatal("missing memorial")
	}
	a.advanceTime(time.Hour)
	a.checkDeathLocked("dirt")
	if len(a.memorials) != 1 {
		t.Fatal("duplicate memorial")
	}
	if err := a.persistExit(true); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	b := testApp(t)
	b.Config = loaded
	b.initializeStateFromConfig()
	if len(b.memorials) != 1 {
		t.Fatal("reload lost or duplicated memorial")
	}
	b.restartTamagotchi()
	if len(b.memorials) != 1 || len(b.Config.Memorials) != 1 || !b.currentTamagotchi.IsAlive {
		t.Fatal("restart discarded cemetery")
	}
	b.currentTamagotchi.Health = 0
	b.checkDeathLocked("dirt")
	if len(b.memorials) != 2 {
		t.Fatal("second life not remembered")
	}
	for _, code := range languageCodes {
		b.Config.App.Language = code
		b.generateGraveyardList(b.viewsList["graveyard"])
		list := b.viewsList["graveyard"]
		var text strings.Builder
		for i := 0; i < list.GetItemCount(); i++ {
			s, _ := list.GetItemText(i)
			text.WriteString(s)
		}
		if !strings.Contains(text.String(), p.Name) || !strings.Contains(text.String(), b.tr("starvation")) {
			t.Fatal("memorial not rendered")
		}
	}
}

func TestLetterNavigationAndLegacyShortcuts(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(cfg)
	defer close(a.done)
	capture := a.TApp.GetInputCapture()
	for letter, section := range map[rune]string{'s': statusSection, 'f': feedSection, 'p': playSection, 'z': sleepSection, 'y': hygieneSection, 'o': optionsSection, 'e': eventsSection, 'g': graveyardSection, 'h': helpSection} {
		if capture(tcell.NewEventKey(tcell.KeyRune, letter, tcell.ModNone)) != nil {
			t.Fatal("letter not consumed")
		}
		front, _ := a.TLayout.GetItem(0).(*tview.Pages).GetFrontPage()
		if front != section {
			t.Fatalf("%c opened %s", letter, front)
		}
	}
	capture(tcell.NewEventKey(tcell.KeyCtrlF, 0, tcell.ModNone))
	front, _ := a.TLayout.GetItem(0).(*tview.Pages).GetFrontPage()
	if front != feedSection {
		t.Fatal("old shortcut broke")
	}
	capture(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone))
	if a.modal == nil || a.exitConfirmed {
		t.Fatal("q bypassed exit choice")
	}
	capture(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	a.playWithTamagotchi(0)
	capture(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if a.activity == nil || a.activity.kind != "timing" {
		t.Fatal("menu letters hijacked game")
	}
}
