package app

import (
	"fmt"
	"time"

	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

// Lives are identified by their birth instant, not their randomly chosen name.
// This also imports an already dead pet from an older save exactly once.
func (a *App) archivePetLocked() {
	t := a.currentTamagotchi
	if t == nil || t.IsAlive {
		return
	}
	for _, m := range a.memorials {
		if m.Born.Equal(t.Created) && m.Name == t.Name {
			return
		}
	}
	a.memorials = append(a.memorials, config.Memorial{
		Name: t.Name, Species: t.Species, Stage: t.Stage, AgeTicks: t.AgeTicks,
		Born: t.Created, Died: t.Died, Cause: t.DeathCause,
	})
}

func (a *App) generateGraveyardList(list *tview.List) {
	defer preserveSelection(list)()
	list.Clear()
	list.AddItem(a.tr("=== GRAVEYARD ==="), "", 0, nil)
	a.stateMu.RLock()
	memorials := append([]config.Memorial(nil), a.memorials...)
	a.stateMu.RUnlock()
	if len(memorials) == 0 {
		list.AddItem(a.tr("No departed pets. Take good care of your companion."), "", 0, nil)
		return
	}
	for i := len(memorials) - 1; i >= 0; i-- {
		m := memorials[i]
		list.AddItem("", "", 0, nil)
		list.AddItem("† "+m.Name+" — "+a.tr(speciesLabel(Tamagotchi{Species: m.Species, Stage: m.Stage}))+" — "+a.tr(m.Stage), "", 0, nil)
		list.AddItem(fmt.Sprintf(a.tr("Age: %d days"), m.AgeTicks/ageTicksPerDay), "", 0, nil)
		born, died := a.tr("Unknown"), a.tr("Unknown")
		if !m.Born.IsZero() {
			born = m.Born.Format(time.DateTime)
		}
		if !m.Died.IsZero() {
			died = m.Died.Format(time.DateTime)
		}
		list.AddItem(fmt.Sprintf(a.tr("Born: %s | Died: %s"), born, died), "", 0, nil)
		cause := a.tr("Unknown")
		if key, ok := deathCauseLabels[m.Cause]; ok {
			cause = a.tr(key)
		}
		list.AddItem(fmt.Sprintf(a.tr("Cause: %s"), cause), "", 0, nil)
	}
}

func (a *App) graveyardPage() (string, tview.Primitive) {
	list := getList()
	a.viewsList["graveyard"] = list
	a.generateGraveyardList(list)
	return graveyardSection, list
}
