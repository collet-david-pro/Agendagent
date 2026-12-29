package metier

import (
	"slices"
	"sort"
	"strings"
)

type cleJour struct {
	id   int64
	date string
}

// Donnees est un instantané de la base, en lecture seule.
type Donnees struct {
	Annees      []Annee
	Etabs       []Etablissement
	Activites   []Activite
	Types       []TypeAgent
	Volumes     []Volume
	Agents      []Agent
	Situations  []Situation
	Contrats    []Contrat
	Horaires    []Horaires
	Secteurs    []Secteur // toutes les versions
	Vacances    []Vacances
	Absences    []Absence
	Plus        []HeuresPlus
	Missions    []Mission
	Pause       Pause
	exceptions  map[cleJour][]Plage
	corriges    map[cleJour]string
	feries      map[cleJour]string
	permanences map[cleJour][]int64

	etabs     map[int64]*Etablissement
	activites map[int64]*Activite
	agents    map[int64]*Agent
	types     map[int64]*TypeAgent
	horaires  map[int64][]*Horaires
	contrats  map[int64][]*Contrat
	absences  map[int64][]*Absence
	plus      map[int64][]*HeuresPlus
	situ      map[int64][]*Situation
}

// PoserException remplace les horaires d'un agent pour un jour précis.
func (d *Donnees) PoserException(agent int64, x string, l []Plage) {
	poser(&d.exceptions, cleJour{agent, x}, l)
}

// PoserCorrection impose le type d'une journée d'un établissement.
func (d *Donnees) PoserCorrection(etab int64, x, genre string) {
	poser(&d.corriges, cleJour{etab, x}, genre)
}

// PoserFerie déclare un jour férié.
func (d *Donnees) PoserFerie(etab int64, x, nom string) { poser(&d.feries, cleJour{etab, x}, nom) }

// PoserPermanence dit qu'un agent vient à une permanence.
func (d *Donnees) PoserPermanence(etab int64, x string, agent int64) {
	c := cleJour{etab, x}
	poser(&d.permanences, c, append(d.permanences[c], agent))
}

func poser[V any](m *map[cleJour]V, c cleJour, v V) {
	if *m == nil {
		*m = map[cleJour]V{}
	}
	(*m)[c] = v
}

// Indexer prépare les recherches rapides. À appeler après le chargement.
func (d *Donnees) Indexer() {
	d.etabs, d.activites, d.agents, d.types = par(d.Etabs, func(e *Etablissement) int64 { return e.ID }), par(d.Activites, func(a *Activite) int64 { return a.ID }), par(d.Agents, func(a *Agent) int64 { return a.ID }), par(d.Types, func(t *TypeAgent) int64 { return t.ID })
	sort.SliceStable(d.Annees, func(i, j int) bool { return d.Annees[i].Debut < d.Annees[j].Debut })
	sort.SliceStable(d.Volumes, func(i, j int) bool { return d.Volumes[i].Annee < d.Volumes[j].Annee })
	sort.SliceStable(d.Secteurs, func(i, j int) bool { return d.Secteurs[i].Annee < d.Secteurs[j].Annee })
	sort.SliceStable(d.Horaires, func(i, j int) bool { return d.Horaires[i].Debut < d.Horaires[j].Debut })
	sort.SliceStable(d.Situations, func(i, j int) bool { return d.Situations[i].Annee < d.Situations[j].Annee })
	sort.SliceStable(d.Contrats, func(i, j int) bool { return d.Contrats[i].Debut < d.Contrats[j].Debut })
	sort.SliceStable(d.Absences, func(i, j int) bool { return d.Absences[i].Debut < d.Absences[j].Debut })
	sort.SliceStable(d.Plus, func(i, j int) bool { return d.Plus[i].Date < d.Plus[j].Date })
	d.horaires = grouper(d.Horaires, func(h *Horaires) int64 { return h.Agent })
	d.contrats = grouper(d.Contrats, func(c *Contrat) int64 { return c.Agent })
	d.absences = grouper(d.Absences, func(b *Absence) int64 { return b.Agent })
	d.plus = grouper(d.Plus, func(p *HeuresPlus) int64 { return p.Agent })
	d.situ = grouper(d.Situations, func(s *Situation) int64 { return s.Agent })
}

