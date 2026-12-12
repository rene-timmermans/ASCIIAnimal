package app

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

const defaultUpdateInterval = 8 * time.Hour / 100

// App contains the tview application, the layout for the display, and the loaded config
type App struct {
	TApp              *tview.Application
	TLayout           *tview.Flex
	Config            *config.Config
	viewsList         map[string]*tview.List
	infoView          *tview.TextView
	spriteView        *tview.TextView
	currentTamagotchi *Tamagotchi
	memorials         []config.Memorial
	gameEvents        []GameEvent
	modal             *tview.Modal
	activity          *activity
	done              chan struct{}

	stateMu         sync.RWMutex
	eventsMu        sync.Mutex
	uiMu            sync.Mutex
	tuiRunning      bool
	activityActive  bool
	uiSection       string
	uiModal         bool
	uiRefreshQueued bool
	animationFrame  int64
	animationPeriod time.Duration
	lastSleepSecond int64
	uiReady         bool
	uiReadyOnce     sync.Once
	needsRefresh    bool
	progressAt      time.Time // simulated wall-clock instant during catch-up only
	timeAccumulator time.Duration
	updateInterval  time.Duration
	// fullSpeedRange lets Options set any pace from 0 to 100% for the rest
	// of this session (developer use); it is never saved.
	fullSpeedRange   bool
	exiting          bool
	dismissSaveError func()
}

// NewApp returns an instance of the application, initialized with the provided config
func NewApp(cfg *config.Config) *App {
	cfg.App.Language = normalizeLanguage(cfg.App.Language)
	// A saved pace outside the range players can choose moves to the nearest
	// bound, so every system (and offline catch-up) uses the same pace.
	cfg.App.SpeedPercent = clampPlayerSpeed(cfg.App.SpeedPercent)
	app := &App{
		TApp:           tview.NewApplication(),
		done:           make(chan struct{}),
		Config:         cfg,
		viewsList:      make(map[string]*tview.List),
		gameEvents:     make([]GameEvent, 0),
		updateInterval: hungerDuration(cfg.App.SpeedPercent) / 100,
	}

	app.initializeStateFromConfig()

	pages, info := app.getPagesInfo()

	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(pages, 0, 1, true).
		AddItem(info, 2, 1, false)

	app.TApp.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlC {
			app.quit()
			return nil
		}
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyCtrlS {
			if app.dismissSaveError != nil {
				app.dismissSaveError()
			} else {
				app.returnToStatus()
			}
			return nil
		}
		if app.modal != nil {
			return event
		}
		if app.activity != nil {
			return app.activityInput(event)
		}
		if isFullSpeedKey(event) {
			app.fullSpeedRange = true
			if list := app.viewsList["options"]; list != nil {
				app.generateOptionsList(list) // show the full range of presets
			}
			app.goToSection(optionsSection, info)
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Modifiers() == tcell.ModNone {
			sections := map[rune]string{'s': statusSection, 'f': feedSection, 'p': playSection, 'z': sleepSection, 'y': hygieneSection, 'o': optionsSection, 'e': eventsSection, 'g': graveyardSection, 'h': helpSection}
			if section, ok := sections[event.Rune()]; ok {
				app.goToSection(section, info)
				return nil
			}
			switch event.Rune() {
			case 'r':
				app.showRestartModal()
				return nil
			case 'q':
				app.quit()
				return nil
			}
		}
		switch event.Key() {
		case tcell.KeyCtrlH:
			app.goToSection(helpSection, info)
		case tcell.KeyCtrlF:
			app.goToSection(feedSection, info)
		case tcell.KeyCtrlP:
			app.goToSection(playSection, info)
		case tcell.KeyCtrlL:
			app.goToSection(sleepSection, info)
		case tcell.KeyCtrlY:
			app.goToSection(hygieneSection, info)
		case tcell.KeyCtrlO:
			app.goToSection(optionsSection, info)
		case tcell.KeyCtrlG:
			app.goToSection(graveyardSection, info)
		case tcell.KeyCtrlE:
			app.goToSection(eventsSection, info)
		case tcell.KeyCtrlR:
			app.showRestartModal()
		}
		return event
	})

	app.TLayout = layout

	// Start the game loop
	go app.gameLoop()

	return app
}

