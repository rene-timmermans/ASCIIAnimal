package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/asciianimal/internal/config"
)

func TestHungerSpeedAnchorsAndProgress(t *testing.T) {
	for speed, want := range map[int]time.Duration{0: 7 * 24 * time.Hour, 50: 8 * time.Hour, 100: 5 * time.Minute} {
		if got := hungerDuration(speed); got != want {
			t.Fatalf("speed %d: %v != %v", speed, got, want)
		}
		a := testApp(t)
		a.updateInterval = hungerDuration(speed) / 100
		a.currentTamagotchi.Hunger = 0
		a.advanceTime(want / 2)
		if a.currentTamagotchi.Hunger != 50 {
			t.Fatalf("speed %d half elapsed hunger: %d", speed, a.currentTamagotchi.Hunger)
		}
		a.advanceTime(want / 2)
		if a.currentTamagotchi.Hunger != 100 {
			t.Fatalf("speed %d full elapsed hunger: %d", speed, a.currentTamagotchi.Hunger)
		}
	}
	for speed := 1; speed <= 100; speed++ {
		if hungerDuration(speed) >= hungerDuration(speed-1) {
			t.Fatalf("nonmonotonic at %d", speed)
		}
	}
}

func TestOverfeedingStarvationAndDeath(t *testing.T) {
	a := testApp(t)
	pet := a.currentTamagotchi
	pet.Hunger = 20
	a.startFeeding(1) // Pizza is too large but the pet is hungry enough to eat.
	a.finishFeeding()
	if pet.Health != 90 || !strings.Contains(a.activity.message, "harmed") {
		t.Fatal("overfeeding did not hurt")
	}
	a.closeActivity()
	pet.Hunger = 20
	pet.Health = 100
	a.feedTamagotchi(0)
	if pet.Health != 100 || pet.Hunger != 0 {
		t.Fatal("exact meal caused damage")
	}
	pet.Hunger = 11
	a.feedTamagotchi(0)
	if pet.Health != 95 {
		t.Fatal("excess nutrition did not cause damage")
	}
	pet.Hunger = 89
	pet.SatedTicks = 0 // the meal above left it full
	pet.Health = 4
	a.advanceTime(a.updateInterval)
	if pet.Health != 4-starvationDamage(90) || !pet.IsAlive {
		t.Fatal("starvation did not damage health")
	}
	a.advanceTime(a.updateInterval)
	if pet.Health != 0 || pet.IsAlive || pet.DeathCause != "starvation" {
		t.Fatalf("zero health is not death by starvation: health %d, cause %q", pet.Health, pet.DeathCause)
	}
	before := *pet
	a.feedTamagotchi(0)
	a.putTamagotchiToSleep(0)
	a.startCare("wash", 0)
	a.playWithTamagotchi(0)
	if *pet != before || a.activity != nil {
		t.Fatal("dead pet revived")
	}
	deaths := 0
	for _, e := range a.gameEvents {
		if e.Type == "DEATH" {
			deaths++
		}
	}
	if deaths != 1 {
		t.Fatalf("death events: %d", deaths)
	}
	// Feeding can also kill, immediately, before the next time tick.
	b := testApp(t)
	b.currentTamagotchi.Hunger = 11
	b.currentTamagotchi.Health = 1
	b.startFeeding(0)
	b.finishFeeding()
	if b.currentTamagotchi.IsAlive || !strings.Contains(b.activity.message, "passed away") {
		t.Fatal("lethal overfeed did not kill")
	}
}

