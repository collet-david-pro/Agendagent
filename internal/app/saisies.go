package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"agendagent/internal/metier"
)

// ---------- agents ----------

var couleurValide = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// SaisieAgent est le formulaire d'un agent. Contrat ne sert qu'à la création
// d'un contractuel.
type SaisieAgent struct {
	Agent   metier.Agent    `json:"agent"`
	Type    int64           `json:"type"`
	Quotite int             `json:"quotite"`
	AManuel bool            `json:"aManuel"`
	Manuel  int             `json:"manuel"`
	Annee   string          `json:"annee"`
	Contrat *metier.Contrat `json:"contrat"`
}

// SauverAgent crée ou modifie un agent et rend son identifiant.
func (a *App) SauverAgent(s SaisieAgent) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return 0, err
	}
	an := a.annee(d, s.Annee)
	if _, err := a.modifiable(an.Fin); err != nil {
		return 0, err
	}
	g := s.Agent
	g.Nom, g.Prenom, g.Fonction = strings.TrimSpace(g.Nom), strings.TrimSpace(g.Prenom), strings.TrimSpace(g.Fonction)
	g.Mail, g.Tel = strings.TrimSpace(g.Mail), strings.TrimSpace(g.Tel)
	t := d.TypeAgent(s.Type)
	switch {
	case g.Nom == "":
		return 0, errors.New("il faut le nom de l'agent")
	case d.Etab(g.Etab) == nil:
		return 0, errors.New("choisissez l'établissement de l'agent")
	case t == nil:
		return 0, errors.New("choisissez le statut de l'agent")
	case !couleurValide.MatchString(g.Couleur):
		return 0, errors.New("la couleur n'est pas valide")
	case s.Quotite < 1 || s.Quotite > 200:
		return 0, errors.New("la quotité va de 1 à 200 %")
	case s.AManuel && s.Manuel < 0:
		return 0, errors.New("le nombre d'heures ne peut pas être négatif")
	case g.Arrivee != "" && !metier.DateValide(g.Arrivee):
		return 0, errors.New("la date d'arrivée n'est pas valide")
	}
	if s.Contrat != nil {
		s.Contrat.Agent = g.ID
		if err := a.verifierContrat(d, s.Contrat); err != nil {
			return 0, err
		}
	}
	if avant := d.Agent(g.ID); avant != nil { // départ et archivage ont leur propre fenêtre
		g.Depart, g.Archive = avant.Depart, avant.Archive
	}
	if err := a.base.SauverAgent(&g, metier.Situation{Annee: an.Debut, Type: s.Type, Quotite: s.Quotite, AManuel: s.AManuel, Manuel: s.Manuel}); err != nil {
		return 0, err
	}
	if s.Contrat != nil && t.Contrat {
		s.Contrat.Agent = g.ID
		if err := a.base.SauverContrat(s.Contrat); err != nil {
			return g.ID, err
		}
	}
	return g.ID, nil
}

// SauverContrat crée ou modifie un contrat.
func (a *App) SauverContrat(c metier.Contrat) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	if d.Agent(c.Agent) == nil {
		return errors.New("agent introuvable")
	}
	if err := a.verifierContrat(d, &c); err != nil {
		return err
	}
	return a.base.SauverContrat(&c)
}

func (a *App) verifierContrat(d *metier.Donnees, c *metier.Contrat) error {
	switch {
	case !metier.DateValide(c.Debut) || !metier.DateValide(c.Fin):
		return errors.New("il faut les dates de début et de fin du contrat")
	case c.Fin < c.Debut:
		return errors.New("le contrat se termine avant d'avoir commencé")
	case c.Semaine <= 0 || c.Semaine > 60*60:
		return errors.New("indiquez les heures par semaine du contrat")
	case c.Vacances < 0 || c.Vacances > 60*60:
		return errors.New("les heures pendant les vacances ne sont pas valides")
	case c.Remplace != 0 && (d.Agent(c.Remplace) == nil || c.Remplace == c.Agent):
		return errors.New("choisissez l'agent remplacé, ou « Poste vacant »")
	}
	if c.Fin < a.annee(d, "").Debut {
		return errPassee
	}
	for _, x := range d.ContratsDe(c.Agent) {
		if x.ID != c.ID && x.Debut <= c.Fin && x.Fin >= c.Debut {
			return fmt.Errorf("ce contrat en recouvre un autre, du %s au %s", metier.DateCourte(x.Debut), metier.DateCourte(x.Fin))
		}
	}
	return nil
}

