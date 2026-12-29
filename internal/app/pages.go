package app

import (
	"errors"
	"fmt"
	"slices"
	"sort"

	"agendagent/internal/metier"
)

// BilanAgent est la ligne d'un agent dans la liste.
type BilanAgent struct {
	Agent    int64        `json:"agent"`
	Bilan    metier.Bilan `json:"bilan"`
	Secteurs []int64      `json:"secteurs"`
}

// Bilans calcule l'année de chaque agent.
func (a *App) Bilans(annee string, etab int64) ([]BilanAgent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	an := a.annee(d, annee)
	ref := a.reference(an)
	r := []BilanAgent{}
	for i := range d.Agents {
		x := &d.Agents[i]
		h := horairesAffiches(d, x.ID, an, ref)
		if etab != 0 && x.Etab != etab && !vientDans(x, h, etab) {
			continue
		}
		r = append(r, BilanAgent{x.ID, d.Bilan(x.ID, an, ref), secteursDe(h)})
	}
	return r, nil
}

func vientDans(x *metier.Agent, h *metier.Horaires, etab int64) bool {
	for _, l := range append(slices.Clone(h.Semaine), h.Perm) {
		for _, p := range l {
			if etabDe(p, x) == etab {
				return true
			}
		}
	}
	return false
}

func secteursDe(h *metier.Horaires) []int64 {
	r := []int64{}
	for _, l := range h.Semaine {
		for _, p := range l {
			for _, s := range p.Sect {
				if !slices.Contains(r, s) {
					r = append(r, s)
				}
			}
		}
	}
	return r
}

// horairesAffiches donne la semaine type à une date, ou la première de l'année.
func horairesAffiches(d *metier.Donnees, agent int64, an metier.Annee, x string) *metier.Horaires {
	if h := d.HorairesAu(agent, x); h != nil {
		return h
	}
	for _, h := range d.HorairesDe(agent) {
		if h.Debut <= an.Fin {
			return h
		}
	}
	return &metier.Horaires{Agent: agent, Semaine: make([][]metier.Plage, 7), Perm: []metier.Plage{}}
}

// Horaires est la semaine type d'un agent, telle qu'elle s'applique à une date.
type Horaires struct {
	Effet        string               `json:"effet"`   // date demandée : une modification s'applique à partir d'elle
	Version      string               `json:"version"` // début de la version affichée, vide si aucune
	Semaine      [][]metier.Plage     `json:"semaine"`
	Perm         []metier.Plage       `json:"perm"`
	Versions     []string             `json:"versions"` // celles qui servent dans l'année
	Depassements []metier.Depassement `json:"depassements"`
	Bilan        metier.Bilan         `json:"bilan"`
	Durees       []int                `json:"durees"`
	Pauses       []bool               `json:"pauses"` // jours avec pause obligatoire
}

// Horaires charge la semaine type. effet vide choisit la bonne date : le début
// de l'année pendant la mise en place, pour une année future ou pour un agent
// sans horaires ; sinon aujourd'hui.
func (a *App) Horaires(agent int64, annee, effet string) (*Horaires, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.horaires(agent, annee, effet)
}

func (a *App) horaires(agent int64, annee, effet string) (*Horaires, error) {
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	if d.Agent(agent) == nil {
		return nil, errors.New("agent introuvable")
	}
	an := a.annee(d, annee)
	ref := a.reference(an)
	if effet == "" || !an.Contient(effet) {
		effet = ref
		if a.base.Param("mise_en_place", "") == "1" || d.HorairesAu(agent, ref) == nil {
			effet = an.Debut
			// Pendant la mise en place, on complète la version déjà saisie.
			if h := d.HorairesAu(agent, ref); h != nil && h.Debut > an.Debut {
				effet = h.Debut
			}
		}
	}
	h := horairesAffiches(d, agent, an, effet)
	r := &Horaires{Effet: effet, Version: h.Debut, Semaine: make([][]metier.Plage, 7), Perm: vide(h.Perm), Versions: []string{}, Depassements: d.Depassements(d.Agent(agent), h), Bilan: d.Bilan(agent, an, ref), Durees: make([]int, 8), Pauses: make([]bool, 8)}
	for j := range 7 {
		r.Semaine[j] = []metier.Plage{}
		if j < len(h.Semaine) {
			r.Semaine[j] = vide(h.Semaine[j])
		}
		r.Durees[j], r.Pauses[j] = d.Compte(r.Semaine[j]), d.PauseDue(r.Semaine[j])
	}
	r.Durees[7], r.Pauses[7] = d.Compte(r.Perm), d.PauseDue(r.Perm)
	for _, v := range d.HorairesDe(agent) {
		if v.Debut <= an.Debut {
			r.Versions = []string{v.Debut}
		} else if v.Debut <= an.Fin {
			r.Versions = append(r.Versions, v.Debut)
		}
	}
	return r, nil
}

