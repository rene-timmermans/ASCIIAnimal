package app

import (
	"fmt"
	"golang.org/x/text/width"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/ttymagotchi/internal/config"
	"github.com/rivo/uniseg"
)

func TestFiveSpeciesTenDistinctFormsAndHiddenEgg(t *testing.T) {
	eggs := map[string]bool{}
	for _, species := range petSpecies {
		forms := map[string]bool{}
		p := *newDefaultTamagotchi("Test")
		p.Species = species
		for _, stage := range growthStages {
			p.Stage = stage
			sprite := renderTamagotchiSprite(p)
			if forms[sprite] {
				t.Fatalf("duplicate %s form at %s", species, stage)
			}
			forms[sprite] = true
			if stage == "egg" {
				eggs[sprite] = true
				if speciesLabel(p) != "Mystery egg" {
					t.Fatal("species leaked")
				}
			}
			for _, line := range strings.Split(sprite, "\n") {
				if uniseg.StringWidth(line) != petArtSize(p).width {
					t.Fatalf("%s %s too wide for status panel", species, stage)
				}
			}
			for _, kind := range []string{"food", "sleep", "wash", "brush"} {

				first := strings.Join(actionPose(p, kind, 0), "\n")
				next := strings.Join(actionPose(p, kind, 1), "\n")
				if first == next {
					t.Fatalf("%s %s %s body does not animate", species, stage, kind)
				}
				for frame := 0; frame < 16; frame++ {
					scene := renderActionSprite(p, kind, 0, time.Duration(frame)*250*time.Millisecond)
					if len(strings.Split(scene, "\n")) != actionSceneSize(p).height {
						t.Fatal("unstable height")
					}
					for _, row := range strings.Split(scene, "\n") {
						if uniseg.StringWidth(row) != actionSceneSize(p).width {
							t.Fatalf("%s %s %s frame %d width", species, stage, kind, frame)
						}
					}
				}
			}
		}
		if len(forms) != 10 {
			t.Fatal("not ten growth forms")
		}
	}
	if len(eggs) != 1 {
		t.Fatal("eggs reveal the species")
	}
}

func TestSpeciesPersistAndRandomNewPets(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		p := newDefaultTamagotchi("Test")
		if !knownSpecies(p.Species) || p.Stage != "egg" {
			t.Fatal("invalid new pet")
		}
		seen[p.Species] = true
	}
	if len(seen) != 5 {
		t.Fatal("random selection did not include all species")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.Config = cfg
	a.currentTamagotchi.Species = "penguin"
	a.updateConfigFromState()
	cfg.App.LastLogin = time.Now()
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	saved, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	saved.App.CurrentLogin = saved.App.LastLogin
	b := testApp(t)
	b.Config = saved
	b.initializeStateFromConfig()
	if b.currentTamagotchi.Species != "penguin" {
		t.Fatal("species rerolled on reload")
	}
	b.Config.Tamagotchi.Species = ""
	b.initializeStateFromConfig()
	if !knownSpecies(b.currentTamagotchi.Species) {
		t.Fatal("legacy pet not migrated")
	}
}