// SupprimerContrat efface un contrat saisi par erreur.
func (a *App) SupprimerContrat(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	for _, c := range d.Contrats {
		if c.ID == id {
			if c.Fin < a.annee(d, "").Debut {
				return errPassee
			}
			return a.base.SupprimerContrat(id)
		}
	}
	return errors.New("contrat introuvable")
}

// ArchiverAgent note le départ. Rien n'est effacé.
func (a *App) ArchiverAgent(id int64, depart string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(depart)
	if err != nil {
		return err
	}
	if x := d.Agent(id); x == nil || (x.Arrivee != "" && depart < x.Arrivee) {
		return errors.New("la date de départ n'est pas valide")
	}
	return a.base.ArchiverAgent(id, depart)
}

// ReprendreAgent annule un départ.
func (a *App) ReprendreAgent(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	return a.base.ReprendreAgent(id)
}

// SupprimerAgent efface définitivement un agent archivé, ses heures et ses
// documents. nom doit être retapé.
func (a *App) SupprimerAgent(id int64, nom string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	x := d.Agent(id)
	if x == nil {
		return errors.New("agent introuvable")
	}
	if !x.Archive {
		return errors.New("archivez d'abord cet agent")
	}
	if !strings.EqualFold(strings.TrimSpace(nom), x.NomComplet()) {
		return errors.New("le nom tapé n'est pas celui de l'agent")
	}
	l, err := a.base.SupprimerAgent(id)
	a.effacerFichiers(l)
	return err
}

func (a *App) effacerFichiers(l []string) {
	for _, f := range l {
		if nomDocument.MatchString(f) {
			_ = os.Remove(filepath.Join(a.dossierDocuments(), f))
		}
	}
}

// ---------- emplois du temps ----------

func (a *App) verifierPlages(d *metier.Donnees, l []metier.Plage, ou string) ([]metier.Plage, error) {
	r := slices.Clone(vide(l))
	sort.SliceStable(r, func(i, j int) bool { return r[i].D < r[j].D })
	if m := metier.VerifierPlages(r); m != "" {
		return nil, errors.New(ou + " : " + m)
	}
	for i := range r {
		if d.Activite(r[i].Act) == nil {
			return nil, errors.New(ou + " : choisissez une activité")
		}
		if r[i].Etab != 0 && d.Etab(r[i].Etab) == nil {
			return nil, errors.New(ou + " : établissement introuvable")
		}
		r[i].Sect, r[i].Poste = vide(r[i].Sect), strings.TrimSpace(r[i].Poste)
	}
	return r, nil
}

// SauverHoraires enregistre la semaine type à partir d'une date. Ce qui précède
// garde les anciens horaires.
func (a *App) SauverHoraires(agent int64, effet string, semaine [][]metier.Plage, perm []metier.Plage) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(effet)
	if err != nil {
		return err
	}
	if d.Agent(agent) == nil || len(semaine) != 7 {
		return errors.New("agent introuvable")
	}
	h := metier.Horaires{Agent: agent, Debut: effet, Semaine: make([][]metier.Plage, 7)}
	for j := range 7 {
		if h.Semaine[j], err = a.verifierPlages(d, semaine[j], metier.Capitale(metier.JoursSemaine[j])); err != nil {
			return err
		}
	}
	// Une nuit ne doit pas déborder sur le début de la journée suivante.
	for j := range 7 {
		if n := len(h.Semaine[j]); n > 0 {
			fin, suivant := h.Semaine[j][n-1].F-1440, h.Semaine[(j+1)%7]
			if len(suivant) > 0 && fin > suivant[0].D {
				return fmt.Errorf("la nuit de %s se termine après le début de la journée suivante", metier.JoursSemaine[j])
			}
		}
	}
	if h.Perm, err = a.verifierPlages(d, perm, "Permanence"); err != nil {
		return err
	}
	return a.base.SauverHoraires(&h)
}

// SupprimerVersion efface une version de la semaine type ; la précédente
// s'applique de nouveau.
func (a *App) SupprimerVersion(agent int64, debut string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(debut)
	if err != nil {
		return err
	}
	for _, h := range d.HorairesDe(agent) {
		if h.Debut == debut {
			return a.base.SupprimerHoraires(h.ID)
		}
	}
	return errors.New("version introuvable")
}

// SauverJourAgent change les horaires d'un seul jour ; retablir revient à la
// semaine type.
func (a *App) SauverJourAgent(agent int64, x string, l []metier.Plage, retablir bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(x)
	if err != nil {
		return err
	}
	if d.Agent(agent) == nil {
		return errors.New("agent introuvable")
	}
	if l, err = a.verifierPlages(d, l, metier.Capitale(metier.DateLongue(x))); err != nil {
		return err
	}
	return a.base.PoserJourAgent(agent, x, l, retablir)
}

