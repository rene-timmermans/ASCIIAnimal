package app

import (
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// A full pet cannot be force-fed. Retrying once it is hungry starts a new meal.
func (a *App) foodRefusalInput(event *tcell.EventKey, now time.Time) *tcell.EventKey {
	if event.Key() == tcell.KeyEnter || event.Rune() == ' ' {
		a.returnToStatus()
	} else {
		a.renderActivity(now)
	}
	return nil
}

func (a *App) foodRefusalView(pet Tamagotchi, now time.Time) (title, body, hint, sprite string) {
	title = "[red]" + a.tr("No!") + "[-]"
	body = a.tr("I'm full! Feeding is blocked until Hunger is above 10%.")
	hint = a.tr("Enter / Esc: Status • Ctrl+C: quit")
	sprite = renderActionSprite(pet, "refuse", a.activity.index, now.Sub(a.activity.started))
	rows := strings.Split(sprite, "\n")
	for len(rows) > 0 && strings.TrimSpace(rows[len(rows)-1]) == "" {
		rows = rows[:len(rows)-1]
	}
	sprite = strings.Join(rows, "\n")
	return
}