func TestHygieneDamageGradient(t *testing.T) {
	// Neglected hygiene is punished lightly: from 39% down to 21% a point
	// every third tick only.
	for _, tc := range []struct{ value, tick, want int }{{40, 0, 0}, {39, 0, 1}, {39, 1, 0}, {39, 2, 0}, {21, 3, 1}, {21, 4, 0}} {
		if got := hygieneDamage(tc.value, tc.tick); got != tc.want {
			t.Fatalf("hygiene %d at tick %d: damage=%d want=%d", tc.value, tc.tick, got, tc.want)
		}
	}
	for value, want := range map[int]int{100: 0, 40: 0, 20: 1, 10: 1, 1: 1, 0: 2} {
		if got := hygieneDamage(value, 1); got != want {
			t.Fatalf("hygiene %d damage=%d want=%d", value, got, want)
		}
		a := testApp(t)
		pet := a.currentTamagotchi
		pet.Hunger = 0
		pet.Cleanliness = value
		pet.Grooming = 100
		a.advanceTime(a.updateInterval)
		if pet.Health != 100-want {
			t.Fatalf("hygiene %d health=%d", value, pet.Health)
		}
	}
	a := testApp(t)
	pet := a.currentTamagotchi
	pet.Cleanliness = 0
	pet.Grooming = 0
	pet.Diaper = 0
	pet.Hunger = 0
	pet.Health = 4
	a.advanceTime(a.updateInterval)
	if pet.Health != 0 || pet.IsAlive || pet.DeathCause == "" {
		t.Fatal("combined neglect did not kill with a named cause")
	}
}

func TestCareAnimationAndSingleCommit(t *testing.T) {
	cases := []struct {
		kind    string
		index   int
		visible string
	}{{"wash", 0, "Washing"}, {"brush", 0, "Brushing"}, {"diaper", 0, "diaper"}, {"sleep", 0, "Sleeping"}, {"sleep", 1, "Sleeping"}, {"sleep", 2, "Sleeping"}, {"sleep", 3, "Sleeping"}}
	for _, tc := range cases {
		for _, skip := range []bool{false, true} {
			a := testApp(t)
			pet := a.currentTamagotchi
			pet.Cleanliness = 0
			pet.Grooming = 0
			pet.Diaper = 0
			pet.Energy = 0
			pet.Health = 50
			if tc.kind == "brush" {
				pet.Stage = "adult"
				pet.Created = time.Now().Add(-14 * 24 * time.Hour)
				pet.AgeTicks = 14 * ageTicksPerDay
			}
			before := *pet
			a.startCare(tc.kind, tc.index)
			g := a.activity
			a.tickActivity(a.activity.started.Add(time.Second))
			if *pet != before {
				t.Fatal("care applied before animation")
			}
			if !strings.Contains(a.activity.view.GetText(true), tc.visible) {
				t.Fatal("missing animation")
			}
			if skip {
				key(a, tcell.KeyEscape, 0)
			} else {
				a.tickActivity(a.activity.started.Add(5 * time.Second))
			}
			after := *pet
			a.tickActivity(time.Now().Add(time.Hour))
			if *pet != after || g.phase != "result" || len(a.gameEvents) != 1 {
				t.Fatal("duplicate care")
			}
			switch tc.kind {
			case "wash":
				if pet.Cleanliness != 100 || pet.Grooming != 0 || pet.Health != 50 || pet.LastWash.IsZero() {
					t.Fatal("wrong bath effect")
				}
			case "diaper":
				if pet.Diaper != 100 || pet.LastChange.IsZero() || pet.Grooming != 0 {
					t.Fatal("wrong diaper effect")
				}
			case "brush":
				if pet.Cleanliness != 0 || pet.Grooming != 100 || pet.LastBrush.IsZero() {
					t.Fatal("wrong change effect")
				}
			case "sleep":
				if !pet.Sleeping || pet.Energy != 0 || pet.Health != 50 {
					t.Fatal("wrong sleep effect")
				}
			}
			if a.activity != nil {
				key(a, tcell.KeyEnter, 0)
			}
			if a.activity != nil {
				t.Fatal("did not return")
			}
		}
	}
}

func TestSleepEyesClosedForAllStages(t *testing.T) {
	for _, stage := range []string{"egg", "baby", "child", "teen", "adult"} {
		pet := *newDefaultTamagotchi("Test")
		pet.Stage = stage
		pet.Happiness = 100
		pose := actionPose(pet, "sleep", 0)
		faceRow := 5
		if stage != "egg" {
			faceRow = poseModel(pet, "sleep", 0).faceRow
		}
		if strings.ContainsAny(pose[faceRow], "^⋂o") {
			t.Fatalf("eyes open for %s", stage)
		}
	}
}

