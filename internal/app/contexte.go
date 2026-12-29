package app

import (
	"sort"
	"strconv"

	"agendagent/internal/base"
	"agendagent/internal/calendrier"
	"agendagent/internal/metier"
)

// Annee telle que l'interface la montre.
type Annee struct {
	Debut   string `json:"debut"`
	Fin     string `json:"fin"`
	Libelle string `json:"libelle"`
	Etat    string `json:"etat"` // passee, courante, future
}

// Agent réunit la fiche et la situation d'un agent pour l'année affichée.
type Agent struct {
	metier.Agent
	Type        int64  `json:"type"`
	TypeNom     string `json:"typeNom"`
	Quotite     int    `json:"quotite"`
	Manuel      int    `json:"manuel"`
	AManuel     bool   `json:"aManuel"`
	SousContrat bool   `json:"sousContrat"`
	DansAnnee   bool   `json:"dansAnnee"` // fait partie de l'équipe cette année
	EnPoste     bool   `json:"enPoste"`   // présent à la date de référence
	Remplace    int64  `json:"remplace"`
	ContratFin  string `json:"contratFin"`
}

// Gain est ce qu'une mission ajoute au compteur d'un agent.
type Gain struct {
	Agent    int64 `json:"agent"`
	Minutes  int   `json:"minutes"`  // heures faites hors emploi du temps
	Comptees int   `json:"comptees"` // avec le coefficient
}

// Mission avec ce qui s'en déduit.
type Mission struct {
	metier.Mission
	Retard   bool   `json:"retard"`
	Gains    []Gain `json:"gains"`    // heures hors emploi du temps
	Original int64  `json:"original"` // ordre de mission rangé
	Signe    int64  `json:"signe"`    // exemplaire signé et scanné
}

// Reglages généraux.
type Reglages struct {
	DebutAnnee         string `json:"debutAnnee"` // MM-JJ
	Rappel             string `json:"rappel"`     // MM-JJ, début du rappel renforcé
	Verrou             int    `json:"verrou"`     // minutes, 0 : jamais
	VerifierVersion    bool   `json:"verifierVersion"`
	Separes            bool   `json:"separes"`
	DossierDocuments   string `json:"dossierDocuments"`
	DossierSauvegardes string `json:"dossierSauvegardes"`
	DerniereSauvegarde string `json:"derniereSauvegarde"`
	ErreurSauvegarde   string `json:"erreurSauvegarde"`
}

// Contexte est tout ce que les écrans partagent.
type Contexte struct {
	Jour         string                 `json:"jour"`
	Minute       int                    `json:"minute"`
	Demo         bool                   `json:"demo"`
	MiseEnPlace  bool                   `json:"miseEnPlace"`
	LectureSeule bool                   `json:"lectureSeule"`
	Annees       []Annee                `json:"annees"`
	An           Annee                  `json:"an"`
	Ref          string                 `json:"ref"`
	Etabs        []metier.Etablissement `json:"etabs"`
	Etab         int64                  `json:"etab"` // 0 : tous
	Activites    []metier.Activite      `json:"activites"`
	Types        []metier.TypeAgent     `json:"types"`
	Agents       []Agent                `json:"agents"`
	Secteurs     []metier.Secteur       `json:"secteurs"`
	Batiments    []base.Batiment        `json:"batiments"`
	Missions     []Mission              `json:"missions"`
	Documents    []base.Document        `json:"documents"`
	Signataires  []base.Signataire      `json:"signataires"`
	Pause        metier.Pause           `json:"pause"`
	Reglages     Reglages               `json:"reglages"`
	TypesAbsence []string               `json:"typesAbsence"`
	Academies    []calendrier.Academie  `json:"academies"`
	Mention      string                 `json:"mention"`
}

func (a *App) vueAnnee(an metier.Annee) Annee {
	j, _ := a.jour()
	e := "courante"
	if an.Fin < j {
		e = "passee"
	} else if an.Debut > j {
		e = "future"
	}
	return Annee{an.Debut, an.Fin, an.Libelle(), e}
}

