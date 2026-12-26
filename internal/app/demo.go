package app

import (
	"errors"
	"os"
	"path/filepath"

	"agendagent/internal/base"
	"agendagent/internal/coffre"
	"agendagent/internal/demo"
	"agendagent/internal/metier"
	"agendagent/internal/pdf"
)

// Le mode démonstration ouvre une base inventée, dans un dossier temporaire
// effacé en sortant. Les vraies données ne sont ni ouvertes ni touchées.
type modeDemo struct {
	dossier string
	jour    string
}

const demoMinute = demo.Minute

// OuvrirDemo quitte l'écran du mot de passe pour la démonstration.
func (a *App) OuvrirDemo() (Etat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base != nil {
		return a.etat(), errors.New("verrouillez d'abord vos données")
	}
	d, err := os.MkdirTemp("", "agendagent-demo-")
	if err != nil {
		return a.etat(), err
	}
	a.demo = &modeDemo{d, demo.Jour}
	_, k, _, err := coffre.Creer(coffre.NouveauCode())
	if err == nil {
		a.cles = k
		a.base, err = base.Ouvrir(filepath.Join(d, base.NomFichier), k.Base)
	}
	if err == nil {
		err = demo.Remplir(a.base)
	}
	if err == nil {
		err = a.suivreAnnees()
	}
	if err == nil {
		err = a.documentsDemo()
	}
	if err != nil {
		a.quitterDemo()
		return a.etat(), err
	}
	return a.etat(), nil
}

// documentsDemo range deux contrats et trois ordres de mission inventés.
func (a *App) documentsDemo() error {
	d, err := a.donnees()
	if err != nil {
		return err
	}
	for i := range d.Contrats {
		c := &d.Contrats[i]
		g := d.Agent(c.Agent)
		p, err := pdf.Simple(a.contextePDF(d, a.annee(d, ""), g.Etab, false), "Contrat de travail", "Document de démonstration", []string{
			"Agent : " + g.NomComplet(), "Du " + metier.DateLongue(c.Debut) + " au " + metier.DateLongue(c.Fin) + ".",
			metier.Duree(c.Semaine) + " par semaine, " + metier.Duree(c.Vacances) + " pendant les vacances.", "Personne et contrat fictifs."})
		if err != nil {
			return err
		}
		if err := a.ranger(p, &base.Document{Genre: "contrat", Nom: "Contrat " + g.NomComplet() + ".pdf", Agent: g.ID, AjouteLe: c.Debut}); err != nil {
			return err
		}
	}
	for i := range d.Missions {
		m := &d.Missions[i]
		if m.Numero != 1 && m.Numero != 2 && m.Numero != 4 {
			continue
		}
		if err := a.rangerOrdre(d, m); err != nil {
			return err
		}
		if m.Numero == 2 {
			continue
		}
		p, err := a.ordre(d, m, m.Signataire, false)
		if err == nil {
			err = a.ranger(p, &base.Document{Genre: "mission", Nom: nomOrdre(m, true), Mission: m.ID, Signe: true, AjouteLe: m.Debut})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// DateDemo change la date simulée : « hiver » ou « juin ». En juin, les
// missions de l'hiver sont terminées.
func (a *App) DateDemo(quand string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.demo == nil {
		return errors.New("la démonstration n'est pas ouverte")
	}
	d, err := a.donnees()
	if err != nil {
		return err
	}
	a.demo.jour = demo.Jour
	etats := map[int]string{2: metier.EnCours, 3: metier.EnCours, 5: metier.AFaire}
	if quand == "juin" {
		a.demo.jour = demo.Juin
		etats = map[int]string{2: metier.Realisee, 3: metier.Realisee, 5: metier.Realisee}
	}
	for _, m := range d.Missions {
		if e := etats[m.Numero]; e != "" && m.Annee == demo.An.Debut {
			if err := a.base.PoserEtatMission(m.ID, e, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) quitterDemo() {
	if a.demo == nil {
		return
	}
	a.fermer()
	_ = os.RemoveAll(a.demo.dossier) // dossier temporaire créé par OuvrirDemo
	a.demo = nil
}