func TestCareStopsDamageAndOfflineUsesSpeed(t *testing.T) {
	a := testApp(t)
	pet := a.currentTamagotchi
	pet.Hunger = 0
	pet.Cleanliness = 0
	pet.Grooming = 0
	pet.Diaper = 0
	a.startCare("wash", 0)
	a.finishCare()
	a.closeActivity()
	a.startCare("diaper", 0)
	a.finishCare()
	a.closeActivity()
	health := pet.Health
	a.advanceTime(a.updateInterval)
	if pet.Health != health {
		t.Fatal("healthy hygiene still caused damage")
	}
	a.Config.App.LastLogin = time.Now().Add(-100 * a.updateInterval)
	a.Config.App.CurrentLogin = a.Config.App.LastLogin.Add(100 * a.updateInterval)
	a.applyOfflineProgress()
	if pet.Hunger != 100 || pet.Health >= health {
		t.Fatal("offline starvation did not apply")
	}
}

func TestSpeedPersistenceAndFraction(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := config.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.timeAccumulator = a.updateInterval / 2
	a.applySpeed(100)
	if a.updateInterval != 3*time.Second || a.timeAccumulator != 1500*time.Millisecond {
		t.Fatal("lost fractional progress")
	}
	a.applySpeed(0)
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.SpeedPercent != 0 || cfg.Tamagotchi.Cleanliness != 100 {
		t.Fatal("not persisted")
	}
	b := &App{Config: cfg, updateInterval: hungerDuration(cfg.App.SpeedPercent) / 100}
	cfg.App.CurrentLogin = cfg.App.LastLogin // Round trip without elapsed time.
	b.initializeStateFromConfig()
	if b.timeAccumulator != b.updateInterval/2 || b.currentTamagotchi.Cleanliness != 100 {
		t.Fatal("roundtrip lost care or fractional state")
	}
}

// Players choose the pace between 40% and 60%: the Options keys, presets and
// a saved pace from an older version all stay within that range.
func TestPlayerSpeedStaysWithinRange(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := testApp(t)
	for _, tc := range []struct{ set, want int }{{0, 40}, {39, 40}, {40, 40}, {50, 50}, {60, 60}, {61, 60}, {100, 60}} {
		a.setSpeed(tc.set)
		if a.Config.App.SpeedPercent != tc.want || a.updateInterval != hungerDuration(tc.want)/100 {
			t.Fatalf("setSpeed(%d) gave %d%%, want %d%%", tc.set, a.Config.App.SpeedPercent, tc.want)
		}
	}
	for _, saved := range []int{0, 100} {
		cfg, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		cfg.App.SpeedPercent = saved
		b := NewApp(cfg)
		if got := b.Config.App.SpeedPercent; got < playerSpeedMin || got > playerSpeedMax {
			t.Fatalf("saved %d%% loads as %d%%", saved, got)
		}
	}
	list := getList()
	a.generateOptionsList(list)
	for i := 0; i < list.GetItemCount(); i++ {
		main, _ := list.GetItemText(i)
		for _, outside := range []string{"0% —", "25% —", "75% —", "100% —"} {
			if strings.HasPrefix(main, outside) {
				t.Fatalf("Options offers a pace outside the player range: %q", main)
			}
		}
	}
}

