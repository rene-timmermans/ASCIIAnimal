package app

import (
	"strings"
	"testing"
	"time"
)

func TestSixExpressionsAcrossAllGrowthForms(t *testing.T) {
	for _, species := range petSpecies {
		for _, stage := range growthStages {
			p := *newDefaultTamagotchi("Test")
			p.Species = species
			p.Stage = stage
			faces := map[string]bool{}
			faceRow, mouthRow := 5, 6
			if stage != "egg" {
				model := animalModel(p)
				faceRow, mouthRow = model.faceRow, model.mouthRow
			}
			for _, happiness := range []int{100, 70, 50, 30, 10, 0} {
				p.Happiness = happiness
				idle := actionPose(p, "idle", 0)
				face := idle[faceRow-1] + idle[faceRow] + idle[mouthRow]
				if faces[face] {
					t.Fatalf("%s %s duplicated Happiness expression at %d", species, stage, happiness)
				}
				faces[face] = true
				for _, kind := range []string{"food", "sleep", "wash", "brush"} {
					pose := actionPose(p, kind, 0)
					if stage == "egg" {
						if pose[faceRow-1] != idle[faceRow-1] {
							t.Fatalf("%s %s %s hides Happiness expression", species, stage, kind)
						}
						continue
					}
					// The pet may lie down while asleep: read the brows at
					// the cells of the brow slots in the drawing it shows.
					model := poseModel(p, kind, 0)
					want := expressionFor(p.Happiness, true)
					if got := browsAt(pose, model); got != want.brow+want.rightBrow() {
						t.Fatalf("%s %s %s hides Happiness expression: brows %q, want %q", species, stage, kind, got, want.brow+want.rightBrow())
					}
				}
			}
		}
	}
}

func TestNeglectGraduallyLowersHappiness(t *testing.T) {
	for _, neglect := range []string{"hunger", "cleanliness", "brushing", "energy"} {
		a := testApp(t)
		p := a.currentTamagotchi
		p.Hunger = 0
		p.Happiness = 100
		switch neglect {
		case "hunger":
			p.Hunger = 80
		case "cleanliness":
			p.Cleanliness = 20
		case "brushing":
			p.Grooming = 20
			p.Stage = "adult"
			p.Created = time.Now().Add(-14 * 24 * time.Hour)
			p.AgeTicks = 14 * ageTicksPerDay
		case "energy":
			p.Energy = 19
		}
		a.advanceTime(5 * a.updateInterval)
		switch neglect {
		case "hunger":
			// Hunger at 80% makes the pet worried at once (moodCap).
			if p.Happiness != 39-4 {
				t.Fatalf("hunger at 80%% did not make the pet worried: %d", p.Happiness)
			}
		case "cleanliness", "brushing":
			// Hygiene at 20% makes the pet sad at once (hygieneMoodCap),
			// and it keeps losing a point per tick.
			if p.Happiness != 19-4 {
				t.Fatalf("%s at 20%% did not make the pet sad: %d", neglect, p.Happiness)
			}
		default:
			if p.Happiness != 95 {
				t.Fatalf("%s did not reduce Happiness gradually: %d", neglect, p.Happiness)
			}
		}
	}
}

func TestResultKeepsActualHappinessExpression(t *testing.T) {
	a := testApp(t)
	a.currentTamagotchi.Species = "cat"
	a.currentTamagotchi.Stage = "baby"
	a.currentTamagotchi.Happiness = 0
	a.startFeeding(0)
	a.tickActivity(a.activity.started.Add(4 * time.Second))
	p, _ := a.tamagotchiSnapshot()
	if p.Happiness != 5 {
		t.Fatal("wrong food Happiness")
	}
	p.compactArt = true
	p.artHeightLimit = 13
	expected := renderTamagotchiSprite(p)
	if !strings.Contains(a.activity.view.GetText(false), expected) {
		t.Fatal("result replaced real mood with a happy face")
	}
}

func TestNeglectedAgeCareHurtsHealthAtEveryAge(t *testing.T) {
	for i, stage := range growthStages {
		a := testApp(t)
		p := a.currentTamagotchi
		p.Stage = stage
		p.Created = time.Now().Add(-time.Duration(growthDays[i]) * 24 * time.Hour)
		p.AgeTicks = int64(growthAges[i] / defaultUpdateInterval)
		a.timeAccumulator = growthAges[i] % defaultUpdateInterval
		p.Grooming = 0
		p.Diaper = 0
		p.Hunger = 0
		a.advanceTime(a.updateInterval)
		// A soiled diaper drains Happiness harder than neglected brushing.
		if p.Health != 100-hygieneDamage(0, 0) || p.Happiness != min(moodCap(*p), 50-max(1, dirtyDiaperDrain(*p))) || needsMet(*p) {
			t.Fatalf("brushing neglect ignored at %s", stage)
		}
	}
}

// browsAt reads the glyphs a pose shows at the cells of its brow slots.
func browsAt(pose []string, model petModel) string {
	row := model.faceRow - 1
	template := model.lines[row]
	var out strings.Builder
	shown := newSpriteScene()
	shown.put(0, 0, pose[row])
	for {
		col := slotColumn(template, "{b}")
		if col < 0 {
			break
		}
		out.WriteString(shown[0][col])
		template = strings.Replace(template, "{b}", "b", 1)
	}
	return out.String()
}
