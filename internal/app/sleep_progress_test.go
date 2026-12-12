package app

import (
	"testing"
	"time"

	"github.com/rene-timmermans/asciianimal/internal/config"
)

func restedFixture(a *App) *Tamagotchi {
	p := a.currentTamagotchi
	p.Stage = "adult"
	p.AgeTicks = 10 * ageTicksPerDay
	p.Hunger = 0
	p.Energy = 40
	p.Health = 80
	p.Happiness = 80
	return p
}

func TestSleepEarnsRestOverTimeAndCannotBeSkipped(t *testing.T) {
	a := testApp(t)
	p := restedFixture(a)
	a.startCare("sleep", 0)
	a.returnToStatus() // Skip the introductory animation, not the actual sleep.
	if !p.Sleeping || p.Energy != 40 || p.Health != 80 {
		t.Fatal("sleep gave instant benefits")
	}
	a.advanceTime(10 * time.Minute)
	if !p.Sleeping || p.Energy != 46 || p.Sleep.Elapsed != 10*time.Minute {
		t.Fatalf("wrong partial rest: %+v", p)
	}
	before := *p
	a.putTamagotchiToSleep(3)
	a.feedTamagotchi(0)
	a.rewardGame(0, 3, 3)
	a.startCare("wash", 0)
	a.startFeeding(0)
	a.playWithTamagotchi(0)
	if *p != before || a.activity != nil {
		t.Fatal("sleeping pet accepted another action or reset sleep")
	}
	a.wakePet()
	if p.Sleeping || p.Energy != 46 {
		t.Fatal("early wake granted unearned energy")
	}
	energy := p.Energy
	a.wakePet()
	if p.Energy != energy {
		t.Fatal("wake applied twice")
	}
}

func TestSleepCompletesOnceAndStillAllowsNeglectDamage(t *testing.T) {
	a := testApp(t)
	p := restedFixture(a)
	a.putTamagotchiToSleep(0)
	a.advanceTime(29 * time.Minute)
	a.needsRefresh = false
	a.advanceTime(time.Minute)
	if !a.needsRefresh {
		t.Fatal("automatic wake did not refresh menus and status")
	}
	if p.Sleeping || p.Energy != 60 || p.Health != 86 || countEvents(a, "SLEEP") != 2 {
		t.Fatalf("wrong completed rest: energy=%d health=%d events=%d", p.Energy, p.Health, countEvents(a, "SLEEP"))
	}
	a.advanceTime(a.updateInterval)
	if p.Energy != 59 || countEvents(a, "SLEEP") != 2 {
		t.Fatal("sleep repeated or awake energy did not drain")
	}
	b := testApp(t)
	q := restedFixture(b)
	q.Cleanliness = 0
	q.Health = 1
	b.putTamagotchiToSleep(0)
	b.advanceTime(b.updateInterval)
	if q.IsAlive || q.Sleeping || q.Health != 0 {
		t.Fatal("sleep protected a neglected pet from death")
	}
}

func TestSleepUsesSharedPaceAndPreservesEarnedRestOnSpeedChange(t *testing.T) {
	for _, speed := range []int{0, 50, 100} {
		a := testApp(t)
		p := restedFixture(a)
		a.updateInterval = hungerDuration(speed) / 100
		a.putTamagotchiToSleep(0)
		realDuration := time.Duration(float64(30*time.Minute) * float64(a.updateInterval) / float64(defaultUpdateInterval))
		a.advanceTime(realDuration / 2)
		if p.Energy != 50 || !p.Sleeping {
			t.Fatalf("pace %d: energy %d", speed, p.Energy)
		}
		a.applySpeed(50)
		if p.Energy != 50 || p.Sleep.Elapsed != 15*time.Minute {
			t.Fatal("changing pace altered earned sleep")
		}
		a.advanceTime(15 * time.Minute)
		if p.Sleeping || p.Energy != 60 {
			t.Fatal("remaining sleep used wrong pace")
		}
	}
}

func TestEncryptedSleepSavePauseAndOfflineCatchup(t *testing.T) {
	for _, paused := range []bool{false, true} {
		t.Run(map[bool]string{true: "paused", false: "living"}[paused], func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			a := testApp(t)
			p := restedFixture(a)
			a.putTamagotchiToSleep(1)
			a.advanceTime(5*time.Minute + time.Second)
			before := *p
			a.currentTamagotchi.PauseOnExit = paused
			if err := a.persistExit(); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg.App.CurrentLogin = cfg.App.LastLogin.Add(10 * time.Minute)
			b := testApp(t)
			b.Config = cfg
			b.initializeStateFromConfig()
			after := *b.currentTamagotchi
			want := before.Sleep.Elapsed
			if !paused {
				want += 10 * time.Minute
			}
			if !after.Sleeping || after.Sleep.Elapsed != want {
				t.Fatalf("pause=%v: elapsed %v want %v", paused, after.Sleep.Elapsed, want)
			}
			b.applyOfflineProgress()
			if b.currentTamagotchi.Sleep.Elapsed != want {
				t.Fatal("offline rest counted twice")
			}
			b.advanceTime(time.Minute)
			if b.currentTamagotchi.Sleep.Elapsed != want+time.Minute {
				t.Fatal("sleep did not resume")
			}
		})
	}
}

func TestOverweightTreatsCostExtraHealthAndCanKill(t *testing.T) {
	for _, tc := range []struct {
		food   int
		weight float64
		damage int
	}{{4, 60, 0}, {6, 60, 0}, {4, 70, 3}, {6, 70, 3}, {0, 80, 0}, {4, 68.5, 0}, {4, 68.6, 3}} {
		a := testApp(t)
		p := a.currentTamagotchi
		p.Weight = tc.weight
		p.Hunger = 50
		a.feedTamagotchi(tc.food)
		if p.Health != 100-tc.damage {
			t.Fatalf("food %d, weight %f: health %d", tc.food, tc.weight, p.Health)
		}
	}
	a := testApp(t)
	p := a.currentTamagotchi
	p.Weight = 80
	p.Hunger = 50
	p.Health = 3
	a.feedTamagotchi(6)
	if p.IsAlive || p.DeathCause != "treats" || len(a.memorials) != 1 {
		t.Fatal("lethal treat did not record cause")
	}
}