// Contexte charge les données communes pour une année (vide : en cours) et un
// établissement (0 : tous).
func (a *App) Contexte(annee string, etab int64) (*Contexte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return nil, errFerme
	}
	if err := a.suivreAnnees(); err != nil {
		return nil, err
	}
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	an := a.annee(d, annee)
	if d.Etab(etab) == nil {
		etab = 0
	}
	c := &Contexte{Demo: a.demo != nil, An: a.vueAnnee(an), Ref: a.reference(an), Etabs: vide(d.Etabs), Etab: etab, Activites: vide(d.Activites), Agents: []Agent{}, Secteurs: d.SecteursAnnee(an), Missions: []Mission{}, Pause: d.Pause, TypesAbsence: metier.TypesAbsence, Academies: calendrier.Academies, Mention: mention, MiseEnPlace: a.base.Param("mise_en_place", "") == "1", Reglages: a.reglages(), Annees: []Annee{}, Types: []metier.TypeAgent{}}
	c.Jour, c.Minute = a.jour()
	c.LectureSeule = c.An.Etat == "passee"
	for _, x := range d.Annees {
		c.Annees = append(c.Annees, a.vueAnnee(x))
	}
	nb := map[int64]int{}
	for i := range d.Agents {
		v := a.vueAgent(d, &d.Agents[i], an)
		if v.DansAnnee {
			nb[v.Type]++
		}
		c.Agents = append(c.Agents, v)
	}
	for _, t := range d.Types {
		v := d.VolumeType(t.ID, an)
		t.Minutes, t.ParSem, t.NbAgents = v.Minutes, v.ParSem, nb[t.ID]
		c.Types = append(c.Types, t)
	}
	if c.Batiments, err = a.base.Batiments(); err != nil {
		return nil, err
	}
	if c.Signataires, err = a.base.Signataires(); err != nil {
		return nil, err
	}
	if c.Documents, err = a.base.Documents(); err != nil {
		return nil, err
	}
	for i := range d.Missions {
		if m := &d.Missions[i]; m.Annee == an.Debut && (etab == 0 || m.Etab == etab) {
			c.Missions = append(c.Missions, a.vueMission(d, m, c.Documents))
		}
	}
	return c, nil
}

func vide[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}

func (a *App) vueAgent(d *metier.Donnees, x *metier.Agent, an metier.Annee) Agent {
	s := d.Situation(x.ID, an)
	v := Agent{Agent: *x, Type: s.Type, Quotite: s.Quotite, Manuel: s.Manuel, AManuel: s.AManuel, EnPoste: d.EnPoste(x.ID, a.reference(an))}
	if t := d.TypeAgent(s.Type); t != nil {
		v.TypeNom, v.SousContrat = t.Nom, t.Contrat
	}
	v.DansAnnee = (x.Arrivee == "" || x.Arrivee <= an.Fin) && (x.Depart == "" || x.Depart >= an.Debut)
	if v.SousContrat {
		c := d.ContratUtile(x.ID, an, a.reference(an))
		v.DansAnnee = v.DansAnnee && (c != nil || len(d.ContratsDe(x.ID)) == 0)
		if c != nil {
			v.Remplace, v.ContratFin = c.Remplace, c.Fin
		}
	}
	return v
}

func (a *App) vueMission(d *metier.Donnees, m *metier.Mission, docs []base.Document) Mission {
	j, _ := a.jour()
	v := Mission{Mission: *m, Gains: gains(d, m), Retard: (m.Etat == metier.EnCours || m.Etat == metier.AFaire) && m.Echeance < j}
	for _, x := range docs {
		if x.Mission == m.ID {
			if x.Signe {
				v.Signe = x.ID
			} else {
				v.Original = x.ID
			}
		}
	}
	return v
}

// gains calcule les heures de la mission qui tombent hors emploi du temps.
func gains(d *metier.Donnees, m *metier.Mission) []Gain {
	r := []Gain{}
	if m.H1 < 0 {
		return r
	}
	for _, id := range m.Agents {
		if n := d.HorsHoraires(id, m.Debut, m.H1, m.H2); n > 0 {
			r = append(r, Gain{id, n, metier.Majorer(n, m.Coef)})
		}
	}
	return r
}

func (a *App) reglages() Reglages {
	n, _ := strconv.Atoi(a.base.Param("verrou", "10"))
	return Reglages{
		DebutAnnee: a.base.Param("debut_annee", "09-01"), Rappel: a.base.Param("rappel", "06-01"), Verrou: n,
		VerifierVersion: a.base.Param("verifier_version", "1") == "1", Separes: a.base.Param("separes", "") == "1",
		DossierDocuments: a.dossierDocuments(), DossierSauvegardes: a.dossierSauvegardes(),
		DerniereSauvegarde: a.base.Param("derniere_sauvegarde", ""), ErreurSauvegarde: a.base.Param("erreur_sauvegarde", ""),
	}
}

// ---------- tableau de bord et planning du jour ----------

// Interruption est une absence, ramenée aux heures de la journée affichée.
type Interruption struct {
	D          int    `json:"d"`
	F          int    `json:"f"`
	Type       string `json:"type"`
	Rattrapage bool   `json:"rattrapage"`
}

