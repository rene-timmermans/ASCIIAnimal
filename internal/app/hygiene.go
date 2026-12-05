package app

import (
	"fmt"
	"time"

	"github.com/rivo/tview"
)

// Each neglected need contributes independently; damage increases toward zero.
// hygieneMoodCap is the highest Happiness a pet can feel while its worst
// hygiene need (cleanliness, or diaper/brushing) is neglected: at most
// neutral in the thirties, worried in the twenties and sad at 20% or below.
// Washing lifts the cap, but lost happiness has to be earned back.
func hygieneMoodCap(t Tamagotchi) int {
	switch worst := min(t.Cleanliness, ageCareLevel(t)); {
	case worst >= 40:
		return 100
	case worst >= 30:
		return 59
	case worst > 20:
		return 39
	default:
		return 19
	}
}

// moodCap is the highest Happiness a pet can feel given how it is doing. A
// pet in trouble must look it long before it dies: as health falls, hunger
// rises or hygiene is neglected, its face passes through content, neutral,
// worried, sad and finally crying, urging the player to act.
func moodCap(t Tamagotchi) int {
	health := healthMoodCap(t)
	hunger := 100
	switch {
	case t.Hunger >= 100:
		hunger = 0
	case t.Hunger >= 90:
		hunger = 19
	case t.Hunger >= 80:
		hunger = 39
	case t.Hunger >= 60:
		hunger = 59
	}
	return min(min(health, hunger), hygieneMoodCap(t))
}

// healthMoodCap is the part of moodCap that comes from health alone.
func healthMoodCap(t Tamagotchi) int {
	switch {
	case t.Health < 10:
		return 0
	case t.Health < 20:
		return 19
	case t.Health < 40:
		return 39
	case t.Health < 60:
		return 59
	case t.Health < 80:
		return 79
	default:
		return 100
	}
}

// hygieneDamage is the health a pet loses per tick for one neglected hygiene
// need. Being dirty is unpleasant rather than acute, so it is punished
// lightly: below 40% a point every third tick, at 20% or below a point per
// tick and at 0% two. From full health that takes about eight hours at
// normal speed, time enough to notice the sad face and the warnings.
func hygieneDamage(value, careTick int) int {
	switch {
	case value >= 40:
		return 0
	case value > 20:
		if careTick%3 == 0 {
			return 1
		}
		return 0
	case value > 0:
		return 1
	default:
		return 2
	}
}

// starvationDamage is the health a pet loses per tick when it is not fed.
// Hunger builds up slowly (eight hours from full to empty at normal speed),
// but a starving pet declines fast: three points per tick from 90%, six at
// 100%.
func starvationDamage(hunger int) int {
	switch {
	case hunger >= 100:
		return 6
	case hunger >= 90:
		return 3
	default:
		return 0
	}
}

// warnAboutNeglectLocked writes a log warning when a need crosses into danger,
// so a pet never declines without notice.
func (a *App) warnAboutNeglectLocked(before Tamagotchi) {
	t := a.currentTamagotchi
	crossedUp := func(old, now, limit int) bool { return old < limit && now >= limit }
	crossedDown := func(old, now, limit int) bool { return old >= limit && now < limit }
	switch {
	case crossedUp(before.Hunger, t.Hunger, 90):
		a.addLocalizedEvent("WARNING", "Your pet is starving! Its health is dropping fast. Feed it now.")
	case crossedUp(before.Hunger, t.Hunger, 80):
		a.addLocalizedEvent("WARNING", "Your pet is very hungry.")
	}
	switch {
	case crossedDown(before.Cleanliness, t.Cleanliness, 21):
		a.addLocalizedEvent("WARNING", "Your pet is so dirty that it is getting sick. Wash it.")
	case crossedDown(before.Cleanliness, t.Cleanliness, 40):
		a.addLocalizedEvent("WARNING", "Your pet is getting dirty and unhappy.")
	}
	kind := ageCareKind(*t)
	if ageCareKind(before) != kind {
		return
	}
	old, now := ageCareLevel(before), ageCareLevel(*t)
	switch {
	case kind == "diaper" && crossedDown(old, now, 21):
		a.addLocalizedEvent("WARNING", "The dirty diaper is making your pet sick. Change it.")
	case kind == "diaper" && crossedDown(old, now, 40):
		a.addLocalizedEvent("WARNING", "The diaper needs changing.")
	case kind == "brushing" && crossedDown(old, now, 21):
		a.addLocalizedEvent("WARNING", "The neglected coat is making your pet sick. Brush it.")
	case kind == "brushing" && crossedDown(old, now, 40):
		a.addLocalizedEvent("WARNING", "Your pet needs brushing.")
	}
}