func (a *App) initializeStateFromConfig() {
	a.memorials = append([]config.Memorial(nil), a.Config.Memorials...)
	if a.Config.App.LastLogin.IsZero() {
		a.currentTamagotchi = newDefaultTamagotchi(randomName())
		a.updateConfigFromState()
	} else {
		cfg := a.Config.Tamagotchi
		a.currentTamagotchi = &Tamagotchi{
			PauseOnExit: cfg.PauseOnExit,
			PausesUsed:  max(0, min(pauseLimit, cfg.PausesUsed)),
			Diaper:      cfg.Diaper, LastChange: cfg.LastChange,
			DiaperDayTicks: cfg.DiaperDayTicks, DiaperEventCount: cfg.DiaperEventCount, DiaperNextEvent: cfg.DiaperNextEvent, DiaperEvents: cfg.DiaperEvents,
			Species:      cfg.Species,
			HealthyTicks: cfg.HealthyTicks,
			Cleanliness:  cfg.Cleanliness, Grooming: cfg.Grooming, GroomTicks: cfg.GroomTicks, CareTicks: cfg.CareTicks, SatedTicks: cfg.SatedTicks, BoredTicks: cfg.BoredTicks, LastWash: cfg.LastWash, LastBrush: cfg.LastBrush,
			Name:       cfg.Name,
			Age:        cfg.Age,
			AgeTicks:   initialAgeTicks(cfg, a.Config.App.LastLogin),
			Hunger:     cfg.Hunger,
			Happiness:  cfg.Happiness,
			Health:     cfg.Health,
			Energy:     cfg.Energy,
			Weight:     cfg.Weight,
			Stage:      cfg.Stage,
			Created:    cfg.Created,
			LastFed:    cfg.LastFed,
			LastPlay:   cfg.LastPlay,
			LastSleep:  cfg.LastSleep,
			IsAlive:    cfg.IsAlive,
			DeathCause: cfg.DeathCause,
			Died:       cfg.Died,
		}
	}

	if s := a.Config.Tamagotchi.Sleep; s != nil && a.currentTamagotchi.IsAlive && s.Option >= 0 && s.Option < len(sleepOptions) && s.Elapsed >= 0 && s.Elapsed < sleepOptions[s.Option].Duration {
		a.currentTamagotchi.Sleep = *s
		a.currentTamagotchi.Sleeping = true
	}
	if !knownSpecies(a.currentTamagotchi.Species) {
		a.currentTamagotchi.Species = randomSpecies()
	}
	a.currentTamagotchi.Age = int(a.currentTamagotchi.AgeTicks / ageTicksPerDay)
	a.timeAccumulator = maxDuration(0, minDuration(a.updateInterval-1, a.Config.App.TickRemainder))
	if a.currentTamagotchi.IsAlive {
		a.updateStageLocked(a.currentTamagotchi.Stage)
	}
	ensureDiaperSchedule(a.currentTamagotchi)
	a.checkDeathLocked("")
	a.archivePetLocked()
	// A terminal killed before the exit save still has the last explicit choice.
	if a.currentTamagotchi.consumeExitPause() {
		a.Config.App.Paused = true
	}
	a.applyOfflineProgress()
}

func (a *App) Run() error {
	a.uiMu.Lock()
	a.tuiRunning = true
	a.uiMu.Unlock()
	defer func() {
		a.uiMu.Lock()
		a.tuiRunning = false
		a.uiMu.Unlock()
		close(a.done)
	}()
	a.TApp.SetAfterDrawFunc(func(screen tcell.Screen) {
		a.markUIReady()
		a.TApp.SetAfterDrawFunc(nil)
	})
	// Persist the initialized/migrated pet before accepting input. If storage is
	// invalid, keep the old bytes and do not enter a game that cannot be saved.
	a.updateConfigFromState()
	now := time.Now()
	a.Config.App.LastLogin, a.Config.App.CurrentLogin = now, now
	if err := config.SaveConfig(a.Config); err != nil {
		return fmt.Errorf("could not save your pet: %w", err)
	}
	runErr := a.TApp.SetRoot(a.TLayout, true).EnableMouse(true).Run()
	if err := a.persistExit(); err != nil {
		return fmt.Errorf("could not save your pet: %w", err)
	}
	return runErr
}

