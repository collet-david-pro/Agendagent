package base

import (
	"encoding/json"

	"agendagent/internal/metier"
)

// Activités installées au départ ; toutes se modifient dans les réglages.
var activitesDepart = []metier.Activite{
	{Nom: "Entretien des locaux", Court: "Entretien", Icone: "brush-cleaning", Comptee: true},
	{Nom: "Restauration", Court: "Restauration", Icone: "utensils", Genre: "restauration", Comptee: true},
	{Nom: "Accueil", Court: "Accueil", Icone: "concierge-bell", Comptee: true},
	{Nom: "Maintenance", Court: "Maintenance", Icone: "wrench", Comptee: true},
	{Nom: "Repas (non compté)", Court: "Repas", Icone: "coffee", Genre: "repas"},
	{Nom: "Autre établissement", Court: "Autre établissement", Icone: "map-pin", Genre: "exterieur"},
}

// Amorcer remplit une base neuve : première année, activités, types d'agents
// et pause. Aucune personne, aucun établissement.
func (b *Base) Amorcer(an metier.Annee) error {
	if _, err := b.CreerAnnee(an.Debut, an.Fin); err != nil {
		return err
	}
	for _, a := range activitesDepart {
		if err := b.SauverActivite(&a); err != nil {
			return err
		}
	}
	for _, t := range []metier.TypeAgent{{Nom: "Titulaire", Minutes: 1607 * 60}, {Nom: "Contractuel", Contrat: true, Minutes: 35 * 60, ParSem: true}} {
		if err := b.SauverType(&t, an.Debut); err != nil {
			return err
		}
	}
	if err := b.PoserPause(metier.Pause{Minutes: 20, Seuil: 360, Active: true}); err != nil {
		return err
	}
	return b.PoserParam("mise_en_place", "1")
}

// PoserPause règle la pause obligatoire.
func (b *Base) PoserPause(p metier.Pause) error {
	j, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return b.PoserParam("pause", string(j))
}