// AnneeAgent est une ligne de l'historique d'un agent.
type AnneeAgent struct {
	Annee Annee        `json:"annee"`
	Bilan metier.Bilan `json:"bilan"`
}

// Mouvement est une absence ou des heures en plus.
type Mouvement struct {
	Genre   string            `json:"genre"` // absence, plus
	Absence metier.Absence    `json:"absence"`
	Plus    metier.HeuresPlus `json:"plus"`
	Agent   int64             `json:"agent"`
	Date    string            `json:"date"`
	Minutes int               `json:"minutes"` // effet sur le compteur
	Total   int               `json:"total"`   // heures d'absence
	Avenir  bool              `json:"avenir"`
}

func mouvements(d *metier.Donnees, an metier.Annee, j string, garder func(int64) bool) []Mouvement {
	r := []Mouvement{}
	for _, b := range d.Absences {
		if !garder(b.Agent) || b.Fin < an.Debut || b.Debut > an.Fin {
			continue
		}
		m := Mouvement{Genre: "absence", Absence: b, Agent: b.Agent, Date: b.Debut, Total: d.MinutesAbsence(&b, an.Debut, an.Fin), Avenir: b.Debut > j}
		if b.Rattrapage {
			m.Minutes = -m.Total
		}
		r = append(r, m)
	}
	for _, p := range d.Plus {
		if garder(p.Agent) && an.Contient(p.Date) {
			r = append(r, Mouvement{Genre: "plus", Plus: p, Agent: p.Agent, Date: p.Date, Minutes: p.Comptees(), Avenir: p.Date > j})
		}
	}
	sort.SliceStable(r, func(i, k int) bool { return r[i].Date > r[k].Date })
	return r
}

// Fiche réunit ce que montre la page d'un agent.
type Fiche struct {
	Agent      Agent            `json:"agent"`
	Bilan      metier.Bilan     `json:"bilan"`
	Compteur   Compteur         `json:"compteur"`
	Contrats   []metier.Contrat `json:"contrats"`
	Horaires   Horaires         `json:"horaires"`
	Mouvements []Mouvement      `json:"mouvements"`
	Historique []AnneeAgent     `json:"historique"`
	Missions   []Mission        `json:"missions"`
}

// Fiche charge un agent pour une année.
func (a *App) Fiche(agent int64, annee string) (*Fiche, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	h, err := a.horaires(agent, annee, "")
	if err != nil {
		return nil, err
	}
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	an := a.annee(d, annee)
	j, _ := a.jour()
	f := &Fiche{Agent: a.vueAgent(d, d.Agent(agent), an), Bilan: h.Bilan, Horaires: *h, Contrats: []metier.Contrat{}, Historique: []AnneeAgent{}, Missions: []Mission{}}
	f.Compteur = Compteur{Agent: agent, Solde: h.Bilan.Solde, Avenir: h.Bilan.Avenir, Restants: h.Bilan.Restants}
	for _, c := range d.ContratsDe(agent) {
		f.Contrats = append(f.Contrats, *c)
	}
	f.Mouvements = mouvements(d, an, j, func(id int64) bool { return id == agent })
	docs, err := a.base.Documents()
	if err != nil {
		return nil, err
	}
	for i := range d.Missions {
		if m := &d.Missions[i]; m.Annee == an.Debut && slices.Contains(m.Agents, agent) {
			f.Missions = append(f.Missions, a.vueMission(d, m, docs))
		}
	}
	for _, x := range d.Annees {
		if x.Fin < j {
			if b := d.Bilan(agent, x, x.Fin); b.Prevu > 0 || b.Solde != 0 {
				f.Historique = append(f.Historique, AnneeAgent{a.vueAnnee(x), b})
			}
		}
	}
	return f, nil
}