func par[T any](l []T, id func(*T) int64) map[int64]*T {
	m := make(map[int64]*T, len(l))
	for i := range l {
		m[id(&l[i])] = &l[i]
	}
	return m
}

func grouper[T any](l []T, id func(*T) int64) map[int64][]*T {
	m := map[int64][]*T{}
	for i := range l {
		m[id(&l[i])] = append(m[id(&l[i])], &l[i])
	}
	return m
}

// Accès par identifiant ; nil si l'élément n'existe pas.
func (d *Donnees) Etab(id int64) *Etablissement  { return d.etabs[id] }
func (d *Donnees) Activite(id int64) *Activite   { return d.activites[id] }
func (d *Donnees) Agent(id int64) *Agent         { return d.agents[id] }
func (d *Donnees) TypeAgent(id int64) *TypeAgent { return d.types[id] }

// ContratsDe, AbsencesDe, PlusDe et HorairesDe listent dans l'ordre des dates.
func (d *Donnees) ContratsDe(agent int64) []*Contrat  { return d.contrats[agent] }
func (d *Donnees) AbsencesDe(agent int64) []*Absence  { return d.absences[agent] }
func (d *Donnees) PlusDe(agent int64) []*HeuresPlus   { return d.plus[agent] }
func (d *Donnees) HorairesDe(agent int64) []*Horaires { return d.horaires[agent] }
func (d *Donnees) Viennent(etab int64, x string) []int64 {
	return d.permanences[cleJour{etab, x}]
}

// AnneeDe donne l'année qui contient une date.
func (d *Donnees) AnneeDe(x string) (Annee, bool) {
	for _, a := range d.Annees {
		if a.Contient(x) {
			return a, true
		}
	}
	return Annee{}, false
}

// Comptee dit si une plage compte dans les heures (ni repas, ni extérieur).
func (d *Donnees) Comptee(p Plage) bool {
	a := d.activites[p.Act]
	return a == nil || a.Comptee
}

// Compte additionne les heures comptées d'une liste de plages.
func (d *Donnees) Compte(l []Plage) int {
	n := 0
	for _, p := range l {
		if d.Comptee(p) {
			n += p.F - p.D
		}
	}
	return n
}

// InfoJour décrit une journée d'un établissement.
type InfoJour struct {
	Type    string `json:"type"`    // Ouvert, Permanence, Ferme ou Ferie
	Nom     string `json:"nom"`     // fête ou vacances
	Corrige bool   `json:"corrige"` // imposé à la main
	Hebdo   bool   `json:"hebdo"`   // fermé seulement parce que c'est un jour de repos habituel
}

// TypeJour applique, dans l'ordre : la correction à la main, le jour férié, les
// vacances, puis les jours d'ouverture de la semaine.
func (d *Donnees) TypeJour(etab int64, x string) InfoJour {
	c := cleJour{etab, x}
	fete, ferie := d.feries[c]
	nom := fete
	if !ferie {
		for i := range d.Vacances {
			if v := &d.Vacances[i]; v.Etab == etab && x >= v.Debut && x <= v.Fin {
				nom = v.Nom
				break
			}
		}
	}
	if t := d.corriges[c]; t != "" {
		return InfoJour{Type: t, Nom: nom, Corrige: true}
	}
	if ferie {
		return InfoJour{Type: Ferie, Nom: fete}
	}
	if nom != "" {
		return InfoJour{Type: Ferme, Nom: nom}
	}
	if e := d.etabs[etab]; e != nil && len(e.Jours) == 7 && !e.Jours[JourSemaine(x)].Ouvert {
		return InfoJour{Type: Ferme, Hebdo: true}
	}
	return InfoJour{Type: Ouvert}
}

// EnVacances dit si la date tombe dans une période de vacances.
func (d *Donnees) EnVacances(etab int64, x string) bool {
	for i := range d.Vacances {
		if v := &d.Vacances[i]; v.Etab == etab && x >= v.Debut && x <= v.Fin {
			return true
		}
	}
	return false
}

// EstFerie dit si la date est un jour férié non forcé en journée travaillée.
func (d *Donnees) EstFerie(etab int64, x string) bool {
	return d.TypeJour(etab, x).Type == Ferie
}