// Ligne est la journée d'un agent.
type Ligne struct {
	Agent    int64          `json:"agent"`
	Plages   []metier.Plage `json:"plages"`
	Absences []Interruption `json:"absences"`
	Remplace int64          `json:"remplacant"` // qui le remplace ce jour-là
}

// Journee est le planning d'une date.
type Journee struct {
	Jour    string           `json:"jour"`
	Info    metier.InfoJour  `json:"info"`
	Lignes  []Ligne          `json:"lignes"`
	Manques []metier.Manque  `json:"manques"`
	Reunis  []metier.Creneau `json:"reunis"` // toute l'équipe présente
}

func etabDe(p metier.Plage, a *metier.Agent) int64 {
	if p.Etab == 0 {
		return a.Etab
	}
	return p.Etab
}

func lignes(d *metier.Donnees, x string, etab int64) []Ligne {
	r := []Ligne{}
	veille := metier.Plus(x, -1)
	for i := range d.Agents {
		a := &d.Agents[i]
		ps := d.PlagesVisibles(a.ID, x)
		ici := false
		for _, p := range ps {
			ici = ici || etab == 0 || etabDe(p, a) == etab
		}
		if !ici {
			continue
		}
		l := Ligne{Agent: a.ID, Plages: ps, Absences: []Interruption{}}
		couper := func(jour string, decale int, plages []metier.Plage) {
			if len(plages) == 0 {
				return
			}
			for _, b := range d.AbsencesLe(a.ID, jour) {
				h1, h2 := plages[0].D, plages[len(plages)-1].F
				if b.Partielle() {
					h1, h2 = b.H1-decale, b.H2-decale
				}
				if h2 > 0 {
					l.Absences = append(l.Absences, Interruption{h1, h2, b.Type, b.Rattrapage})
				}
			}
		}
		n := 0
		for n < len(ps) && ps[n].D < 0 {
			n++
		}
		couper(veille, 1440, ps[:n])
		couper(x, 0, ps[n:])
		if len(l.Absences) > 0 {
			if q := d.Remplacant(a.ID, x); q != nil {
				l.Remplace = q.ID
			}
		}
		r = append(r, l)
	}
	return r
}

func journee(d *metier.Donnees, x string, etab int64) Journee {
	e := etab
	if e == 0 && len(d.Etabs) > 0 {
		e = d.Etabs[0].ID
	}
	return Journee{x, d.TypeJour(e, x), lignes(d, x, etab), d.Manques(x, etab), d.TousPresents(x, etab)}
}

// Journee donne le planning d'une date.
func (a *App) Journee(x string, etab int64) (*Journee, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil || !metier.DateValide(x) {
		return nil, err
	}
	j := journee(d, x, etab)
	return &j, nil
}

// Compteur est le solde d'un agent.
type Compteur struct {
	Agent    int64 `json:"agent"`
	Solde    int   `json:"solde"`
	Avenir   int   `json:"avenir"`
	Restants int   `json:"restants"` // jours travaillés d'ici la fin de l'année
}

// FinContrat est un contrat qui se termine bientôt.
type FinContrat struct {
	Agent int64  `json:"agent"`
	Fin   string `json:"fin"`
	Jours int    `json:"jours"`
}

// Alerte est un point à traiter, avec la page qui permet de le faire.
type Alerte struct {
	Titre  string `json:"titre"`
	Detail string `json:"detail"`
	Page   string `json:"page"`
	Ton    string `json:"ton"`
}

// Etape de la mise en place ou de la préparation d'une année.
type Etape struct {
	Titre  string `json:"titre"`
	Detail string `json:"detail"`
	Page   string `json:"page"`
	Etat   string `json:"etat"` // fait, partiel, afaire
}

// Bord est le tableau de bord du jour.
type Bord struct {
	Journee   Journee      `json:"journee"`
	Compteurs []Compteur   `json:"compteurs"`
	Rappel    bool         `json:"rappel"` // rappel renforcé avant la remise à zéro
	Fin       string       `json:"fin"`
	Jours     int          `json:"jours"`
	Contrats  []FinContrat `json:"contrats"`
	Missions  []int64      `json:"missions"` // en retard ou à échéance proche
	Alertes   []Alerte     `json:"alertes"`
	Etapes    []Etape      `json:"etapes"`
}

const (
	alerteContrat = 45 // jours
	alerteMission = 21
)