// Absences donne les compteurs et les mouvements de l'année.
type Absences struct {
	Compteurs  []Compteur  `json:"compteurs"`
	Mouvements []Mouvement `json:"mouvements"`
	Fin        string      `json:"fin"`
	Jours      int         `json:"jours"`
}

// Absences charge la page des absences et rattrapages.
func (a *App) Absences(annee string, etab int64) (*Absences, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	an := a.annee(d, annee)
	j, _ := a.jour()
	r := &Absences{Compteurs: []Compteur{}, Fin: an.Fin, Jours: metier.Ecart(j, an.Fin)}
	garde := map[int64]bool{}
	for i := range d.Agents {
		x := &d.Agents[i]
		if (etab != 0 && x.Etab != etab) || !a.vueAgent(d, x, an).DansAnnee {
			continue
		}
		garde[x.ID] = true
		s, v := d.Compteur(x.ID, an, a.reference(an))
		r.Compteurs = append(r.Compteurs, Compteur{Agent: x.ID, Solde: s, Avenir: v})
	}
	r.Mouvements = mouvements(d, an, j, func(id int64) bool { return garde[id] })
	return r, nil
}

// ---------- calendriers ----------

// JourAgent est une case du calendrier annuel d'un agent.
type JourAgent struct {
	X          string          `json:"x"`
	Info       metier.InfoJour `json:"info"`
	Minutes    int             `json:"minutes"`
	Permanence bool            `json:"permanence"`
	Absence    string          `json:"absence"` // motif, vide si présent
	Perdues    int             `json:"perdues"` // minutes d'absence
	Modifie    bool            `json:"modifie"` // horaires particuliers ce jour-là
	EnPoste    bool            `json:"enPoste"`
}

// CalendrierAgent est l'année d'un agent.
type CalendrierAgent struct {
	Jours []JourAgent  `json:"jours"`
	Bilan metier.Bilan `json:"bilan"`
}

// CalendrierAgent charge l'année, jour par jour.
func (a *App) CalendrierAgent(agent int64, annee string) (*CalendrierAgent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	x := d.Agent(agent)
	if x == nil {
		return nil, errors.New("agent introuvable")
	}
	an := a.annee(d, annee)
	r := &CalendrierAgent{Jours: []JourAgent{}, Bilan: d.Bilan(agent, an, a.reference(an))}
	for _, j := range metier.Jours(an.Debut, an.Fin) {
		c := JourAgent{X: j, Info: d.TypeJour(x.Etab, j), EnPoste: d.EnPoste(agent, j)}
		_, c.Modifie = d.Exception(agent, j)
		for _, p := range d.PlagesJour(agent, j) {
			if d.Comptee(p) {
				c.Minutes += p.F - p.D
				c.Permanence = c.Permanence || d.TypeJour(etabDe(p, x), j).Type == metier.Permanence
			}
		}
		for _, b := range d.AbsencesLe(agent, j) {
			if n := d.MinutesAbsence(b, j, j); n > 0 {
				c.Absence = b.Type
				c.Perdues += n
			}
		}
		r.Jours = append(r.Jours, c)
	}
	return r, nil
}

// PlagesDuJour donne les horaires d'un agent un jour précis.
func (a *App) PlagesDuJour(agent int64, x string) (*Ligne, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil || !metier.DateValide(x) {
		return nil, err
	}
	l := &Ligne{Agent: agent, Plages: vide(d.PlagesJour(agent, x)), Absences: []Interruption{}}
	for _, b := range d.AbsencesLe(agent, x) {
		l.Absences = append(l.Absences, Interruption{b.H1, b.H2, b.Type, b.Rattrapage})
	}
	return l, nil
}