// Situation donne le statut d'un agent pour une année : la dernière saisie qui
// ne dépasse pas la fin de cette année.
func (d *Donnees) Situation(agent int64, an Annee) Situation {
	r := Situation{Agent: agent, Quotite: 100}
	for i, s := range d.situ[agent] {
		if i == 0 || s.Annee <= an.Fin {
			r = *s
		}
	}
	return r
}

// VolumeType donne le volume d'un 100 % pour une année.
func (d *Donnees) VolumeType(typ int64, an Annee) Volume {
	r, vu := Volume{Type: typ}, false
	for _, v := range d.Volumes {
		if v.Type == typ && (!vu || v.Annee <= an.Fin) {
			r, vu = v, true
		}
	}
	return r
}

// SecteursAnnee donne les secteurs tels que définis pour une année.
func (d *Donnees) SecteursAnnee(an Annee) []Secteur {
	m := map[int64]Secteur{}
	for _, s := range d.Secteurs {
		if s.Annee <= an.Fin {
			m[s.ID] = s
		}
	}
	l := make([]Secteur, 0, len(m))
	for _, s := range m {
		if s.Actif {
			l = append(l, s)
		}
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].Etab != l[j].Etab {
			return l[i].Etab < l[j].Etab
		}
		if l[i].Code != l[j].Code {
			return l[i].Code < l[j].Code
		}
		return l[i].ID < l[j].ID
	})
	return l
}

// SousContrat dit si l'agent est de ceux qui ne travaillent que sous contrat.
func (d *Donnees) SousContrat(agent int64, an Annee) bool {
	t := d.types[d.Situation(agent, an).Type]
	return t != nil && t.Contrat
}

// ContratAu donne le contrat en cours à une date.
func (d *Donnees) ContratAu(agent int64, x string) *Contrat {
	for _, c := range d.contrats[agent] {
		if x >= c.Debut && x <= c.Fin {
			return c
		}
	}
	return nil
}

// EnPoste dit si l'agent fait partie de l'équipe à une date : arrivé, pas
// encore parti, et sous contrat s'il est contractuel.
func (d *Donnees) EnPoste(agent int64, x string) bool {
	a := d.agents[agent]
	if a == nil || (a.Arrivee != "" && x < a.Arrivee) || (a.Depart != "" && x > a.Depart) {
		return false
	}
	an, ok := d.AnneeDe(x)
	if !ok || !d.SousContrat(agent, an) {
		return ok
	}
	return d.ContratAu(agent, x) != nil
}

// HorairesAu donne la semaine type en vigueur à une date.
func (d *Donnees) HorairesAu(agent int64, x string) *Horaires {
	var r *Horaires
	for _, h := range d.horaires[agent] {
		if h.Debut <= x {
			r = h
		}
	}
	return r
}

// Exception donne les horaires particuliers d'un jour, s'il y en a.
func (d *Donnees) Exception(agent int64, x string) ([]Plage, bool) {
	l, ok := d.exceptions[cleJour{agent, x}]
	return l, ok
}

// PlagesJour donne les plages prévues d'un agent un jour donné, d'après sa
// semaine type, le calendrier et les permanences. Les absences n'y changent
// rien : elles se lisent à part.
func (d *Donnees) PlagesJour(agent int64, x string) []Plage {
	if !d.EnPoste(agent, x) {
		return nil
	}
	if l, ok := d.Exception(agent, x); ok {
		return l
	}
	h := d.HorairesAu(agent, x)
	if h == nil {
		return nil
	}
	a := d.agents[agent]
	etab := func(p Plage) int64 {
		if p.Etab == 0 {
			return a.Etab
		}
		return p.Etab
	}
	var r []Plage
	if j := JourSemaine(x); j < len(h.Semaine) {
		for _, p := range h.Semaine[j] {
			if t := d.TypeJour(etab(p), x); t.Type == Ouvert || t.Hebdo {
				r = append(r, p)
			}
		}
	}
	for _, p := range h.Perm {
		if e := etab(p); d.TypeJour(e, x).Type == Permanence && slices.Contains(d.permanences[cleJour{e, x}], agent) {
			r = append(r, p)
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].D < r[j].D })
	return r
}