func (a *App) showRestartModal() {
	if a.modal != nil {
		return // Modal already showing
	}

	modal := tview.NewModal().
		SetText(a.tr("Start a new egg?\n\nYour current pet’s progress will be reset.\nGraveyard entries are kept.")).
		AddButtons([]string{a.tr("Cancel"), a.tr("Restart")}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			if buttonLabel == a.tr("Restart") {
				a.restartTamagotchi()
			}
			a.TApp.SetRoot(a.TLayout, true).SetFocus(a.TLayout)
			a.modal = nil
			a.trackModal(false)
		})

	a.modal = modal
	a.trackModal(true)
	a.TApp.SetRoot(modal, true).SetFocus(modal)
}

func (a *App) restartTamagotchi() {
	newName := randomName()
	newTamagotchi := newDefaultTamagotchi(newName)

	a.stateMu.Lock()
	a.archivePetLocked()
	a.currentTamagotchi = newTamagotchi
	a.timeAccumulator = 0
	a.stateMu.Unlock()

	a.eventsMu.Lock()
	a.gameEvents = make([]GameEvent, 0)
	a.eventsMu.Unlock()

	a.addLocalizedEvent("RESTART", "Started a new tamagotchi named %s! 🥚", newName)
	a.updateConfigFromState()
}

func (a *App) gameLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	lastTick := time.Now()
	for {
		var now time.Time
		select {
		case <-a.done:
			return
		case now = <-ticker.C:
		}
		elapsed := now.Sub(lastTick)
		lastTick = now
		if elapsed < 0 {
			elapsed = 0
		}
		a.advanceTime(elapsed)
		a.refreshUI()
	}
}

func (a *App) advanceTime(elapsed time.Duration) bool {
	if elapsed <= 0 {
		return false
	}

	changed := false
	a.stateMu.Lock()
	a.progressAt = time.Now().Add(-elapsed)
	for elapsed > 0 && a.currentTamagotchi != nil && a.currentTamagotchi.IsAlive && !a.exiting {
		step := minDuration(elapsed, a.updateInterval-a.timeAccumulator)
		a.progressAt = a.progressAt.Add(step)
		// Sleep earns its benefits as time passes, also between need ticks.
		wasSleeping := a.currentTamagotchi.Sleeping
		a.advanceSleepLocked(step)
		changed = changed || wasSleeping != a.currentTamagotchi.Sleeping
		a.timeAccumulator += step
		elapsed -= step
		if a.timeAccumulator >= a.updateInterval {
			a.timeAccumulator -= a.updateInterval
			a.applyTickLocked(wasSleeping)
			changed = true
		}
		if previous := a.currentTamagotchi.Stage; a.currentTamagotchi.IsAlive {
			a.updateStageLocked(previous)
			changed = changed || previous != a.currentTamagotchi.Stage
		}
	}
	a.progressAt = time.Time{}
	a.stateMu.Unlock()
	if changed {
		a.requestRefresh()
	}
	return changed
}

func (a *App) applyTickLocked(wasSleeping bool) {
	if a.currentTamagotchi == nil || !a.currentTamagotchi.IsAlive {
		return
	}

	t := a.currentTamagotchi
	before := *t

	if t.AgeTicks < maxAgeTicks {
		t.AgeTicks++
	}
	t.Age = int(t.AgeTicks / ageTicksPerDay)
	a.updateStageLocked(t.Stage)
	if t.SatedTicks > 0 {
		t.SatedTicks = math.Max(0, t.SatedTicks-1) // still full from the last meal
	} else {
		t.Hunger = min(100, t.Hunger+1)
	}
	if !wasSleeping {
		t.Energy = max(0, t.Energy-1)
	}
	t.CareTicks = (t.CareTicks + 1) % 6
	if t.CareTicks%3 == 0 {
		t.Cleanliness = max(0, t.Cleanliness-1)
	}
	if needsDiaper(*t) {
		a.advanceDiaperLocked()
	} else {
		t.GroomTicks = (t.GroomTicks + 1) % 21
		if t.GroomTicks == 0 {
			t.Grooming = max(0, t.Grooming-1)
		}
	}

	drain := 0
	if t.Hunger >= 80 || t.Cleanliness <= 20 || ageCareLevel(*t) <= 20 || t.Energy < 20 {
		drain = 1
	}
	drain = max(drain, dirtyDiaperDrain(*t))
	// Without games a pet slowly gets bored: a point every boredomTicks ticks
	// (about 2.5 an hour at normal speed), unless something else already
	// makes it unhappier.
	t.BoredTicks = (t.BoredTicks + 1) % boredomTicks
	if drain == 0 && t.BoredTicks == 0 {
		drain = 1
	}
	t.Happiness = max(0, min(moodCap(*t), t.Happiness-drain))
	a.warnAboutNeglectLocked(before)
	// Starvation is punished hard, neglected hygiene lightly; the source that
	// does the most damage is named if the pet dies.
	sources := []struct {
		cause  string
		damage int
	}{
		{"starvation", starvationDamage(t.Hunger)},
		{"dirt", hygieneDamage(t.Cleanliness, t.CareTicks)},
		{ageCareKind(*t), hygieneDamage(ageCareLevel(*t), t.CareTicks)},
	}
	damage, cause, worst := 0, "", 0
	for _, s := range sources {
		damage += s.damage
		if s.damage > worst {
			cause, worst = s.cause, s.damage
		}
	}
	t.Health = max(0, t.Health-damage)
	a.checkDeathLocked(cause)
	if !t.IsAlive {
		return
	}

	a.applyRecoveryLocked()
}