// Bord calcule le tableau de bord, toujours à la date du jour.
func (a *App) Bord(etab int64) (*Bord, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	j, _ := a.jour()
	an := a.annee(d, "")
	b := &Bord{Journee: journee(d, j, etab), Compteurs: []Compteur{}, Fin: an.Fin, Jours: metier.Ecart(j, an.Fin), Contrats: []FinContrat{}, Missions: []int64{}, Alertes: []Alerte{}, Etapes: []Etape{}}
	b.Rappel = j >= rappelDe(an, a.base.Param("rappel", "06-01"))
	for i := range d.Agents {
		x := &d.Agents[i]
		if x.Archive || (etab != 0 && x.Etab != etab) {
			continue
		}
		s, v := d.Compteur(x.ID, an, j)
		c := Compteur{Agent: x.ID, Solde: s, Avenir: v}
		if s > 0 {
			for _, y := range metier.Jours(metier.Plus(j, 1), an.Fin) {
				if d.Prevu(x.ID, y) > 0 {
					c.Restants++
				}
			}
		}
		b.Compteurs = append(b.Compteurs, c)
		// Dernier contrat : un renouvellement déjà saisi supprime l'alerte.
		if l := d.ContratsDe(x.ID); len(l) > 0 && d.SousContrat(x.ID, an) {
			fin := l[0].Fin
			for _, k := range l {
				fin = max(fin, k.Fin)
			}
			if n := metier.Ecart(j, fin); n >= 0 && n <= alerteContrat {
				b.Contrats = append(b.Contrats, FinContrat{x.ID, fin, n})
			}
		}
	}
	sort.SliceStable(b.Contrats, func(i, k int) bool { return b.Contrats[i].Fin < b.Contrats[k].Fin })
	type proche struct {
		id  int64
		ech string
	}
	var l []proche
	for i := range d.Missions {
		m := &d.Missions[i]
		if (m.Etat == metier.AFaire || m.Etat == metier.EnCours) && (etab == 0 || m.Etab == etab) && m.Annee == an.Debut && metier.Ecart(j, m.Echeance) <= alerteMission {
			l = append(l, proche{m.ID, m.Echeance})
		}
	}
	sort.SliceStable(l, func(i, k int) bool { return l[i].ech < l[k].ech })
	for _, x := range l {
		b.Missions = append(b.Missions, x.id)
	}
	if a.base.Param("mise_en_place", "") == "1" {
		b.Etapes = a.etapesDepart(d)
	} else {
		b.Alertes = a.alertes(d, an, j)
	}
	return b, nil
}

// rappelDe place le jour MM-JJ dans l'année de référence.
func rappelDe(an metier.Annee, mmjj string) string {
	for _, y := range []string{an.Debut[:4], an.Fin[:4]} {
		if x := y + "-" + mmjj; an.Contient(x) {
			return x
		}
	}
	return metier.Plus(an.Fin, -91)
}

func (a *App) alertes(d *metier.Donnees, an metier.Annee, j string) []Alerte {
	r := []Alerte{}
	if e := a.base.Param("erreur_sauvegarde", ""); e != "" {
		r = append(r, Alerte{"La sauvegarde du jour a échoué", e, "param:doss", "danger"})
	}
	if metier.Ecart(j, an.Fin) <= 60 {
		if suivante, ok := d.AnneeDe(metier.Plus(an.Fin, 1)); ok {
			for _, e := range a.etapesAnnee(d, suivante) {
				if e.Etat != "fait" {
					r = append(r, Alerte{"Préparer l'année " + suivante.Libelle(), "Bascule automatique le " + metier.DateMoyenne(suivante.Debut) + ". Il reste des points à préparer.", "n1", "info"})
					break
				}
			}
		}
	}
	// Bascule faite sans préparation : le dire pendant les premières semaines.
	if n := metier.Ecart(an.Debut, j); n < 30 && len(d.Annees) > 0 && d.Annees[0].Debut != an.Debut {
		prets := 0
		for _, h := range d.Horaires {
			if h.Debut == an.Debut {
				prets++
			}
		}
		if prets == 0 {
			r = append(r, Alerte{"L'année " + an.Libelle() + " a commencé", "Les semaines types de l'année précédente ont été reprises. Vérifiez-les, et choisissez les permanences.", "edt", "warning"})
		}
	}
	for i := range d.Etabs {
		if e := &d.Etabs[i]; !aVacances(d, e.ID, an) {
			r = append(r, Alerte{"Calendrier à compléter", "Les vacances de l'année " + an.Libelle() + " ne sont pas encore récupérées.", "cal:etab", "warning"})
			break
		}
	}
	return r
}

func aVacances(d *metier.Donnees, etab int64, an metier.Annee) bool {
	for _, v := range d.Vacances {
		if v.Etab == etab && v.Fin >= an.Debut && v.Debut <= an.Fin {
			return true
		}
	}
	return false
}