// PlagesVisibles ajoute aux plages du jour la fin de nuit commencée la veille
// (heures négatives avant minuit).
func (d *Donnees) PlagesVisibles(agent int64, x string) []Plage {
	var r []Plage
	for _, p := range d.PlagesJour(agent, Plus(x, -1)) {
		if p.F > 1440 {
			p.D, p.F = p.D-1440, p.F-1440
			r = append(r, p)
		}
	}
	return append(r, d.PlagesJour(agent, x)...)
}

// Prevu additionne les heures prévues d'un jour.
func (d *Donnees) Prevu(agent int64, x string) int { return d.Compte(d.PlagesJour(agent, x)) }

// AbsencesLe liste les absences d'un agent à une date.
func (d *Donnees) AbsencesLe(agent int64, x string) []*Absence {
	var r []*Absence
	for _, b := range d.absences[agent] {
		if x >= b.Debut && x <= b.Fin {
			r = append(r, b)
		}
	}
	return r
}

func chevauche(d1, f1, d2, f2 int) int { return max(0, min(f1, f2)-max(d1, d2)) }

// MinutesAbsence compte les heures prévues qu'une absence fait perdre, de du à
// au. Seules les heures inscrites à l'emploi du temps comptent.
func (d *Donnees) MinutesAbsence(b *Absence, du, au string) int {
	n := 0
	for _, x := range Jours(max(b.Debut, du), min(b.Fin, au)) {
		for _, p := range d.PlagesJour(b.Agent, x) {
			if !d.Comptee(p) {
				continue
			}
			if b.Partielle() {
				n += chevauche(p.D, p.F, b.H1, b.H2)
			} else {
				n += p.F - p.D
			}
		}
	}
	return n
}

// Compteur donne le solde d'un agent dans une année. Positif : l'établissement
// lui doit des heures. solde s'arrête à « au » ; avenir est ce qui est déjà
// saisi pour la suite de l'année (récupérations prévues, par exemple).
func (d *Donnees) Compteur(agent int64, an Annee, au string) (solde, avenir int) {
	au = min(au, an.Fin)
	for _, p := range d.plus[agent] {
		if !an.Contient(p.Date) {
			continue
		}
		if p.Date <= au {
			solde += p.Comptees()
		} else {
			avenir += p.Comptees()
		}
	}
	for _, b := range d.absences[agent] {
		if !b.Rattrapage || b.Fin < an.Debut || b.Debut > an.Fin {
			continue
		}
		if au >= an.Debut {
			solde -= d.MinutesAbsence(b, an.Debut, au)
		}
		avenir -= d.MinutesAbsence(b, max(an.Debut, Plus(au, 1)), an.Fin)
	}
	return solde, avenir
}

// Bilan résume l'année d'un agent.
type Bilan struct {
	Prevu        int  `json:"prevu"`        // toute l'année
	Fait         int  `json:"fait"`         // jusqu'à la date, compteur compris
	Jours        int  `json:"jours"`        // journées classiques
	Permanences  int  `json:"permanences"`  // journées de permanence
	Restants     int  `json:"restants"`     // jours travaillés après la date
	Du           int  `json:"du"`           // volume à faire
	ADu          bool `json:"aDu"`          // un volume est défini
	Manuel       bool `json:"manuel"`       // volume saisi à la main
	SousContrat  bool `json:"sousContrat"`  // volume calculé sur ses contrats
	Semaine      int  `json:"semaine"`      // semaine type en vigueur
	Permanence   int  `json:"permanence"`   // une journée de permanence
	Solde        int  `json:"solde"`        // compteur à la date
	Avenir       int  `json:"avenir"`       // mouvements déjà saisis pour la suite
	ContratHebdo int  `json:"contratHebdo"` // heures au contrat, par semaine
	ContratVac   int  `json:"contratVac"`   // pendant les vacances
}