func TestFullSpeedRangeKeyIsSessionOnlyAndUndocumented(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModCtrl|tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModCtrl|tcell.ModAlt),
	} {
		start, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		a := NewApp(start)
		capture := a.TApp.GetInputCapture()
		capture(tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModCtrl))
		a.setSpeed(100)
		if a.Config.App.SpeedPercent != playerSpeedMax {
			t.Fatal("Ctrl+Q without Alt unlocked the full range")
		}
		capture(ev)
		shown := false
		list := a.viewsList["options"]
		for i := 0; i < list.GetItemCount(); i++ {
			if main, _ := list.GetItemText(i); strings.HasPrefix(main, "100% —") {
				shown = true
			}
		}
		if !shown {
			t.Fatalf("%v unlocked the full range but Options does not show it", ev.Name())
		}
		a.setSpeed(100)
		if a.Config.App.SpeedPercent != 100 {
			t.Fatalf("%v did not unlock the full range", ev.Name())
		}
		a.setSpeed(0)
		cfg, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if b := NewApp(cfg); b.fullSpeedRange || b.Config.App.SpeedPercent != playerSpeedMin {
			t.Fatal("the full range or its pace survived a restart")
		}
	}
	// Nothing players read mentions it.
	texts := strings.Join(helpText, "\n")
	for _, code := range languageCodes {
		data, err := localeFiles.ReadFile("locales/" + code + ".json")
		if err != nil {
			t.Fatal(err)
		}
		texts += string(data)
	}
	for _, hint := range []string{"Ctrl+Alt", "Alt+Q", "Ctrl+Q"} {
		if strings.Contains(texts, hint) {
			t.Fatalf("player-facing text mentions %q", hint)
		}
	}
}

// Neglected hygiene caps how happy a pet can be: at 12% cleanliness it is at
// most sad, whatever treats it gets; washing lifts the cap but the lost
// happiness has to be earned back.
func TestNeglectedHygieneCapsHappiness(t *testing.T) {
	for _, tc := range []struct{ clean, cap int }{{100, 100}, {40, 100}, {39, 59}, {30, 59}, {29, 39}, {21, 39}, {20, 19}, {12, 19}, {0, 19}} {
		p := Tamagotchi{Stage: "adult", Cleanliness: tc.clean, Grooming: 100}
		if got := hygieneMoodCap(p); got != tc.cap {
			t.Fatalf("cleanliness %d: cap %d, want %d", tc.clean, got, tc.cap)
		}
	}
	if cap := hygieneMoodCap(Tamagotchi{Stage: "baby", Cleanliness: 100, Diaper: 30}); cap != 59 {
		t.Fatalf("a diaper at 30%% should cap happiness at 59, got %d", cap)
	}
	if cap := hygieneMoodCap(Tamagotchi{Stage: "baby", Cleanliness: 100, Diaper: 0}); cap != 19 {
		t.Fatalf("a full diaper should cap happiness at 19, got %d", cap)
	}
	a := testApp(t)
	pet := a.currentTamagotchi
	pet.Stage, pet.Hunger, pet.Energy, pet.Grooming = "adult", 0, 100, 100
	pet.Cleanliness, pet.Happiness = 12, 88
	a.advanceTime(a.updateInterval)
	if pet.Happiness > 19 || expressionFor(pet.Happiness, true).eyes != expressionFor(10, true).eyes {
		t.Fatalf("at 12%% cleanliness the pet is not sad: happiness %d", pet.Happiness)
	}
	a.feedTamagotchi(4) // ice cream, the happiest treat
	if pet.Happiness > 19 {
		t.Fatalf("a treat lifted happiness above the cap: %d", pet.Happiness)
	}
	pet.Cleanliness = 100
	before := pet.Happiness
	a.advanceTime(a.updateInterval)
	if pet.Happiness > before {
		t.Fatal("washing gave happiness back for free")
	}
}

// Fed to Hunger 0, a pet stays full for at least ten minutes at normal speed,
// wherever in the current tick the meal happens, and starts getting hungry
// again soon after.
func TestFullForTenMinutesAfterMeal(t *testing.T) {
	for _, into := range []float64{0, 0.5, 0.95} {
		a := testApp(t)
		a.applySpeed(50)
		p := a.currentTamagotchi
		p.Stage, p.Hunger = "adult", 20
		a.timeAccumulator = time.Duration(into * float64(a.updateInterval))
		a.feedTamagotchi(0) // an apple: exactly enough
		if p.Hunger != 0 {
			t.Fatalf("meal left hunger at %d", p.Hunger)
		}
		a.advanceTime(fullAfterMeal - time.Second)
		if p.Hunger != 0 {
			t.Fatalf("fed %.0f%% into a tick: hungry again before ten minutes", into*100)
		}
		a.advanceTime(a.updateInterval + time.Second)
		if p.Hunger != 1 {
			t.Fatalf("fed %.0f%% into a tick: still full a tick after ten minutes (hunger %d)", into*100, p.Hunger)
		}
	}
}