func TestAgeAppropriateCareAtEveryStage(t *testing.T) {
	for i, stage := range growthStages {
		a := testApp(t)
		p := a.currentTamagotchi
		p.Age = growthDays[i]
		a.updateStageLocked(p.Stage)
		if p.Stage != stage || needsDiaper(*p) != (i < 3) {
			t.Fatalf("wrong care/stage on day %d", p.Age)
		}
		p.Grooming = 0
		p.Diaper = 0
		if needsMet(*p) || hygieneLevel(*p) != 0 {
			t.Fatal("active neglected care ignored")
		}
		a.generateStatusList(a.viewsList["status"])
		a.generateHygieneList(a.viewsList["hygiene"])
		expected, absent, kind, invalid := "Brushing", "Diaper", "brush", "diaper"
		if i < 3 {
			expected, absent, kind, invalid = "Diaper", "Brushing", "diaper", "brush"
		}
		for _, list := range []string{"status", "hygiene"} {
			text := ""
			for row := 0; row < a.viewsList[list].GetItemCount(); row++ {
				main, _ := a.viewsList[list].GetItemText(row)
				text += main + "\n"
			}
			if !strings.Contains(text, expected+": ") || strings.Contains(text, absent+": ") {
				t.Fatalf("%s wrong bars at %s", list, stage)
			}
		}
		a.startCare(invalid, 0)
		if a.activity != nil {
			t.Fatal("wrong age action allowed")
		}
		a.startCare(kind, 0)
		if a.activity == nil {
			t.Fatalf("active care missing at %s", stage)
		}
		a.finishCare()
		if ageCareLevel(*p) != 100 || !needsMet(*p) || hygieneLevel(*p) != 100 {
			t.Fatal("active care not restored, or inactive care still counts")
		}
	}
}

func TestDiaperToBrushingTransition(t *testing.T) {
	a := testApp(t)
	p := a.currentTamagotchi
	p.Stage = "baby"
	p.Created = time.Now().Add(-3 * 24 * time.Hour)
	p.AgeTicks = 3 * ageTicksPerDay
	p.Diaper = 0
	p.Grooming = 0
	p.GroomTicks = 20
	p.Hunger = 0
	a.startCare("diaper", 0)
	a.advanceTime(a.updateInterval)
	if p.Stage != "toddler" || p.Health != 100 || p.Grooming != 100 || p.GroomTicks != 1 {
		t.Fatal("transition retained obsolete care debt")
	}
	a.finishCare()
	if p.Diaper != 0 || p.LastChange.IsZero() == false {
		t.Fatal("stale diaper action committed after growth")
	}
	a.closeActivity()
	a.advanceTime(19 * a.updateInterval)
	if p.Grooming != 100 || p.GroomTicks != 20 {
		t.Fatal("brushing decreased too soon")
	}
	a.advanceTime(a.updateInterval)
	if p.Grooming != 99 {
		t.Fatal("brushing did not use slow decay")
	}
}

func TestBrushingDecaysSlowlyAndPersists(t *testing.T) {
	a := testApp(t)
	a.currentTamagotchi.Stage = "adult"
	a.currentTamagotchi.Created = time.Now().Add(-14 * 24 * time.Hour)
	a.currentTamagotchi.AgeTicks = 14 * ageTicksPerDay
	p := a.currentTamagotchi
	p.Hunger = 0
	a.advanceTime(20 * a.updateInterval)
	if p.Grooming != 100 || p.GroomTicks != 20 {
		t.Fatal("brushing declined too early")
	}
	a.advanceTime(a.updateInterval)
	if p.Grooming != 99 || p.GroomTicks != 0 {
		t.Fatal("brushing did not decline after 21 periods")
	}
	if 21*100*defaultUpdateInterval != 7*24*time.Hour {
		t.Fatal("brushing duration is not one normal week")
	}
	a.updateConfigFromState()
	if a.Config.Tamagotchi.Grooming != 99 || a.Config.Tamagotchi.GroomTicks != 0 {
		t.Fatal("brushing not saved")
	}
}

func TestLargePetsAndControlsFitStandardTerminal(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	screenText := func() string {
		screen.Show()
		cells, _, _ := screen.GetContents()
		var b strings.Builder
		for _, c := range cells {
			b.WriteString(string(c.Runes))
		}
		return b.String()
	}
	for _, species := range petSpecies {
		a := testApp(t)
		a.currentTamagotchi.Species = species
		a.currentTamagotchi.Stage = "adult"
		for _, kind := range []string{"food", "sleep", "wash", "brush"} {
			if kind == "food" {
				a.startFeeding(0)
			} else {
				a.startCare(kind, 0)
			}
			a.activity.view.SetRect(0, 0, 80, 24)
			a.activity.view.Draw(screen)
			if text := screenText(); !strings.Contains(text, "Esc: Status") {
				t.Fatalf("%s %s controls clipped", species, kind)
			}
			a.closeActivity()
		}
		for _, game := range []int{0, 4, 5} {
			a.playWithTamagotchi(game)
			a.activity.view.SetRect(0, 0, 80, 24)
			a.activity.view.Draw(screen)
			if text := screenText(); !strings.Contains(text, "Press Enter to start") {
				t.Fatalf("%s game %d start hint clipped", species, game)
			}
			a.closeActivity()
		}
	}
}