// Bilan calcule l'année d'un agent, arrêtée à une date.
func (d *Donnees) Bilan(agent int64, an Annee, au string) Bilan {
	var r Bilan
	for _, x := range Jours(an.Debut, an.Fin) {
		m := d.Prevu(agent, x)
		if m == 0 {
			continue
		}
		r.Prevu += m
		if d.jourPermanence(agent, x) {
			r.Permanences++
		} else {
			r.Jours++
		}
		if x <= au {
			r.Fait += m
		} else {
			r.Restants++
		}
	}
	r.Solde, r.Avenir = d.Compteur(agent, an, au)
	r.Fait += r.Solde
	r.Du, r.ADu = d.VolumeAgent(agent, an)
	s := d.Situation(agent, an)
	r.Manuel, r.SousContrat = s.AManuel, d.SousContrat(agent, an)
	ref := min(max(au, an.Debut), an.Fin)
	h := d.HorairesAu(agent, ref)
	if h == nil && len(d.horaires[agent]) > 0 && d.horaires[agent][0].Debut <= an.Fin {
		h = d.horaires[agent][0]
	}
	if h != nil {
		for _, j := range h.Semaine {
			r.Semaine += d.Compte(j)
		}
		r.Permanence = d.Compte(h.Perm)
	}
	if r.SousContrat {
		if c := d.contratUtile(agent, an, ref); c != nil {
			r.ContratHebdo, r.ContratVac = c.Semaine, c.Vacances
		}
	}
	return r
}

// contratUtile choisit le contrat à afficher : celui en cours, sinon le
// prochain, sinon le dernier de l'année.
func (d *Donnees) contratUtile(agent int64, an Annee, x string) *Contrat {
	var r *Contrat
	for _, c := range d.contrats[agent] {
		if c.Fin < an.Debut || c.Debut > an.Fin {
			continue
		}
		r = c
		if c.Fin >= x {
			break
		}
	}
	return r
}

// ContratUtile est la version publique de contratUtile.
func (d *Donnees) ContratUtile(agent int64, an Annee, x string) *Contrat {
	return d.contratUtile(agent, an, x)
}

func (d *Donnees) jourPermanence(agent int64, x string) bool {
	a := d.agents[agent]
	for _, p := range d.PlagesJour(agent, x) {
		e := p.Etab
		if e == 0 {
			e = a.Etab
		}
		if d.Comptee(p) && d.TypeJour(e, x).Type == Permanence {
			return true
		}
	}
	return false
}

// VolumeAgent donne les heures à faire dans l'année.
//
//   - Valeur saisie à la main : elle remplace tout calcul.
//   - Volume par an : 100 % du type, multiplié par la quotité.
//   - Volume par semaine : un cinquième par jour du lundi au vendredi, hors
//     vacances et jours fériés, multiplié par la quotité.
//   - Contractuel : même calcul, avec les heures de chacun de ses contrats et
//     celles prévues au contrat pour les semaines de vacances.
func (d *Donnees) VolumeAgent(agent int64, an Annee) (int, bool) {
	s := d.Situation(agent, an)
	if s.AManuel {
		return s.Manuel, true
	}
	t, a := d.types[s.Type], d.agents[agent]
	if t == nil || a == nil {
		return 0, false
	}
	if t.Contrat {
		cinquiemes, vu := 0, false
		for _, c := range d.contrats[agent] {
			for _, x := range Jours(max(c.Debut, an.Debut), min(c.Fin, an.Fin)) {
				vu = true
				if JourSemaine(x) > 4 || d.EstFerie(a.Etab, x) {
					continue
				}
				if d.EnVacances(a.Etab, x) {
					cinquiemes += c.Vacances
				} else {
					cinquiemes += c.Semaine
				}
			}
		}
		return arrondi(cinquiemes, 5), vu
	}
	v := d.VolumeType(s.Type, an)
	if v.Minutes == 0 {
		return 0, false
	}
	if !v.ParSem {
		return arrondi(v.Minutes*s.Quotite, 100), true
	}
	n := 0
	for _, x := range Jours(an.Debut, an.Fin) {
		if JourSemaine(x) <= 4 && !d.EnVacances(a.Etab, x) && !d.EstFerie(a.Etab, x) {
			n++
		}
	}
	return arrondi(n*v.Minutes*s.Quotite, 500), true
}

func arrondi(a, b int) int { return (a + b/2) / b }