func (a *App) updateStageLocked(previousStage string) {
	if a.currentTamagotchi == nil {
		return
	}

	t := a.currentTamagotchi
	// Pets saved under a faster growth schedule keep the stage they reached.
	level := growthIndex(t.Stage)
	age := a.ageDurationLocked()
	for level+1 < len(growthAges) && age >= growthAges[level+1] {
		level++
	}
	wasInDiapers := needsDiaper(*t)
	t.Stage = growthStages[level]
	if wasInDiapers && !needsDiaper(*t) {
		t.Grooming = 100
		t.GroomTicks = 0
	}

	if previousStage != a.currentTamagotchi.Stage {
		a.addLocalizedEvent("EVOLUTION", "Your tamagotchi evolved to %s! 🎉", translatedArgument(a.currentTamagotchi.Stage))
	}
}

func (a *App) applyOfflineProgress() {
	if a.Config.App.Paused {
		a.Config.App.Paused = false
		a.Config.App.LastLogin = a.Config.App.CurrentLogin
		a.updateConfigFromState()
		return
	}
	if a.Config.App.LastLogin.IsZero() {
		return
	}

	elapsed := a.Config.App.CurrentLogin.Sub(a.Config.App.LastLogin)
	if elapsed <= 0 {
		return
	}

	changed := a.advanceTime(elapsed)
	a.Config.App.LastLogin = a.Config.App.CurrentLogin
	a.updateConfigFromState()
	if changed {
		a.addLocalizedEvent("PROGRESS", "Time passed while you were away: %s.", durationArgument(elapsed))
	}
}

func (a *App) requestRefresh() {
	a.uiMu.Lock()
	a.needsRefresh = true
	ready := a.uiReady
	running := a.tuiRunning
	a.uiMu.Unlock()

	if ready && running {
		go a.refreshUI()
	}
}

func (a *App) refreshUI() {
	a.uiMu.Lock()
	if !a.tuiRunning || !a.uiReady || a.TApp == nil {
		a.uiMu.Unlock()
		return
	}
	if a.uiRefreshQueued {
		a.uiMu.Unlock()
		return
	}
	a.uiMu.Unlock()
	t, _ := a.tamagotchiSnapshot()
	now := time.Now()
	a.uiMu.Lock()
	if !a.tuiRunning || !a.uiReady || a.uiRefreshQueued {
		a.uiMu.Unlock()
		return
	}
	refresh := a.needsRefresh
	due := a.animationDueLocked(now, t)
	if !refresh && !due {
		a.uiMu.Unlock()
		return
	}
	a.needsRefresh = false
	a.uiRefreshQueued = true
	a.uiMu.Unlock()

	a.TApp.QueueUpdate(func() {
		defer func() { a.uiMu.Lock(); a.uiRefreshQueued = false; a.uiMu.Unlock() }()
		draw := refresh || a.activity != nil || a.modal != nil
		defer func() {
			if draw {
				a.TApp.ForceDraw()
			}
		}()
		if a.modal == nil {
			a.tickActivity(time.Now())
		}
		if a.activity == nil && a.modal == nil && a.spriteView != nil {
			name, _ := a.TLayout.GetItem(0).(*tview.Pages).GetFrontPage()
			if name == statusSection {
				draw = a.updateSpriteView(a.spriteView) || draw
			}
		}
		if t, ok := a.tamagotchiSnapshot(); ok && t.Sleeping && (refresh || now.Unix() != a.lastSleepSecond) {
			a.lastSleepSecond = now.Unix()
			draw = true
			if list := a.viewsList["status"]; list != nil {
				a.generateStatusList(list)
			}
			if list := a.viewsList["sleep"]; list != nil {
				a.generateSleepList(list)
			}
		}
		if !refresh {
			return
		}
		if list := a.viewsList["status"]; list != nil {
			a.generateStatusList(list)
		}
		if a.spriteView != nil {
			a.updateSpriteView(a.spriteView)
		}
		if list := a.viewsList["feed"]; list != nil {
			a.generateFeedList(list)
		}
		if list := a.viewsList["play"]; list != nil {
			a.generatePlayList(list)
		}
		if list := a.viewsList["sleep"]; list != nil {
			a.generateSleepList(list)
		}
		if list := a.viewsList["hygiene"]; list != nil {
			a.generateHygieneList(list)
		}
		if list := a.viewsList["options"]; list != nil {
			a.generateOptionsList(list)
		}
		if list := a.viewsList["graveyard"]; list != nil {
			a.generateGraveyardList(list)
		}
		if list := a.viewsList["events"]; list != nil {
			a.generateEventsList(list)
		}
	})
}