func TestAgeSpecificCarePersistsWithoutResettingPet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.Config = cfg
	p := a.currentTamagotchi
	p.Name = "Saved name"
	p.Stage = "baby"
	p.Created = time.Now().Add(-2 * 24 * time.Hour)
	p.AgeTicks = 2 * ageTicksPerDay
	p.Species = "rabbit"
	p.Diaper = 37
	p.Grooming = 0
	p.Health = 70
	a.updateConfigFromState()
	cfg.App.LastLogin = time.Now()
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	loaded.App.CurrentLogin = loaded.App.LastLogin
	b := testApp(t)
	b.Config = loaded
	b.initializeStateFromConfig()
	pet := b.currentTamagotchi
	if pet.Name != "Saved name" || pet.Species != "rabbit" || pet.Health != 70 || pet.Diaper != 37 || ageCareLabel(*pet) != "Diaper" {
		t.Fatal("reload changed saved pet or active care")
	}
	pet.Created = time.Now().Add(-3 * 24 * time.Hour)
	pet.AgeTicks = 3 * ageTicksPerDay
	b.advanceTime(b.updateInterval)
	if ageCareLabel(*pet) != "Brushing" || pet.Grooming != 100 || pet.Diaper != 37 || pet.Name != "Saved name" || pet.Health != 70 {
		t.Fatal("growth reset the pet or retained obsolete care")
	}
}

// Ignore widths, spacing, coat decoration and facial features: anatomical
// growth must still change the outline, rather than stretching one template.
func TestGrowthChangesAnatomyBeyondWidth(t *testing.T) {
	for _, species := range petSpecies {
		silhouettes := map[string]bool{}
		for _, stage := range growthStages[1:] {
			pet := *newDefaultTamagotchi("Test")
			pet.Species = species
			pet.Stage = stage
			rows := actionPose(pet, "idle", 0)
			var outline []string
			for _, row := range rows {
				shape := strings.Map(func(r rune) rune {
					if strings.ContainsRune(`/\|()`, r) {
						return r
					}
					return -1
				}, row)
				if shape != "" {
					outline = append(outline, shape)
				}
			}
			silhouettes[strings.Join(outline, "\n")] = true
		}
		if len(silhouettes) < 7 {
			t.Errorf("%s: only %d anatomical growth shapes", species, len(silhouettes))
		}
	}
}

func TestTearsAreIntermittentAndPreserveSceneGeometry(t *testing.T) {
	for _, species := range petSpecies {
		for _, stage := range growthStages {
			for _, happiness := range []int{0, 10, 30, 100} {
				pet := *newDefaultTamagotchi("Test")
				pet.Species = species
				pet.Stage = stage
				pet.Happiness = happiness
				wet, dry := 0, 0
				for frame := 0; frame < 24; frame++ {
					pose := strings.Join(actionPose(pet, "idle", frame), "\n")
					if strings.Contains(pose, "💧") {
						wet++
					} else {
						dry++
					}
					scene := renderActionSprite(pet, "idle", 0, time.Duration(frame)*250*time.Millisecond)
					for _, line := range strings.Split(scene, "\n") {
						if uniseg.StringWidth(line) != actionSceneSize(pet).width {
							t.Fatal("tear shifted terminal geometry")
						}
					}
				}
				if happiness < 20 && (wet == 0 || dry == 0) {
					t.Fatalf("%s %s: no intermittent tears", species, stage)
				}
				if happiness >= 20 && wet > 0 {
					t.Fatalf("%s %s: content pet is crying", species, stage)
				}
				pet.IsAlive = false
				pet.Health = 0
				if strings.Contains(strings.Join(actionPose(pet, "idle", 5), "\n"), "💧") {
					t.Fatal("dead pet animated")
				}
			}
		}
	}
}