// JourEtab est une case du calendrier d'ouverture.
type JourEtab struct {
	X        string          `json:"x"`
	Info     metier.InfoJour `json:"info"`
	Ferie    string          `json:"ferie"` // nom de la fête, même si le jour est forcé
	Viennent []int64         `json:"viennent"`
}

// CalendrierEtab est l'année d'un établissement.
type CalendrierEtab struct {
	Etab        int64             `json:"etab"`
	Jours       []JourEtab        `json:"jours"`
	Ouverts     int               `json:"ouverts"`
	Permanences int               `json:"permanences"`
	Feries      int               `json:"feries"`
	Vacances    []metier.Vacances `json:"vacances"`
	SynchroLe   string            `json:"synchroLe"`
	Incomplet   bool              `json:"incomplet"` // fin de l'été pas encore publiée
}

// CalendrierEtab charge les jours d'ouverture d'une année.
func (a *App) CalendrierEtab(etab int64, annee string) (*CalendrierEtab, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	if etab == 0 && len(d.Etabs) > 0 {
		etab = d.Etabs[0].ID
	}
	e := d.Etab(etab)
	if e == nil {
		return nil, errors.New("créez d'abord un établissement")
	}
	an := a.annee(d, annee)
	r := &CalendrierEtab{Etab: etab, Jours: []JourEtab{}, Vacances: []metier.Vacances{}, SynchroLe: e.SynchroLe, Incomplet: a.base.Param(cleIncomplet(etab), "") == an.Debut}
	for _, x := range metier.Jours(an.Debut, an.Fin) {
		c := JourEtab{X: x, Info: d.TypeJour(etab, x), Ferie: d.NomFerie(etab, x), Viennent: vide(d.Viennent(etab, x))}
		switch c.Info.Type {
		case metier.Ouvert:
			r.Ouverts++
		case metier.Permanence:
			r.Permanences++
		case metier.Ferie:
			r.Feries++
		}
		r.Jours = append(r.Jours, c)
	}
	for _, v := range d.Vacances {
		if v.Etab == etab && v.Fin >= an.Debut && v.Debut <= an.Fin {
			r.Vacances = append(r.Vacances, v)
		}
	}
	return r, nil
}

// ---------- mise en place et année suivante ----------

func pluriel(n int, un, des string) string {
	if n < 2 {
		return fmt.Sprintf("%d %s", n, un)
	}
	return fmt.Sprintf("%d %s", n, des)
}

func etat(fait, total int) string {
	switch {
	case total > 0 && fait >= total:
		return "fait"
	case fait > 0:
		return "partiel"
	}
	return "afaire"
}

func (a *App) etapesDepart(d *metier.Donnees) []Etape {
	an := a.annee(d, "")
	agents, avec, vacs, perms := 0, 0, 0, 0
	for i := range d.Agents {
		if x := &d.Agents[i]; !x.Archive {
			agents++
			if len(d.HorairesDe(x.ID)) > 0 {
				avec++
			}
		}
	}
	for i := range d.Etabs {
		if aVacances(d, d.Etabs[i].ID, an) {
			vacs++
		}
		for _, x := range metier.Jours(an.Debut, an.Fin) {
			if d.TypeJour(d.Etabs[i].ID, x).Type == metier.Permanence {
				perms++
			}
		}
	}
	secteurs := len(d.SecteursAnnee(an))
	r := []Etape{
		{"Établissement", "Nom, adresse, académie, horaires d'ouverture", "param:etab", etat(len(d.Etabs), len(d.Etabs))},
		{"Calendrier", "Vacances et jours fériés, téléchargés automatiquement", "cal:etab", etat(vacs, len(d.Etabs))},
		{"Heures d'un 100 %", "Volume des titulaires, des contractuels et des autres types", "param:heures", "fait"},
		{"Salles et secteurs", pluriel(secteurs, "secteur créé", "secteurs créés"), "secteurs", etat(secteurs, max(1, secteurs))},
		{"Agents", pluriel(agents, "agent saisi", "agents saisis"), "agents", etat(agents, max(1, agents))},
		{"Semaines types", fmt.Sprintf("%d sur %s", avec, pluriel(agents, "agent", "agents")), "edt", etat(avec, agents)},
		{"Permanences", pluriel(perms, "journée choisie", "journées choisies"), "cal:etab", etat(perms, max(1, perms))},
	}
	if len(d.Etabs) == 0 {
		r[0].Etat = "afaire"
	}
	return r
}