func (a *App) updateConfigFromState() {
	a.stateMu.RLock()
	if a.currentTamagotchi == nil {
		a.stateMu.RUnlock()
		return
	}
	t := *a.currentTamagotchi
	memorials := append([]config.Memorial(nil), a.memorials...)
	remainder := a.timeAccumulator
	a.stateMu.RUnlock()

	a.Config.Memorials = memorials
	a.Config.App.TickRemainder = remainder
	a.Config.Tamagotchi.PauseOnExit = t.PauseOnExit
	a.Config.Tamagotchi.PausesUsed = t.PausesUsed
	a.Config.Tamagotchi.Died = t.Died
	a.Config.Tamagotchi.Sleep = nil
	if t.Sleeping {
		s := t.Sleep
		a.Config.Tamagotchi.Sleep = &s
	}
	a.Config.Tamagotchi.Species = t.Species
	a.Config.Tamagotchi.HealthyTicks = t.HealthyTicks
	a.Config.Tamagotchi.Cleanliness = t.Cleanliness
	a.Config.Tamagotchi.DiaperDayTicks = t.DiaperDayTicks
	a.Config.Tamagotchi.DiaperEventCount = t.DiaperEventCount
	a.Config.Tamagotchi.DiaperNextEvent = t.DiaperNextEvent
	a.Config.Tamagotchi.DiaperEvents = t.DiaperEvents
	a.Config.Tamagotchi.Diaper = t.Diaper
	a.Config.Tamagotchi.LastChange = t.LastChange
	a.Config.Tamagotchi.Grooming = t.Grooming
	a.Config.Tamagotchi.GroomTicks = t.GroomTicks
	a.Config.Tamagotchi.CareTicks = t.CareTicks
	a.Config.Tamagotchi.SatedTicks = t.SatedTicks
	a.Config.Tamagotchi.BoredTicks = t.BoredTicks
	a.Config.Tamagotchi.LastWash = t.LastWash
	a.Config.Tamagotchi.LastBrush = t.LastBrush
	a.Config.Tamagotchi.Name = t.Name
	a.Config.Tamagotchi.Age = t.Age
	ageTicks := t.AgeTicks
	a.Config.Tamagotchi.AgeTicks = &ageTicks
	a.Config.Tamagotchi.Hunger = t.Hunger
	a.Config.Tamagotchi.Happiness = t.Happiness
	a.Config.Tamagotchi.Health = t.Health
	a.Config.Tamagotchi.Energy = t.Energy
	a.Config.Tamagotchi.Weight = t.Weight
	a.Config.Tamagotchi.Stage = t.Stage
	a.Config.Tamagotchi.DeathCause = t.DeathCause
	a.Config.Tamagotchi.Created = t.Created
	a.Config.Tamagotchi.LastFed = t.LastFed
	a.Config.Tamagotchi.LastPlay = t.LastPlay
	a.Config.Tamagotchi.LastSleep = t.LastSleep
	a.Config.Tamagotchi.IsAlive = t.IsAlive
}