// ---------- calendrier ----------

// SauverJours change le type de journées : ouvert, permanence, ferme, ou vide
// pour revenir au calendrier. agents dit qui vient à une permanence.
func (a *App) SauverJours(etab int64, dates []string, genre string, agents []int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(dates...)
	if err != nil {
		return err
	}
	if d.Etab(etab) == nil {
		return errors.New("établissement introuvable")
	}
	if !slices.Contains([]string{"", metier.Ouvert, metier.Permanence, metier.Ferme}, genre) {
		return errors.New("type de journée inconnu")
	}
	uniques := []int64{}
	for _, x := range agents {
		if d.Agent(x) != nil && !slices.Contains(uniques, x) {
			uniques = append(uniques, x)
		}
	}
	return a.base.PoserJours(etab, dates, genre, uniques)
}

// SauverVacances saisit une période à la main.
func (a *App) SauverVacances(v metier.Vacances) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(v.Debut, v.Fin)
	if err != nil {
		return err
	}
	v.Nom = strings.TrimSpace(v.Nom)
	if v.Nom == "" || v.Fin < v.Debut || d.Etab(v.Etab) == nil {
		return errors.New("il faut un nom et des dates dans l'ordre")
	}
	if err := a.base.SauverVacances(&v); err != nil {
		return err
	}
	if an, ok := d.AnneeDe(v.Debut); ok && a.base.Param(cleIncomplet(v.Etab), "") == an.Debut && v.Fin >= metier.Plus(an.Fin, -62) {
		return a.base.PoserParam(cleIncomplet(v.Etab), "") // l'été vient d'être corrigé
	}
	return nil
}

// SupprimerVacances efface une période.
func (a *App) SupprimerVacances(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	for _, v := range d.Vacances {
		if v.ID == id {
			if _, err := a.modifiable(v.Fin); err != nil {
				return err
			}
			return a.base.SupprimerVacances(id)
		}
	}
	return errors.New("période introuvable")
}

// ---------- absences et heures en plus ----------

// Simulation montre l'effet d'une saisie avant de l'enregistrer.
type Simulation struct {
	Erreur  string   `json:"erreur"`
	Minutes int      `json:"minutes"`
	Avant   int      `json:"avant"`
	Apres   int      `json:"apres"`
	Manques []string `json:"manques"` // ce qui ne sera pas assuré
	Gains   []Gain   `json:"gains"`
}

func verifierAbsence(d *metier.Donnees, b *metier.Absence) error {
	switch {
	case d.Agent(b.Agent) == nil:
		return errors.New("choisissez l'agent")
	case !metier.DateValide(b.Debut) || !metier.DateValide(b.Fin):
		return errors.New("il faut une date de début et une date de fin")
	case b.Fin < b.Debut:
		return errors.New("la date de fin est avant la date de début")
	case metier.Ecart(b.Debut, b.Fin) > 1100:
		return errors.New("cette absence est trop longue")
	case !slices.Contains(metier.TypesAbsence, b.Type):
		return errors.New("choisissez le type d'absence")
	case b.H1 >= 0 && b.H2 <= b.H1:
		return errors.New("l'heure de fin doit être après l'heure de début")
	}
	if b.H1 < 0 {
		b.H1, b.H2 = -1, -1
	}
	if b.Type == metier.Recuperation {
		b.Rattrapage = true // elle consomme l'avance de l'agent
	}
	return nil
}