// Without games a content pet slowly gets bored: one point of Happiness every
// boredomTicks ticks, and no faster.
func TestBoredomSlowlyLowersHappiness(t *testing.T) {
	a := testApp(t)
	p := a.currentTamagotchi
	p.Stage, p.Hunger, p.Energy, p.Cleanliness, p.Grooming, p.Health, p.Happiness = "adult", 0, 100, 100, 100, 100, 90
	p.SatedTicks, p.BoredTicks = 0, 0
	// An adult by age too: a pet of age 0 is set back to the diaper stages
	// on the first tick, where a random accident costs happiness.
	p.AgeTicks = 14 * ageTicksPerDay
	a.advanceTime(time.Duration(boredomTicks*4) * a.updateInterval)
	if p.Happiness != 90-4 {
		t.Fatalf("boredom over %d ticks: happiness %d, want %d", boredomTicks*4, p.Happiness, 86)
	}
}

func TestDutchSpeedKeysHighlightActualHungerTime(t *testing.T) {
	a := testApp(t)
	a.setLanguage("nl")
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	list := a.viewsList["options"]
	list.SetRect(0, 0, 80, 22)
	list.SetCurrentItem(list.FindItems("✓ 50%", "", false, false)[0])
	for _, step := range []struct {
		key        tcell.Key
		r          rune
		speed      int
		wantHunger string
	}{
		{tcell.KeyPgUp, 0, 60, "3u 12m"},
		{tcell.KeyPgDn, 0, 50, "8u 0m"},
		{tcell.KeyPgDn, 0, 40, "14u 42m"},
		{tcell.KeyRight, 0, 41, a.duration(hungerDuration(41))},
		{tcell.KeyRune, '+', 42, a.duration(hungerDuration(42))},
		{tcell.KeyRune, '-', 41, a.duration(hungerDuration(41))},
		{tcell.KeyEnter, 0, 55, "5u 4m"},
	} {
		if step.key == tcell.KeyEnter {
			list.SetCurrentItem(list.FindItems("55% —", "", false, false)[0])
		}
		list.InputHandler()(tcell.NewEventKey(step.key, step.r, tcell.ModNone), nil)
		a.generateOptionsList(list) // A subsequent UI refresh must preserve the selection.
		current, _ := list.GetItemText(list.GetCurrentItem())
		want := fmt.Sprintf("✓ %d%% — %s van verzadigd tot uitgehongerd", step.speed, step.wantHunger)
		if !strings.HasPrefix(current, want) || a.Config.App.SpeedPercent != step.speed {
			t.Fatalf("at %d%% highlighted %q, want %q", step.speed, current, want)
		}
		list.Draw(screen)
		var highlighted strings.Builder
		for y := 0; y < 22; y++ {
			for x := 0; x < 80; x++ {
				r, _, style, _ := screen.GetContent(x, y)
				if _, bg, _ := style.Decompose(); bg == tcell.ColorYellow {
					highlighted.WriteRune(r)
				}
			}
		}
		if !strings.Contains(highlighted.String(), want) {
			t.Fatalf("at %d%% the visible yellow row reads %q", step.speed, highlighted.String())
		}
		for _, label := range []string{"Honger 0 → 100: " + step.wantHunger, "Eén speldag: " + a.duration(gameDayDuration(step.speed))} {
			if len(list.FindItems(label, "", false, false)) != 1 {
				t.Fatalf("at %d%% missing %q", step.speed, label)
			}
		}
	}
}