func (a *App) tamagotchiSnapshot() (Tamagotchi, bool) {
	a.stateMu.RLock()
	defer a.stateMu.RUnlock()

	if a.currentTamagotchi == nil {
		return Tamagotchi{}, false
	}

	return *a.currentTamagotchi, true
}

func (a *App) eventsSnapshot() []GameEvent {
	a.eventsMu.Lock()
	defer a.eventsMu.Unlock()

	if len(a.gameEvents) == 0 {
		return nil
	}

	events := make([]GameEvent, len(a.gameEvents))
	copy(events, a.gameEvents)
	return events
}

func newDefaultTamagotchi(name string) *Tamagotchi {
	now := time.Now()
	pet := &Tamagotchi{
		Species:     randomSpecies(),
		Cleanliness: 100, Diaper: 100, Grooming: 100,
		Name:      name,
		Age:       0,
		Hunger:    50,
		Happiness: 50,
		Health:    100,
		Energy:    100,
		Weight:    50.0,
		Stage:     "egg",
		Created:   now,
		LastFed:   now,
		LastPlay:  now,
		LastSleep: now,
		IsAlive:   true,
	}
	newDiaperSchedule(pet)
	return pet
}

func formatDuration(d time.Duration) string {
	if d >= 24*time.Hour {
		days := d / (24 * time.Hour)
		hours := (d % (24 * time.Hour)) / time.Hour
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if d >= time.Hour {
		hours := d / time.Hour
		minutes := (d % time.Hour) / time.Minute
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	if d >= time.Minute {
		minutes := d / time.Minute
		seconds := (d % time.Minute) / time.Second
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	seconds := d / time.Second
	if seconds <= 0 {
		seconds = 1
	}
	return fmt.Sprintf("%ds", seconds)
}

func (a *App) addGameEvent(eventType, message string) {
	a.addGameEventRecord(GameEvent{Type: eventType, Message: message, Timestamp: time.Now()})
}
func (a *App) addGameEventRecord(event GameEvent) {
	a.eventsMu.Lock()
	a.gameEvents = append(a.gameEvents, event)

	if len(a.gameEvents) > 50 {
		a.gameEvents = a.gameEvents[len(a.gameEvents)-50:]
	}
	a.eventsMu.Unlock()

	a.requestRefresh()
}

func (a *App) markUIReady() {
	a.uiReadyOnce.Do(func() {
		a.uiMu.Lock()
		a.uiReady = true
		needs := a.needsRefresh
		a.uiMu.Unlock()

		if needs {
			go a.refreshUI()
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Call while holding stateMu, or before starting the game loop.
// checkDeathLocked ends the pet's life at zero health and records the cause,
// so the player can see what went wrong.
func (a *App) checkDeathLocked(cause string) {
	t := a.currentTamagotchi
	if t != nil && t.Health <= 0 {
		t.Health = 0
		t.HealthyTicks = 0
		if t.IsAlive {
			t.IsAlive = false
			t.Sleeping = false
			t.Died = a.progressAt
			if t.Died.IsZero() {
				t.Died = time.Now()
			}
			t.DeathCause = cause
			if label, ok := deathCauseLabels[cause]; ok {
				a.addLocalizedEvent("DEATH", "Your tamagotchi has passed away: %s 💔", translatedArgument(label))
			} else {
				a.addLocalizedEvent("DEATH", "Your tamagotchi has passed away... 💔")
			}
		}
		a.archivePetLocked()
	}
}

// deathCauseLabels name what a pet died of, for the status screen and log.
var deathCauseLabels = map[string]string{
	"starvation":  "starvation",
	"overfeeding": "overfeeding",
	"treats":      "too many treats while overweight",
	"dirt":        "illness from dirt",
	"diaper":      "illness from a dirty diaper",
	"brushing":    "illness from a neglected coat",
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}

// isFullSpeedKey reports Ctrl+Alt+Q, which terminals send either as Ctrl+Q
// with Alt or as q with Ctrl and Alt.
func isFullSpeedKey(event *tcell.EventKey) bool {
	mods := event.Modifiers()
	if mods&tcell.ModAlt == 0 {
		return false
	}
	return event.Key() == tcell.KeyCtrlQ || (event.Key() == tcell.KeyRune && (event.Rune() == 'q' || event.Rune() == 'Q') && mods&tcell.ModCtrl != 0)
}