func TestEverySpeciesKeepsItsAgeFrameDuringMotion(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, stage := range growthStages {
			for _, species := range petSpecies {
				pet := *newDefaultTamagotchi("Frame")
				pet.Stage = stage
				pet.Species = species
				pet.compactArt = compact
				pet.Happiness = 0
				size := petArtSize(pet)
				for _, kind := range []string{"idle", "refuse", "food", "wash", "brush", "diaper", "sleep"} {
					for _, frame := range []int{0, 1, 5, 11, 16} {
						rows := actionPose(pet, kind, frame)
						if len(rows) != size.height {
							t.Fatalf("%s %s %s: height %d, want %d", species, stage, kind, len(rows), size.height)
						}
						for _, line := range rows {
							if uniseg.StringWidth(line) != size.width {
								t.Fatalf("%s %s %s: width %d, want %d", species, stage, kind, uniseg.StringWidth(line), size.width)
							}
						}
					}
				}
			}
		}
	}
}

// Species redrawn in the AA style mix wide katakana with narrow strokes. An
// East Asian Ambiguous glyph is one cell in some terminals and two in others,
// which would shear every row after it, so those glyphs are not allowed.
var aaStyleSpecies = petSpecies

func TestAAStyleArtAvoidsAmbiguousWidth(t *testing.T) {
	check := func(name string, art string) {
		for _, r := range slotPlaceholders.Replace(art) {
			if width.LookupRune(r).Kind() == width.EastAsianAmbiguous {
				t.Errorf("%s: %q (U+%04X) has ambiguous terminal width", name, r, r)
			}
		}
	}
	check("egg", eggArt)
	for _, species := range aaStyleSpecies {
		for i, art := range petPortraits[species] {
			check(fmt.Sprintf("%s portrait %d", species, i), art)
		}
		for i, art := range petArtwork[species] {
			check(fmt.Sprintf("%s artwork %d", species, i), art)
		}
	}
}

func TestSlotColumnCountsCellsNotBytes(t *testing.T) {
	if got := slotColumn("／＞ {b} {e}", "{e}"); got != 7 {
		t.Fatalf("slotColumn = %d, want 7", got)
	}
	if got := slotColumn("no slot", "{e}"); got != -1 {
		t.Fatalf("slotColumn = %d, want -1", got)
	}
}

func TestCatMouthCentredBetweenEyes(t *testing.T) {
	for _, stage := range growthStages[4:] {
		p := *newDefaultTamagotchi("Test")
		p.Species, p.Stage = "cat", stage
		m := animalModel(p)
		if 2*m.mouthCol != m.eyeCol+m.secondEyeCol {
			t.Errorf("%s: mouth at %d, eyes at %d and %d", stage, m.mouthCol, m.eyeCol, m.secondEyeCol)
		}
	}
}

func TestAACatTailEndsInTipThatFlicks(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, stage := range growthStages[2:] {
			p := *newDefaultTamagotchi("Tail")
			p.Species, p.Stage, p.compactArt = "cat", stage, compact
			still := strings.Join(actionPose(p, "idle", 0), "\n")
			flick := strings.Join(actionPose(p, "idle", 3), "\n")
			if !strings.Contains(still, "つ") || strings.Contains(still, "ノ\n") {
				t.Fatalf("%s compact=%v: resting tail should end in つ", stage, compact)
			}
			if !strings.Contains(flick, "ノ") || strings.Count(flick, "つ") != strings.Count(still, "つ")-1 {
				t.Fatalf("%s compact=%v: tail tip does not flick", stage, compact)
			}
			for _, line := range strings.Split(still, "\n") {
				if i := strings.Index(line, "つ"); i >= 0 && strings.TrimSpace(line[i+len("つ"):]) != "" {
					t.Fatalf("%s compact=%v: something follows the tail tip: %q", stage, compact, line)
				}
			}
		}
	}
}