func (a *App) generateHygieneList(list *tview.List) {
	defer preserveSelection(list)()
	list.Clear()
	t, ok := a.tamagotchiSnapshot()
	if !ok {
		list.AddItem(a.tr("No tamagotchi available."), "", 0, nil)
		return
	}
	if !t.IsAlive {
		list.AddItem(a.tr("Your tamagotchi has passed away... 💔"), "", 0, nil)
		return
	}
	if a.sleepingCareMenu(list, t) {
		return
	}
	list.AddItem(a.tr("=== HYGIENE ==="), "", 0, nil)
	list.AddItem(a.tr("Wash — a bubbly bath"), "", 0, func() { a.startCare("wash", 0) })
	if needsDiaper(t) {
		list.AddItem(a.tr("Diaper — change into a fresh diaper"), "", 0, func() { a.startCare("diaper", 0) })
	} else {
		list.AddItem(a.tr("Brushing — care for fur and feathers"), "", 0, func() { a.startCare("brush", 0) })
	}
	list.AddItem("", "", 0, nil)
	list.AddItem(a.tr("Hygiene: ")+"🧴 "+a.createProgressBar(hygieneLevel(t), 100), "", 0, nil)
	list.AddItem(a.tr("Cleanliness: ")+"🧼 "+a.createProgressBar(t.Cleanliness, 100), "", 0, nil)
	list.AddItem(a.tr(ageCareLabel(t))+": "+ageCareIcon(t)+" "+a.createProgressBar(ageCareLevel(t), 100), "", 0, nil)
	list.AddItem(fmt.Sprintf(a.tr("Health: %s %s"), healthIcon(t.Health), fmt.Sprintf("%d/100", t.Health)), "", 0, nil)
	list.AddItem("", "", 0, nil)
	list.AddItem(a.tr("Below 40%, neglected hygiene damages health; the lower, the more."), "", 0, nil)
	list.AddItem(a.tr("Closer to 0% = more damage. Each active need counts independently."), "", 0, nil)
	if needsDiaper(t) {
		list.AddItem(a.tr("Accidents: 4–5 per day at 50% speed."), "", 0, nil)
		list.AddItem(a.tr("Each accident lowers Diaper by 35 points; no gradual decay."), "", 0, nil)
	} else {
		list.AddItem(a.tr("Brushing declines very slowly: 100 → 0 in ~7 days at 50% speed."), "", 0, nil)
	}
	list.AddItem(a.tr("Baths restore cleanliness; the second action restores age-specific care."), "", 0, nil)
	careName, careAt := a.tr("Last brushing"), t.LastBrush
	if needsDiaper(t) {
		careName, careAt = a.tr("Last diaper change"), t.LastChange
	}
	for _, action := range []struct {
		name string
		at   time.Time
	}{{a.tr("Last bath"), t.LastWash}, {careName, careAt}} {
		when := a.tr("Not yet")
		if !action.at.IsZero() {
			when = action.at.Format(a.tr("02 Jan 15:04"))
		}
		list.AddItem(a.tr(action.name)+": "+when, "", 0, nil)
	}
}

func (a *App) hygienePage() (string, tview.Primitive) {
	list := getList()
	a.viewsList["hygiene"] = list
	a.generateHygieneList(list)
	return hygieneSection, list
}

func isCare(kind string) bool {
	return kind == "sleep" || kind == "wash" || kind == "brush" || kind == "diaper"
}

func (a *App) startCare(kind string, index int) {
	if !isCare(kind) || a.activity != nil || a.modal != nil {
		return
	}
	if kind == "sleep" && (index < 0 || index >= len(sleepOptions)) {
		return
	}
	t, ok := a.tamagotchiSnapshot()
	if !ok || !t.IsAlive || t.Sleeping || ((kind == "brush" || kind == "diaper") && kind != ageCareKind(t)) {
		return
	}
	if kind == "sleep" && t.Energy > 60 {
		a.openActivity("refuse", index)
		a.activity.phase = "playing"
		a.activity.started = time.Now()
		a.activity.message = a.tr("Not sleepy! Energy must be 60% or lower.")
		a.renderActivity(time.Now())
		return
	}
	a.openActivity(kind, index)
	a.activity.started = time.Now()
	a.activity.phase = "playing"
	a.renderActivity(time.Now())
}

func (a *App) finishCare() {
	g := a.activity
	if g.phase == "result" {
		return
	}
	g.phase = "result"
	before, _ := a.tamagotchiSnapshot()
	if !before.IsAlive {
		g.message = a.tr("Your pet has passed away. Care cannot bring it back.")
		return
	}
	if g.kind == "sleep" {
		a.putTamagotchiToSleep(g.index)
		after, _ := a.tamagotchiSnapshot()
		g.message = a.tr("Sleep has started. Rest restores stats gradually; Esc returns to Status.")
		if !after.Sleeping {
			g.message = a.tr("Your pet cannot be cared for right now.")
		}
	} else {
		a.stateMu.Lock()
		t := a.currentTamagotchi
		if t == nil || !t.IsAlive || t.Sleeping {
			a.stateMu.Unlock()
			g.message = a.tr("Your pet cannot be cared for right now.")
			return
		}
		if (g.kind == "brush" || g.kind == "diaper") && g.kind != ageCareKind(*t) {
			a.stateMu.Unlock()
			g.message = fmt.Sprintf(a.tr("Your pet has grown: use %s now."), a.tr(ageCareLabel(*t)))
			return
		}
		if g.kind == "diaper" {
			t.Diaper = 100
			t.LastChange = time.Now()
			a.addLocalizedEvent("HYGIENE", "Fresh diaper! Diaper %d → 100", before.Diaper)
			g.message = fmt.Sprintf(a.tr("Fresh diaper! Diaper %d → 100"), before.Diaper)
		} else if g.kind == "wash" {
			t.Cleanliness = 100
			t.LastWash = time.Now()
			a.addLocalizedEvent("HYGIENE", "Squeaky clean! Cleanliness %d → 100", before.Cleanliness)
			g.message = fmt.Sprintf(a.tr("Squeaky clean! Cleanliness %d → 100"), before.Cleanliness)
		} else {
			t.Grooming = 100
			t.LastBrush = time.Now()
			t.GroomTicks = 0
			a.addLocalizedEvent("HYGIENE", "Freshly brushed! Brushing %d → 100", before.Grooming)
			g.message = fmt.Sprintf(a.tr("Freshly brushed! Brushing %d → 100"), before.Grooming)
		}
		a.resetRecoveryIfNeededLocked()
		// Hygiene stops neglect damage; washing alone does not heal existing illness.
		a.stateMu.Unlock()
		a.updateConfigFromState()
	}
}