// Manque est un travail prévu qui ne sera pas fait à cause d'une absence.
type Manque struct {
	Agent   int64   `json:"agent"`
	Act     int64   `json:"act"`
	Etab    int64   `json:"etab"`
	Sect    []int64 `json:"sect"`
	D       int     `json:"d"`
	F       int     `json:"f"`
	Couvert bool    `json:"couvert"` // un collègue reste sur place : une personne en moins
}

// Remplacant donne l'agent sous contrat qui remplace un agent à une date.
func (d *Donnees) Remplacant(agent int64, x string) *Agent {
	for i := range d.Agents {
		if c := d.ContratAu(d.Agents[i].ID, x); c != nil && c.Remplace == agent && d.EnPoste(d.Agents[i].ID, x) {
			return &d.Agents[i]
		}
	}
	return nil
}

// Manques liste ce qui ne sera pas assuré un jour donné. etab vaut 0 pour tous.
func (d *Donnees) Manques(x string, etab int64) []Manque {
	r := []Manque{}
	for i := range d.Agents {
		a := &d.Agents[i]
		abs := d.AbsencesLe(a.ID, x)
		if len(abs) == 0 || d.Remplacant(a.ID, x) != nil {
			continue
		}
		for _, p := range d.PlagesJour(a.ID, x) {
			e := p.Etab
			if e == 0 {
				e = a.Etab
			}
			if !d.Comptee(p) || (etab != 0 && e != etab) {
				continue
			}
			for _, b := range abs {
				m := Manque{Agent: a.ID, Act: p.Act, Etab: e, Sect: p.Sect, D: p.D, F: p.F}
				if b.Partielle() {
					m.D, m.F = max(p.D, b.H1), min(p.F, b.H2)
				}
				if m.F > m.D {
					m.Couvert = d.couvert(a.ID, e, p, m, x)
					r = append(r, m)
				}
			}
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].D < r[j].D })
	return r
}

// couvert dit si un autre agent, présent, fait la même chose au même moment :
// même secteur s'il y en a un, sinon même activité.
func (d *Donnees) couvert(absent, etab int64, p Plage, m Manque, x string) bool {
	reste := map[int64]bool{}
	for _, s := range p.Sect {
		reste[s] = true
	}
	vu := false
	for i := range d.Agents {
		o := &d.Agents[i]
		if o.ID == absent {
			continue
		}
		for _, q := range d.PlagesJour(o.ID, x) {
			if e := q.Etab; (e == 0 && o.Etab != etab) || (e != 0 && e != etab) {
				continue
			}
			if q.Act != p.Act || !d.libreDAbsence(o.ID, x, max(q.D, m.D), min(q.F, m.F)) {
				continue
			}
			vu = true
			for _, s := range q.Sect {
				delete(reste, s)
			}
		}
	}
	return vu && len(reste) == 0
}

func (d *Donnees) libreDAbsence(agent int64, x string, h1, h2 int) bool {
	if h2 <= h1 {
		return false
	}
	for _, b := range d.AbsencesLe(agent, x) {
		if !b.Partielle() || chevauche(h1, h2, b.H1, b.H2) > 0 {
			return false
		}
	}
	return true
}

// HorsHoraires compte les minutes de h1 à h2 où l'agent n'est pas déjà prévu.
func (d *Donnees) HorsHoraires(agent int64, x string, h1, h2 int) int {
	n := h2 - h1
	for _, p := range d.PlagesVisibles(agent, x) {
		if d.Comptee(p) {
			n -= chevauche(p.D, p.F, h1, h2)
		}
	}
	return max(0, n)
}

// PauseDue dit si une journée ouvre droit à la pause obligatoire.
func (d *Donnees) PauseDue(l []Plage) bool {
	return d.Pause.Active && d.Pause.Minutes > 0 && d.Compte(l) >= max(1, d.Pause.Seuil)
}

// Depassement signale une plage hors des horaires de l'établissement.
type Depassement struct {
	Jour int `json:"jour"` // 0 à 6, ou 7 pour la permanence
	D    int `json:"d"`
	F    int `json:"f"`
}