func (a *App) etapesAnnee(d *metier.Donnees, an metier.Annee) []Etape {
	titulaires, contrats, prets, perms, vacs := 0, 0, 0, 0, 0
	incomplet := false
	for i := range d.Agents {
		v := a.vueAgent(d, &d.Agents[i], an)
		if v.Archive || !v.DansAnnee {
			continue
		}
		if v.SousContrat {
			contrats++
		} else {
			titulaires++
		}
		for _, h := range d.HorairesDe(v.ID) {
			if an.Contient(h.Debut) {
				prets++
				break
			}
		}
	}
	for i := range d.Etabs {
		e := d.Etabs[i].ID
		if aVacances(d, e, an) {
			vacs++
		}
		incomplet = incomplet || a.base.Param(cleIncomplet(e), "") == an.Debut
		for _, x := range metier.Jours(an.Debut, an.Fin) {
			if d.TypeJour(e, x).Type == metier.Permanence {
				perms++
			}
		}
	}
	sect := 0
	for _, s := range d.Secteurs {
		if s.Annee == an.Debut {
			sect++
		}
	}
	cal := Etape{"Calendrier " + an.Libelle(), "Vacances et jours fériés téléchargés.", "cal:etab", etat(vacs, len(d.Etabs))}
	if vacs < len(d.Etabs) {
		cal.Detail = "Jours fériés calculés. Les vacances ne sont pas encore publiées ou téléchargées."
	} else if incomplet {
		cal.Etat, cal.Detail = "partiel", "Vacances téléchargées. La fin de l'été n'est pas encore publiée : elle est mise au 31 août, à vérifier."
	}
	secteurs := Etape{"Secteurs et salles", "Repris à l'identique, modifiables sans toucher à cette année.", "secteurs", "fait"}
	if sect > 0 {
		secteurs.Detail = pluriel(sect, "secteur modifié", "secteurs modifiés") + " pour cette année-là, les autres sont repris."
	}
	n := titulaires + contrats
	return []Etape{
		cal,
		{"Agents", fmt.Sprintf("%s. %s : un contrat n'est jamais repris, il se saisit.", pluriel(titulaires, "agent repris", "agents repris"), pluriel(contrats, "contractuel avec un contrat", "contractuels avec un contrat")), "agents", etat(n, max(1, n))},
		secteurs,
		{"Semaines types", fmt.Sprintf("Préremplies avec les dernières saisies. %d sur %d déjà revues.", prets, n), "edt", etat(prets, n)},
		{"Permanences", pluriel(perms, "journée choisie.", "journées choisies."), "cal:etab", etat(perms, max(1, perms))},
		{"Heures", "Volumes repris des paramètres, modifiables pour cette année-là.", "param:heures", "fait"},
	}
}

// Preparation suit la préparation de l'année suivante.
type Preparation struct {
	Annee  Annee   `json:"annee"`
	Jours  int     `json:"jours"` // avant la bascule
	Etapes []Etape `json:"etapes"`
}

// Preparation décrit l'année qui suit l'année en cours.
func (a *App) Preparation() (*Preparation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	j, _ := a.jour()
	an, ok := d.AnneeDe(metier.Plus(a.annee(d, "").Fin, 1))
	if !ok {
		return nil, errors.New("l'année suivante n'existe pas encore")
	}
	return &Preparation{a.vueAnnee(an), metier.Ecart(j, an.Debut), a.etapesAnnee(d, an)}, nil
}
