package app

import (
	"fmt"
	"math"
	"time"

	"github.com/rivo/tview"
)

var availableFoods = []Food{
	{Name: "🍎 Apple", Nutrition: 20, Happiness: 5, Energy: 10, WeightGain: 0.5},
	{Name: "🍕 Pizza", Nutrition: 40, Happiness: 15, Energy: 20, WeightGain: 2.0},
	{Name: "🥗 Salad", Nutrition: 15, Happiness: 3, Energy: 5, WeightGain: 0.2},
	{Name: "🍔 Burger", Nutrition: 50, Happiness: 20, Energy: 25, WeightGain: 3.0},
	{Name: "🍦 Ice Cream", Nutrition: 10, Happiness: 25, Energy: 15, WeightGain: 1.5, Treat: true},
	{Name: "🥕 Carrot", Nutrition: 25, Happiness: 8, Energy: 12, WeightGain: 0.3},
	{Name: "🍫 Chocolate", Nutrition: 15, Happiness: 30, Energy: 20, WeightGain: 1.0, Treat: true},
	{Name: "🥩 Steak", Nutrition: 60, Happiness: 10, Energy: 30, WeightGain: 4.0},
}

func (a *App) generateFeedList(listFeed *tview.List) {
	defer preserveSelection(listFeed)()
	listFeed.Clear()

	t, ok := a.tamagotchiSnapshot()
	if !ok {
		listFeed.AddItem(a.tr("No tamagotchi available."), "", 0, nil)
		return
	}

	if !t.IsAlive {
		listFeed.AddItem(a.tr("Your tamagotchi has passed away... 💔"), "", 0, nil)
		listFeed.AddItem(a.tr("Cannot feed a dead tamagotchi"), "", 0, nil)
		return
	}

	if a.sleepingCareMenu(listFeed, t) {
		return
	}
	listFeed.AddItem(a.tr("At Hunger 0–10%, your pet refuses food. Excess portions still hurt."), "", 0, nil)
	listFeed.AddItem(a.tr("Above 70g, ice cream and chocolate cost 3 extra health per serving."), "", 0, nil)
	listFeed.AddItem(a.tr("=== AVAILABLE FOOD ==="), "", 0, nil)
	listFeed.AddItem("", "", 0, nil) // Empty line

	for i, food := range availableFoods {
		foodIndex := i // Capture the index for the closure
		listFeed.AddItem(
			fmt.Sprintf(a.tr("%s (Nutrition: %d, Happiness: %d, Energy: %d, Weight: +%.1fg)"),
				a.tr(food.Name), food.Nutrition, food.Happiness, food.Energy, food.WeightGain),
			"",
			0,
			func() { a.startFeeding(foodIndex) },
		)
	}

	listFeed.AddItem("", "", 0, nil) // Empty line
	listFeed.AddItem(a.tr("=== FEEDING INFO ==="), "", 0, nil)
	listFeed.AddItem(fmt.Sprintf(a.tr("Current Hunger: %d/100"), t.Hunger), "", 0, nil)
	listFeed.AddItem(fmt.Sprintf(a.tr("Current Health: %d/100"), t.Health), "", 0, nil)
	listFeed.AddItem(fmt.Sprintf(a.tr("Current Weight: %.1f grams"), t.Weight), "", 0, nil)
	listFeed.AddItem(fmt.Sprintf(a.tr("Last Fed: %s"), t.LastFed.Format("15:04")), "", 0, nil)
}

func (a *App) feedTamagotchi(foodIndex int) {
	if foodIndex < 0 || foodIndex >= len(availableFoods) {
		return
	}

	food := availableFoods[foodIndex]
	now := time.Now()

	a.stateMu.Lock()
	if a.currentTamagotchi == nil || !a.currentTamagotchi.IsAlive || a.currentTamagotchi.Sleeping || a.currentTamagotchi.Hunger <= fullHungerLimit {
		a.stateMu.Unlock()
		return
	}

	damage := overfeedingDamage(food, a.currentTamagotchi.Hunger)
	treatDamage := treatDamage(food, a.currentTamagotchi.Weight+food.WeightGain)
	damage += treatDamage
	if damage > 0 {
		a.currentTamagotchi.HealthyTicks = 0
		a.currentTamagotchi.Health = max(0, a.currentTamagotchi.Health-damage)
	}
	a.currentTamagotchi.Hunger = max(0, a.currentTamagotchi.Hunger-food.Nutrition)
	if a.currentTamagotchi.Hunger == 0 {
		a.currentTamagotchi.SatedTicks = a.satedTicksFromNowLocked()
	}
	a.currentTamagotchi.Happiness = min(moodCap(*a.currentTamagotchi), a.currentTamagotchi.Happiness+food.Happiness)
	a.currentTamagotchi.Energy = min(100, a.currentTamagotchi.Energy+food.Energy)
	a.currentTamagotchi.Weight += food.WeightGain
	a.currentTamagotchi.LastFed = now
	a.resetRecoveryIfNeededLocked()
	cause := "overfeeding"
	if treatDamage > damage-treatDamage {
		cause = "treats"
	}
	a.checkDeathLocked(cause)
	a.stateMu.Unlock()

	a.updateConfigFromState()
	a.addLocalizedEvent("FEED", "Fed %s! Hunger -%d, Happiness +%d, Health -%d", translatedArgument(food.Name), food.Nutrition, food.Happiness, damage)
}

func (a *App) feedPage() (title string, content tview.Primitive) {
	listFeed := a.viewsList["feed"]
	if listFeed == nil {
		listFeed = getList()
		a.viewsList["feed"] = listFeed
	}

	a.generateFeedList(listFeed)

	title = feedSection
	return title, tview.NewFlex().
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(listFeed, 0, 1, true), 0, 1, true)
}

const fullHungerLimit = 10
const overweightGrams = 70.0

func treatDamage(food Food, resultingWeight float64) int {
	if food.Treat && resultingWeight > overweightGrams {
		return 3
	}
	return 0
}

func overfeedingDamage(food Food, hunger int) int {
	excess := food.Nutrition - hunger
	if excess <= 0 {
		return 0
	}
	return max(5, excess/2)
}

// fullAfterMeal is how long a pet fed to Hunger 0 stays full, in normal-speed
// time (50%); the game clock scales it with the pace like everything else.
const fullAfterMeal = 10 * time.Minute

// boredomTicks is how many ticks pass per point of Happiness lost to boredom.
const boredomTicks = 5

// satedTicksFromNowLocked converts fullAfterMeal into the number of coming
// hunger ticks to skip, counted from now within the current tick, so the
// counter stays at 0 for at least fullAfterMeal whenever the meal happens.
func (a *App) satedTicksFromNowLocked() float64 {
	window := float64(fullAfterMeal) / float64(hungerDuration(50)/100)
	elapsed := 0.0
	if a.updateInterval > 0 {
		elapsed = float64(a.timeAccumulator) / float64(a.updateInterval)
	}
	return math.Max(0, window-(1-elapsed))
}
