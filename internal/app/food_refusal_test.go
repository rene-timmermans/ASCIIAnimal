package app

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestFullPetCannotBeForceFed(t *testing.T) {
	for _, code := range languageCodes {
		for _, hunger := range []int{0, 1, 9, 10} {
			a := testApp(t)
			a.Config.App.Language = code
			p := a.currentTamagotchi
			p.Hunger = hunger
			before := *p
			a.startFeeding(0)
			if a.activity == nil || a.activity.kind != "refuse_food" {
				t.Fatalf("hunger %d did not refuse", hunger)
			}
			first := a.activity.view.GetText(false)
			a.renderActivity(a.activity.started.Add(250 * time.Millisecond))
			if first == a.activity.view.GetText(false) || !strings.Contains(first, a.tr("No!")) {
				t.Fatal("missing localized animation")
			}
			a.tickActivity(a.activity.started.Add(time.Hour))
			if !strings.Contains(a.activity.view.GetText(false), a.tr("I'm full! Feeding is blocked until Hunger is above 10%.")) {
				t.Fatal("refusal explanation disappeared")
			}
			a.finishFeeding()
			a.feedTamagotchi(0) // Direct action path must enforce the same rule.
			key(a, tcell.KeyRune, '2')
			if *p != before || len(a.gameEvents) != 0 {
				t.Fatal("blocked meal changed stats")
			}
			key(a, tcell.KeyEnter, 0)
			assertStatus(t, a)
		}
	}
}

func TestHungryMealAndOversizedPortion(t *testing.T) {
	for i, food := range availableFoods {
		a := testApp(t)
		p := a.currentTamagotchi
		p.Hunger = 11
		before := *p
		a.startFeeding(i)
		if a.activity == nil || a.activity.kind != "food" {
			t.Fatal("hunger above 10 blocked")
		}
		a.finishFeeding()
		if p.Health != before.Health-overfeedingDamage(food, 11) || p.Weight != before.Weight+food.WeightGain {
			t.Fatal("wrong portion effects")
		}
		after := *p
		a.finishFeeding()
		a.tickActivity(time.Now().Add(time.Hour))
		if *p != after || len(a.gameEvents) != 1 {
			t.Fatal("meal applied twice")
		}
	}
}

func TestMealRechecksFullnessBeforeCommit(t *testing.T) {
	a := testApp(t)
	p := a.currentTamagotchi
	p.Hunger = 20
	a.startFeeding(0)
	p.Hunger = 10
	before := *p
	a.finishFeeding()
	if *p != before || len(a.gameEvents) != 0 {
		t.Fatal("pending meal bypassed fullness")
	}
}

func TestRefusalFitsSmallTerminal(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	for _, code := range languageCodes {
		a := testApp(t)
		a.Config.App.Language = code
		a.currentTamagotchi.Hunger = 0
		a.currentTamagotchi.Stage = "adult"
		a.startFeeding(0)
		a.activity.view.SetRect(0, 0, 80, 24)
		a.renderActivity(time.Now())
		a.activity.view.Draw(screen)
		screen.Show()
		cells, _, _ := screen.GetContents()
		var text strings.Builder
		for _, c := range cells {
			text.WriteString(string(c.Runes))
		}
		for _, msg := range []string{"No!", "I'm full! Feeding is blocked until Hunger is above 10%.", "Enter / Esc: Status • Ctrl+C: quit"} {
			if !strings.Contains(text.String(), a.tr(msg)) {
				t.Fatalf("%s clipped %s", code, msg)
			}
		}
	}
}