// SimulerAbsence calcule les heures en jeu.
func (a *App) SimulerAbsence(b metier.Absence) (*Simulation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	r := &Simulation{Manques: []string{}, Gains: []Gain{}}
	if err := verifierAbsence(d, &b); err != nil {
		r.Erreur = err.Error()
		return r, nil
	}
	an, ok := d.AnneeDe(b.Debut)
	if !ok {
		r.Erreur = "cette date est en dehors des années gérées par l'application"
		return r, nil
	}
	r.Minutes = d.MinutesAbsence(&b, b.Debut, b.Fin)
	s, v := d.Compteur(b.Agent, an, a.reference(an))
	r.Avant = s + v
	r.Apres = r.Avant
	if b.Rattrapage {
		r.Apres -= d.MinutesAbsence(&b, an.Debut, an.Fin)
	}
	for _, x := range d.AbsencesDe(b.Agent) { // modification : retirer l'ancienne
		if x.ID == b.ID && b.ID != 0 && x.Rattrapage {
			r.Apres += d.MinutesAbsence(x, an.Debut, an.Fin)
		}
	}
	codes := map[int64]string{}
	for _, x := range d.SecteursAnnee(an) {
		codes[x.ID] = x.Code
	}
	for _, x := range metier.Jours(b.Debut, min(b.Fin, metier.Plus(b.Debut, 13))) {
		for _, p := range d.PlagesJour(b.Agent, x) {
			if !d.Comptee(p) || (b.Partielle() && (b.H1 >= p.F || b.H2 <= p.D)) {
				continue
			}
			t := d.Activite(p.Act).Court
			var l []string
			for _, c := range p.Sect {
				if codes[c] != "" && d.Activite(p.Act).Genre == "" {
					l = append(l, codes[c])
				}
			}
			if len(l) > 0 {
				t += " " + strings.Join(l, " + ")
			}
			if !slices.Contains(r.Manques, t) {
				r.Manques = append(r.Manques, t)
			}
		}
	}
	return r, nil
}

// SauverAbsence enregistre une absence.
func (a *App) SauverAbsence(b metier.Absence) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(b.Debut, b.Fin)
	if err != nil {
		return err
	}
	if err := verifierAbsence(d, &b); err != nil {
		return err
	}
	for _, x := range d.AbsencesDe(b.Agent) {
		if x.ID == b.ID || x.Debut > b.Fin || x.Fin < b.Debut {
			continue
		}
		if x.Partielle() && b.Partielle() && (x.H1 >= b.H2 || x.H2 <= b.H1) {
			continue
		}
		return fmt.Errorf("cet agent a déjà une absence sur cette période : %s, du %s au %s", strings.ToLower(x.Type), metier.DateCourte(x.Debut), metier.DateCourte(x.Fin))
	}
	return a.base.SauverAbsence(&b)
}

// SupprimerAbsence efface une absence.
func (a *App) SupprimerAbsence(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	for _, b := range d.Absences {
		if b.ID == id {
			if _, err := a.modifiable(b.Fin); err != nil {
				return err
			}
			return a.base.SupprimerAbsence(id)
		}
	}
	return errors.New("absence introuvable")
}

// verifierCoef contrôle un coefficient de rattrapage ; absent, il vaut 1.
func verifierCoef(c *int) error {
	if *c == 0 {
		*c = metier.CoefNormal
	}
	if *c < metier.CoefMin || *c > metier.CoefMax {
		return fmt.Errorf("le coefficient va de %s à %s", metier.CoefTexte(metier.CoefMin), metier.CoefTexte(metier.CoefMax))
	}
	return nil
}

// SauverPlus enregistre des heures en plus ou un rattrapage.
func (a *App) SauverPlus(p metier.HeuresPlus) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(p.Date)
	if err != nil {
		return err
	}
	if d.Agent(p.Agent) == nil {
		return errors.New("choisissez l'agent")
	}
	if p.Minutes <= 0 || p.Minutes > 24*60 {
		return errors.New("le nombre d'heures va de 5 minutes à 24 heures")
	}
	if err := verifierCoef(&p.Coef); err != nil {
		return err
	}
	if p.Motif = strings.TrimSpace(p.Motif); p.Motif == "" {
		p.Motif = "Heures en plus"
	}
	return a.base.SauverPlus(&p)
}

// SupprimerPlus efface des heures en plus. Celles d'une mission se retirent en
// changeant l'état de la mission.
func (a *App) SupprimerPlus(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	for _, p := range d.Plus {
		if p.ID == id {
			if p.Mission != 0 {
				return errors.New("ces heures viennent d'une mission : changez l'état de la mission pour les retirer")
			}
			if _, err := a.modifiable(p.Date); err != nil {
				return err
			}
			return a.base.SupprimerPlus(id)
		}
	}
	return errors.New("heures introuvables")
}

// ---------- missions ----------

// SimulerMission dit combien d'heures tombent hors emploi du temps.
func (a *App) SimulerMission(m metier.Mission) (*Simulation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	r := &Simulation{Manques: []string{}, Gains: []Gain{}}
	if m.H1 >= 0 && m.H2 > m.H1 && metier.DateValide(m.Debut) {
		r.Gains = gains(d, &m)
	}
	return r, nil
}