func TestCompactArtRespectsHeightLimit(t *testing.T) {
	for _, species := range petSpecies {
		for _, stage := range growthStages[1:] {
			p := *newDefaultTamagotchi("Limit")
			p.Species, p.Stage, p.compactArt, p.artHeightLimit = species, stage, true, 13
			if rows := actionPose(p, "idle", 0); len(rows) > 13 {
				t.Errorf("%s %s: %d rows, limit 13", species, stage, len(rows))
			}
		}
	}
}

func TestRabbitEarFlickBendsOnlyTheEar(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, stage := range growthStages[1:] {
			p := *newDefaultTamagotchi("Ear")
			p.Species, p.Stage, p.compactArt, p.Happiness = "rabbit", stage, compact, 70
			rest, flick := actionPose(p, "idle", 0), actionPose(p, "idle", 4)
			if len(rest) != len(flick) {
				t.Fatalf("%s compact=%v: flick changes the height", stage, compact)
			}
			face := animalModel(p).faceRow - 1 // brow row: everything from here down stays put
			changed := false
			for i := range rest {
				if rest[i] != flick[i] {
					if i >= face {
						t.Fatalf("%s compact=%v: flick changes row %d below the ear:\n%q\n%q", stage, compact, i, rest[i], flick[i])
					}
					changed = true
				}
			}
			if !changed && growthIndex(stage) > 1 {
				t.Fatalf("%s compact=%v: the ear does not flick", stage, compact)
			}
		}
	}
}

// Refusing shakes the head; it must never tear the body. Animals with a neck
// move their head, while the guinea pig and Tux (head fused to the body) only
// turn their face inside an outline that stays put.
func TestRefusalMovesOnlyTheHead(t *testing.T) {
	// Stated here, not taken from the code under test, so a regression in
	// headFusedToBody cannot switch its own check off.
	fused := map[string]bool{"guinea_pig": true, "penguin": true}
	faceGlyphs := strings.NewReplacer("(", " ", ")", " ", "<", " ", ">", " ", "ミ", "  ", "彡", "  ",
		"^", " ", "⋂", " ", "●", " ", "ω", " ", "ᴗ", " ", "-", " ", "~", " ", "∩", " ", ";", " ", ".", " ")
	for _, compact := range []bool{false, true} {
		for _, species := range petSpecies {
			for _, stage := range growthStages[1:] {
				p := *newDefaultTamagotchi("No")
				p.Species, p.Stage, p.compactArt, p.Happiness = species, stage, compact, 70
				still, shake := actionPose(p, "refuse", 0), actionPose(p, "refuse", 1)
				model := animalModel(p)
				head := model.mouthRow
				if species == "rabbit" {
					head++
				}
				moved := false
				for i := range still {
					a, b := strings.TrimRight(still[i], " "), strings.TrimRight(shake[i], " ")
					if a != b {
						moved = true
						if i > head {
							t.Fatalf("%s %s compact=%v: refusal changes body row %d:\n%q\n%q", species, stage, compact, i, a, b)
						}
					}
					if !fused[species] && i <= head && a != "" && a == b {
						t.Fatalf("%s %s compact=%v: head row %d stays behind while the head shakes: %q", species, stage, compact, i, a)
					}
					if fused[species] && strings.TrimRight(faceGlyphs.Replace(a), " ") != strings.TrimRight(faceGlyphs.Replace(b), " ") {
						t.Fatalf("%s %s compact=%v: refusal moves the outline on row %d:\n%q\n%q", species, stage, compact, i, a, b)
					}
				}
				if !moved {
					t.Fatalf("%s %s compact=%v: refusal does not move", species, stage, compact)
				}
			}
		}
	}
}