// Depassements compare une semaine type aux horaires des établissements.
func (d *Donnees) Depassements(a *Agent, h *Horaires) []Depassement {
	r := []Depassement{}
	if h == nil || a == nil {
		return r
	}
	voir := func(j int, l []Plage) {
		for _, p := range l {
			id := p.Etab
			if id == 0 {
				id = a.Etab
			}
			e := d.etabs[id]
			if e == nil || !d.Comptee(p) || len(e.Jours) != 7 {
				continue
			}
			o := horairesDuJour(e, j)
			if o.Ouvert && (p.D < o.Min || p.F > o.Max) {
				r = append(r, Depassement{j, p.D, p.F})
			}
		}
	}
	for j, l := range h.Semaine {
		voir(j, l)
	}
	voir(7, h.Perm)
	return r
}

// horairesDuJour donne l'amplitude d'un jour ; pour une permanence, la plus
// large de la semaine.
func horairesDuJour(e *Etablissement, j int) JourOuverture {
	if j < 7 {
		return e.Jours[j]
	}
	r := JourOuverture{Min: 1440}
	for _, o := range e.Jours {
		if o.Ouvert {
			r = JourOuverture{true, min(r.Min, o.Min), max(r.Max, o.Max)}
		}
	}
	return r
}

// Creneau est un intervalle de temps.
type Creneau struct {
	D int `json:"d"`
	F int `json:"f"`
}

// TousPresents donne les moments où tous les agents attendus travaillent en
// même temps dans l'établissement (0 : tous). Les absents pour la journée ne
// sont pas attendus.
func (d *Donnees) TousPresents(x string, etab int64) []Creneau {
	const pas = 5
	compte := [2880 / pas]int{}
	attendus := 0
	for i := range d.Agents {
		a := &d.Agents[i]
		l := d.PlagesVisibles(a.ID, x)
		la := [2880 / pas]bool{}
		utile, dispo := false, false
		for _, p := range l {
			e := p.Etab
			if e == 0 {
				e = a.Etab
			}
			if !d.Comptee(p) || (etab != 0 && e != etab) {
				continue
			}
			utile = true
			for m := max(0, p.D); m < p.F && m < 2880; m += pas {
				if d.libreDAbsence(a.ID, x, m, min(m+pas, p.F)) {
					la[m/pas], dispo = true, true
				}
			}
		}
		if !utile || !dispo {
			continue
		}
		attendus++
		for k, v := range la {
			if v {
				compte[k]++
			}
		}
	}
	r := []Creneau{}
	if attendus < 2 {
		return r
	}
	for k, n := range compte {
		if n != attendus {
			continue
		}
		if q := len(r); q > 0 && r[q-1].F == k*pas {
			r[q-1].F += pas
		} else {
			r = append(r, Creneau{k * pas, (k + 1) * pas})
		}
	}
	return r
}

// VerifierPlages contrôle une journée saisie : ordre, durée, recouvrement.
func VerifierPlages(l []Plage) string {
	t := slices.Clone(l)
	sort.Slice(t, func(i, j int) bool { return t[i].D < t[j].D })
	for i, p := range t {
		switch {
		case p.D < 0 || p.D >= 1440:
			return "l'heure de début n'est pas valide"
		case p.F <= p.D:
			return "l'heure de fin doit être après l'heure de début"
		case p.F-p.D > 1440:
			return "une plage ne peut pas dépasser 24 heures"
		case i > 0 && p.D < t[i-1].F:
			return "deux plages se recouvrent, de " + Heure(p.D) + " à " + Heure(min(p.F, t[i-1].F))
		}
	}
	return ""
}

// NomActivite donne le nom d'une activité.
func (d *Donnees) NomActivite(id int64) string {
	if a := d.activites[id]; a != nil {
		return a.Nom
	}
	return "Activité supprimée"
}

// Trier range les agents par nom, sans tenir compte des majuscules.
func Trier(l []Agent) {
	sort.SliceStable(l, func(i, j int) bool {
		return strings.ToLower(l[i].Nom+" "+l[i].Prenom) < strings.ToLower(l[j].Nom+" "+l[j].Prenom)
	})
}

// NomFerie donne le nom de la fête, même si le jour est forcé en travaillé.
func (d *Donnees) NomFerie(etab int64, x string) string { return d.feries[cleJour{etab, x}] }