// SauverMission crée ou modifie une mission, range son ordre de mission et rend
// son identifiant.
func (a *App) SauverMission(m metier.Mission) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.modifiable(m.Debut, m.Echeance)
	if err != nil {
		return 0, err
	}
	m.Titre = strings.TrimSpace(m.Titre)
	switch {
	case m.Titre == "":
		return 0, errors.New("il faut un intitulé")
	case len(m.Agents) == 0:
		return 0, errors.New("choisissez au moins un agent")
	case m.Echeance < m.Debut:
		return 0, errors.New("l'échéance est avant le début")
	case m.H1 >= 0 && m.H2 <= m.H1:
		return 0, errors.New("l'heure de fin doit être après l'heure de début")
	}
	if !m.Rattrapage {
		m.Coef = metier.CoefNormal
	}
	if err := verifierCoef(&m.Coef); err != nil {
		return 0, err
	}
	uniques := []int64{}
	for _, x := range m.Agents {
		g := d.Agent(x)
		if g == nil {
			return 0, errors.New("agent introuvable")
		}
		if !slices.Contains(uniques, x) {
			uniques = append(uniques, x)
		}
		if d.Etab(m.Etab) == nil {
			m.Etab = g.Etab
		}
	}
	m.Agents = uniques
	if m.H1 < 0 {
		m.H1, m.H2 = -1, -1
	}
	etat := metier.AFaire
	if m.ID != 0 {
		x := trouverMission(d, m.ID)
		if x == nil {
			return 0, errors.New("mission introuvable")
		}
		m.Annee, m.Numero, etat = x.Annee, x.Numero, x.Etat
	} else {
		an, _ := d.AnneeDe(m.Debut)
		m.Annee = an.Debut
	}
	m.Etat = etat
	if err := a.base.SauverMission(&m); err != nil {
		return 0, err
	}
	if d, err = a.donnees(); err != nil {
		return m.ID, err
	}
	x := trouverMission(d, m.ID)
	if etat == metier.Realisee { // les heures gagnées suivent la correction
		if err := a.base.PoserEtatMission(m.ID, etat, heuresGagnees(d, x)); err != nil {
			return m.ID, err
		}
	}
	return m.ID, a.rangerOrdre(d, x)
}

func trouverMission(d *metier.Donnees, id int64) *metier.Mission {
	for i := range d.Missions {
		if d.Missions[i].ID == id {
			return &d.Missions[i]
		}
	}
	return nil
}

func heuresGagnees(d *metier.Donnees, m *metier.Mission) []metier.HeuresPlus {
	r := []metier.HeuresPlus{}
	if !m.Rattrapage {
		return r
	}
	for _, g := range gains(d, m) {
		r = append(r, metier.HeuresPlus{Agent: g.Agent, Date: m.Debut, Minutes: g.Minutes, Coef: m.Coef, Motif: fmt.Sprintf("%s (mission n° %d)", m.Titre, m.Numero)})
	}
	return r
}

// EtatMission change l'état. Réalisée avec rattrapage : les heures hors emploi
// du temps s'ajoutent aux compteurs ; elles se retirent si l'état change. Rend
// le total ajouté, en minutes, coefficient compris.
func (a *App) EtatMission(id int64, etat string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return 0, err
	}
	m := trouverMission(d, id)
	if m == nil {
		return 0, errors.New("mission introuvable")
	}
	if _, err := a.modifiable(m.Annee); err != nil {
		return 0, err
	}
	if !slices.Contains([]string{metier.AFaire, metier.EnCours, metier.Realisee, metier.Annulee}, etat) {
		return 0, errors.New("état inconnu")
	}
	var g []metier.HeuresPlus
	n := 0
	if etat == metier.Realisee {
		g = heuresGagnees(d, m)
		for _, x := range g {
			n += x.Comptees()
		}
	}
	return n, a.base.PoserEtatMission(id, etat, g)
}

// AjouterNote ajoute une ligne de suivi, datée du jour.
func (a *App) AjouterNote(mission int64, texte string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	if texte = strings.TrimSpace(texte); texte == "" || trouverMission(d, mission) == nil {
		return errors.New("la note est vide")
	}
	j, _ := a.jour()
	return a.base.AjouterNote(mission, j, texte)
}

// SupprimerNote efface une ligne de suivi.
func (a *App) SupprimerNote(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	return a.base.SupprimerNote(id)
}

// SupprimerMission efface une mission et ses documents.
func (a *App) SupprimerMission(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	m := trouverMission(d, id)
	if m == nil {
		return errors.New("mission introuvable")
	}
	if _, err := a.modifiable(m.Annee); err != nil {
		return err
	}
	l, err := a.base.SupprimerMission(id)
	if err == nil {
		a.effacerFichiers(l)
	}
	return err
}
