package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"agendagent/internal/calendrier"
	"agendagent/internal/metier"
)

const fraicheur = 30 // jours avant de relire les sources

func cleIncomplet(etab int64) string { return "ete_incomplet_" + strconv.FormatInt(etab, 10) }

// periode couvre l'année en cours et les suivantes : le passé ne bouge plus.
func (a *App) periode(d *metier.Donnees) (string, string) {
	an := a.annee(d, "")
	return an.Debut, d.Annees[len(d.Annees)-1].Fin
}

// poserFeries calcule les jours fériés de chaque établissement, sans réseau.
func (a *App) poserFeries(d *metier.Donnees) error {
	du, au := a.periode(d)
	for _, e := range d.Etabs {
		if err := a.base.RemplacerCalendrier(e.ID, du, au, nil, calendrier.Feries(e.ZoneFeries, du, au), ""); err != nil {
			return err
		}
	}
	return nil
}

// Synchroniser télécharge les vacances et les jours fériés. forcer relit même
// un calendrier récent. Les corrections faites à la main restent.
func (a *App) Synchroniser(forcer bool) (string, error) {
	a.mu.Lock()
	d, err := a.donnees()
	if err != nil {
		a.mu.Unlock()
		return "", err
	}
	if a.demo != nil && !forcer {
		a.mu.Unlock()
		return "", nil
	}
	j, _ := a.jour()
	b := a.base
	du, au := a.periode(d)
	var l []metier.Etablissement
	for _, e := range d.Etabs {
		if e.Academie == "" {
			continue
		}
		ancien := e.SynchroLe == "" || metier.Ecart(e.SynchroLe, j) > fraicheur || !aVacances(d, e.ID, d.Annees[len(d.Annees)-1])
		if forcer || (ancien && e.SynchroLe != j) {
			l = append(l, e)
		}
	}
	a.mu.Unlock()
	if len(l) == 0 {
		if forcer {
			return "", errors.New("indiquez d'abord l'académie de l'établissement, dans les paramètres")
		}
		return "", nil
	}

	// Le réseau peut être lent : l'application reste utilisable pendant ce temps.
	ctx, fin := context.WithTimeout(context.Background(), 25*time.Second)
	defer fin()
	recus := map[int64]*calendrier.Resultat{}
	for _, e := range l {
		r, err := calendrier.Telecharger(ctx, e.Academie, e.ZoneFeries, du, au)
		if err != nil {
			return "", fmt.Errorf("%w. Les jours fériés sont calculés sur ce poste, et les vacances peuvent se saisir à la main", err)
		}
		recus[e.ID] = r
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil || a.base != b {
		return "", nil // verrouillé entre-temps
	}
	for _, e := range l {
		r := recus[e.ID]
		if err := a.base.RemplacerCalendrier(e.ID, du, au, r.Vacances, r.Feries, j); err != nil {
			return "", err
		}
		incomplet := ""
		if r.Incomplet {
			if an, ok := d.AnneeDe(r.Vacances[len(r.Vacances)-1].Debut); ok {
				incomplet = an.Debut
			}
		}
		if err := a.base.PoserParam(cleIncomplet(e.ID), incomplet); err != nil {
			return "", err
		}
	}
	return "Calendrier à jour. Vos corrections sont conservées.", nil
}
