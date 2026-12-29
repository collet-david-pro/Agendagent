package pdf

import (
	"fmt"
	"sort"
	"strings"

	"agendagent/internal/base"
	"agendagent/internal/metier"
)

// Mention figure sur les ordres de mission sans rattrapage.
const Mention = "Cette mission est réalisée sur le temps de travail. Sauf indication contraire du supérieur hiérarchique direct, elle n'est pas effectuée en dehors des horaires de l'agent et n'ouvre pas droit à récupération d'heures."

// OrdreMission dessine l'ordre de mission, commun à tous ses agents.
func OrdreMission(c *Contexte, m *metier.Mission, s base.Signataire) ([]byte, error) {
	d := nouveau(c, "P", "Ordre de mission")
	d.e = c.etab(m.Etab)
	numero := fmt.Sprintf("N° %s/%02d", c.An.Libelle(), m.Numero)
	d.ajuster(func(d *doc) float64 {
		k := d.k
		x, l := marge+4, d.l-2*marge-8
		y := d.tete("Ordre de mission", numero) + 4*k
		intro := "La mission suivante est confiée à :"
		if s.Nom != "" {
			intro = s.Nom
			if s.Fonction != "" {
				intro += ", " + minuscule(s.Fonction)
			}
			intro += ", confie la mission suivante à :"
		}
		y = d.para(x, y, l, intro, 11*k, false, encre) + 3*k

		// Les agents, en étiquettes.
		px := x
		for _, id := range m.Agents {
			a := c.D.Agent(id)
			if a == nil {
				continue
			}
			d.police(10*k, true, encre)
			w := d.GetStringWidth(a.NomComplet())
			d.police(9*k, false, gris)
			wf := d.GetStringWidth(a.Fonction)
			if px > x && px+w+wf+9*k > x+l {
				px, y = x, y+10*k
			}
			d.cadre(px, y, w+wf+9*k, 8*k, 2, trait, &fond)
			d.txt(px+3*k, y+1.9*k, w+1, a.NomComplet(), 10*k, true, encre, "L")
			d.txt(px+w+5.5*k, y+2.1*k, wf+1, a.Fonction, 9*k, false, gris, "L")
			px += w + wf + 12*k
		}
		y += 14 * k

		haut := y
		y += 6 * k
		y = d.para(x+6*k, y, l-12*k, m.Titre, 15*k, true, encre) + 2*k
		if m.Detail != "" {
			y = d.para(x+6*k, y, l-12*k, m.Detail, 11*k, false, encre) + 2*k
		}
		y += 3 * k
		champ := func(nom, val string) {
			if val == "" {
				return
			}
			d.txt(x+6*k, y, 34*k, nom, 10.5*k, false, gris, "L")
			y = d.para(x+42*k, y, l-48*k, val, 10.5*k, false, encre) + 1.6*k
		}
		periode := "Le " + metier.DateLongue(m.Debut)
		if m.Echeance != m.Debut {
			periode = "Du " + metier.DateLongue(m.Debut) + " au " + metier.DateLongue(m.Echeance)
		}
		champ("Période", periode)
		if m.H1 >= 0 {
			h := "De " + metier.Heure(m.H1) + " à " + metier.Heure(m.H2)
			if m.H2 > 1440 {
				h += " le lendemain"
			}
			if m.Echeance != m.Debut {
				h += ", le " + metier.DateCourte(m.Debut)
			}
			champ("Horaires", h)
		}
		champ("Fréquence", m.Frequence)
		if m.Temps != "" {
			champ("Temps prévu", m.Temps+", à titre indicatif")
		}
		champ("Précisions", m.Libre)
		y += 3 * k
		d.cadre(x, haut, l, y-haut, 3, trait, nil)
		y += 6 * k

		texte := Mention
		if m.Rattrapage {
			texte = "Cette mission ouvre droit à la récupération des heures faites en dehors des horaires habituels."
			if m.Coef != metier.CoefNormal {
				texte += " Chaque heure compte pour " + metier.CoefTexte(m.Coef) + "."
			}
			if m.H1 >= 0 {
				var g []string
				for _, id := range m.Agents {
					if a := c.D.Agent(id); a != nil {
						if n := c.D.HorsHoraires(id, m.Debut, m.H1, m.H2); n > 0 {
							t := a.NomComplet() + " : " + metier.Duree(n)
							if m.Coef != metier.CoefNormal {
								t += ", comptées " + metier.Duree(metier.Majorer(n, m.Coef))
							}
							g = append(g, t)
						}
					}
				}
				if len(g) > 0 {
					texte += "\n" + strings.Join(g, " ; ") + "."
				}
			}
		}
		d.police(9.5*k, false, encre)
		h := float64(len(d.lignes(texte, l-10*k)))*ligne(9.5*k)*1.12 + 7*k
		d.boite(x, y, l, h, fond)
		d.para(x+5*k, y+3.5*k, l-10*k, texte, 9.5*k, false, encre)
		y += h + 8*k

		lieu := "Fait"
		if d.e.Ville != "" {
			lieu += " à " + d.e.Ville
		}
		d.txt(x, y, l, lieu+", le "+metier.DateCourte(c.Jour), 10.5*k, false, encre, "L")
		y += 8 * k
		// Signatures : le signataire puis chaque agent, deux par ligne.
		type sign struct{ nom, sous string }
		cases := []sign{{s.Nom, s.Fonction}}
		if s.Nom == "" {
			cases[0].nom = "Signature"
		}
		for _, id := range m.Agents {
			if a := c.D.Agent(id); a != nil {
				cases = append(cases, sign{a.NomComplet(), "Pris connaissance le"})
			}
		}
		lc, hc := (l-5)/2, 27*k
		for i, s := range cases {
			sx := x + float64(i%2)*(lc+5)
			if i > 0 && i%2 == 0 {
				y += hc + 4*k
			}
			d.cadre(sx, y, lc, hc, 2, trait, nil)
			d.txt(sx+3, y+2.5*k, lc-6, s.nom, 10*k, true, encre, "L")
			d.txt(sx+3, y+7.4*k, lc-6, s.sous, 9*k, false, gris, "L")
		}
		return y + hc
	})
	return d.octets()
}

// OptionsRH choisit le contenu du bilan pour la collectivité.
type OptionsRH struct {
	Du       string  `json:"du"`
	Au       string  `json:"au"`
	Agents   []int64 `json:"agents"`
	Horaires bool    `json:"horaires"` // annexe : emplois du temps
	Absences bool    `json:"absences"` // annexe : détail des absences
	Missions bool    `json:"missions"` // annexe : missions
}

type colonne struct {
	titre string
	l     float64 // part de la largeur
	cote  string
}

// BilanRH dessine la synthèse sur une page, puis les annexes demandées.
func BilanRH(c *Contexte, o OptionsRH) ([]byte, error) {
	d := nouveau(c, "L", "Bilan des agents")
	d.e = c.etab(c.Etab)
	pour := ""
	if d.e.Collectivite != "" {
		pour = ", " + d.e.Collectivite
	}
	periode := "Du " + metier.DateMoyenne(o.Du) + " au " + metier.DateMoyenne(o.Au)
	cols := []colonne{{"Agent", 40, "L"}, {"Statut", 38, "L"}, {"Semaine", 19, "R"}, {"À faire", 21, "R"}, {"Prévues", 21, "R"}, {"Déjà faites", 21, "R"}, {"Absences", 72, "L"}, {"Compteur", 29, "L"}, {"Missions", 16, "R"}}
	var suivante func() float64
	synthese := func(d *doc) float64 {
		y := d.tete("Bilan des agents"+pour, periode)
		lignes := make([][]string, 0, len(o.Agents))
		for _, id := range o.Agents {
			if a := c.D.Agent(id); a != nil {
				lignes = append(lignes, c.ligneRH(a, o, d.k < 0.8))
			}
		}
		y = d.tableau(cols, lignes, y, suivante)
		return d.para(marge, y+2, d.l-2*marge, "À faire et prévues : sur toute l'année "+c.An.Libelle()+". Déjà faites : sur la période, heures en plus et rattrapages compris, avec leur coefficient. Compteur : au "+metier.DateCourte(o.Au)+", remis à zéro le "+metier.DateCourte(c.An.Fin)+".", 7.5, false, gris)
	}
	// Une page tant que c'est lisible ; plusieurs pour les très grandes équipes.
	if d.k = d.reduction(synthese); d.k < 0.68 {
		d.k = 0.9
		suivante = func() float64 {
			d.fermerPage()
			d.page()
			return d.tete("Bilan des agents"+pour, periode+" (suite)")
		}
	}
	d.page()
	synthese(d)
	d.fermerPage()
	if o.Horaires {
		for _, id := range o.Agents {
			if a := c.D.Agent(id); a != nil && len(c.D.HorairesDe(id)) > 0 {
				d.page()
				d.semaineType(a)
				d.fermerPage()
			}
		}
	}
	d.k = 1
	if o.Absences {
		d.annexe("Détail des absences", periode, []colonne{{"Agent", 50, "L"}, {"Motif", 45, "L"}, {"Du", 25, "L"}, {"Au", 25, "L"}, {"Horaires", 35, "L"}, {"Heures", 22, "R"}, {"Rattrapage", 30, "L"}}, c.lignesAbsences(o, true), "Aucune absence sur la période.")
	}
	if o.Missions {
		d.annexe("Missions", periode, []colonne{{"N°", 12, "L"}, {"Mission", 85, "L"}, {"Agents", 80, "L"}, {"Début", 24, "L"}, {"Échéance", 24, "L"}, {"Temps prévu", 32, "L"}, {"État", 22, "L"}}, c.lignesMissions(func(m *metier.Mission) bool {
			if m.Debut > o.Au || m.Echeance < o.Du {
				return false
			}
			for _, a := range m.Agents {
				for _, b := range o.Agents {
					if a == b {
						return true
					}
				}
			}
			return false
		}), "Aucune mission sur la période.")
	}
	return d.octets()
}

func (c *Contexte) ligneRH(a *metier.Agent, o OptionsRH, grouper bool) []string {
	b := c.D.Bilan(a.ID, c.An, o.Au)
	s := c.D.Situation(a.ID, c.An)
	statut := ""
	if t := c.D.TypeAgent(s.Type); t != nil {
		statut = t.Nom
	}
	if s.Quotite != 100 && !b.SousContrat {
		statut += fmt.Sprintf(" %d %%", s.Quotite)
	}
	if ct := c.D.ContratUtile(a.ID, c.An, o.Au); ct != nil && b.SousContrat {
		statut += "\n~du " + metier.DateCourte(ct.Debut) + " au " + metier.DateCourte(ct.Fin)
	}
	fait := 0
	for _, x := range metier.Jours(o.Du, o.Au) {
		fait += c.D.Prevu(a.ID, x)
	}
	mvt, _ := c.D.Compteur(a.ID, metier.Annee{Debut: o.Du, Fin: c.An.Fin}, o.Au)
	fait += mvt

	var abs []string
	groupes, ordre := map[string][2]int{}, []string{}
	for _, x := range c.D.AbsencesDe(a.ID) {
		if x.Fin < o.Du || x.Debut > o.Au {
			continue
		}
		n := c.D.MinutesAbsence(x, o.Du, o.Au)
		t := x.Type + ", " + metier.DateCourte(x.Debut)
		if x.Debut != x.Fin {
			t = x.Type + ", du " + metier.DateCourte(x.Debut) + " au " + metier.DateCourte(x.Fin)
		}
		abs = append(abs, t+" ("+metier.Duree(n)+")")
		g, vu := groupes[x.Type]
		if !vu {
			ordre = append(ordre, x.Type)
		}
		groupes[x.Type] = [2]int{g[0] + 1, g[1] + n}
	}
	if grouper && len(abs) > len(ordre) {
		abs = nil
		for _, t := range ordre {
			abs = append(abs, fmt.Sprintf("%s : %s, %s", t, pluriel(groupes[t][0], "absence", "absences"), metier.Duree(groupes[t][1])))
		}
	}
	if len(abs) == 0 {
		abs = []string{"~Aucune"}
	}
	compteur := "À jour"
	if b.Solde > 0 {
		compteur = "On lui doit " + metier.Duree(b.Solde)
	} else if b.Solde < 0 {
		compteur = "Doit " + metier.Duree(-b.Solde)
	}
	n := 0
	for i := range c.D.Missions {
		m := &c.D.Missions[i]
		if m.Etat == metier.Annulee || m.Debut > o.Au || m.Echeance < o.Du {
			continue
		}
		for _, x := range m.Agents {
			if x == a.ID {
				n++
			}
		}
	}
	du := "~Non défini"
	if b.ADu {
		du = metier.Duree(b.Du)
	}
	return []string{"*" + a.NomComplet() + "\n~" + a.Fonction, statut, metier.Duree(b.Semaine), du, metier.Duree(b.Prevu), metier.Duree(fait), strings.Join(abs, "\n"), compteur, fmt.Sprint(n)}
}

// lignesAbsences liste les absences ; motifs dit s'il faut écrire leur nature.
func (c *Contexte) lignesAbsences(o OptionsRH, motifs bool) [][]string {
	var l [][]string
	for _, id := range o.Agents {
		a := c.D.Agent(id)
		if a == nil {
			continue
		}
		for _, x := range c.D.AbsencesDe(id) {
			if x.Fin < o.Du || x.Debut > o.Au || (!motifs && !x.Rattrapage) {
				continue
			}
			h, r, t := "Journée complète", "Sans", x.Type
			if x.Debut != x.Fin {
				h = "Journées complètes"
			}
			if x.Partielle() {
				h = metier.Heure(x.H1) + " à " + metier.Heure(x.H2)
			}
			if x.Rattrapage {
				r = "Avec"
			}
			if x.Type == metier.Recuperation {
				r = "Récupère"
			}
			if !motifs {
				t = "Absence"
			}
			l = append(l, []string{"*" + a.NomComplet(), t, metier.DateCourte(x.Debut), metier.DateCourte(x.Fin), h, metier.Duree(c.D.MinutesAbsence(x, o.Du, o.Au)), r})
		}
	}
	return l
}

// Etats donne le nom des états d'une mission.
var Etats = map[string]string{metier.AFaire: "À faire", metier.EnCours: "En cours", metier.Realisee: "Réalisée", metier.Annulee: "Annulée"}

func (c *Contexte) lignesMissions(garder func(*metier.Mission) bool) [][]string {
	var l [][]string
	for i := range c.D.Missions {
		m := &c.D.Missions[i]
		if m.Annee != c.An.Debut || !garder(m) {
			continue
		}
		var noms []string
		for _, id := range m.Agents {
			if a := c.D.Agent(id); a != nil {
				noms = append(noms, a.NomComplet())
			}
		}
		l = append(l, []string{fmt.Sprint(m.Numero), "*" + m.Titre, strings.Join(noms, ", "), metier.DateCourte(m.Debut), metier.DateCourte(m.Echeance), m.Temps, Etats[m.Etat]})
	}
	return l
}

// annexe ajoute un tableau, sur autant de pages qu'il faut.
func (d *doc) annexe(titre, sous string, cols []colonne, lignes [][]string, vide string) {
	d.page()
	y := d.tete(titre, sous)
	if len(lignes) == 0 {
		d.txt(marge, y+2, 150, vide, 10, false, gris, "L")
	} else {
		d.tableau(cols, lignes, y, func() float64 {
			d.fermerPage()
			d.page()
			return d.tete(titre+" (suite)", sous)
		})
	}
	d.fermerPage()
}

// tableau dessine un tableau. Dans une case, « * » en tête d'une ligne met en
// gras et « ~ » en gris. suivante ouvre une nouvelle page ; nil : une seule.
func (d *doc) tableau(cols []colonne, lignes [][]string, y float64, suivante func() float64) float64 {
	somme := 0.0
	for _, c := range cols {
		somme += c.l
	}
	k := (d.l - 2*marge) / somme
	t := 8.2 * d.k
	hl := ligne(t) * 1.15
	pad := 1.6
	tetes := func() {
		x := marge
		for _, c := range cols {
			d.txt(x+pad, y, c.l*k-2*pad, c.titre, 7.5, true, gris, c.cote)
			x += c.l * k
		}
		y += 5
		d.filet(marge, y, d.l-marge, y, 0.25, trait)
	}
	tetes()
	for _, l := range lignes {
		cases, n := make([][]string, len(cols)), 1
		for i, c := range cols {
			if i >= len(l) {
				break
			}
			for _, s := range strings.Split(l[i], "\n") {
				m, r := marque(s)
				d.police(t, m == "*", encre)
				for _, u := range d.lignes(r, c.l*k-2*pad) {
					cases[i] = append(cases[i], m+u)
				}
			}
			n = max(n, len(cases[i]))
		}
		h := float64(n)*hl + 2.4*d.k
		if suivante != nil && y+h > d.h-marge-8 {
			y = suivante()
			tetes()
		}
		x := marge
		for i, c := range cols {
			for j, s := range cases[i] {
				m, r := marque(s)
				coul := encre
				if m == "~" {
					coul = gris
				}
				d.txt(x+pad, y+1.2*d.k+float64(j)*hl, c.l*k-2*pad, r, t, m == "*", coul, c.cote)
			}
			x += c.l * k
		}
		y += h
		d.filet(marge, y, d.l-marge, y, 0.15, trait)
	}
	return y
}

func marque(s string) (string, string) {
	if s != "" && (s[0] == '*' || s[0] == '~') {
		return s[:1], s[1:]
	}
	return "", s
}

// Dossier dessine la fiche d'un agent qui part : coordonnées, horaires, heures
// de chaque année et missions. Ses documents sont ajoutés par l'appelant. Les
// motifs d'absence n'y figurent pas.
func Dossier(c *Contexte, a *metier.Agent) ([]byte, error) {
	d := nouveau(c, "P", "Dossier de "+a.NomComplet())
	d.e = c.etab(a.Etab)
	d.page()
	y := d.tete("Dossier de "+a.NomComplet(), a.Fonction) + 2
	champ := func(nom, val string) {
		if val == "" {
			val = "Non renseigné"
		}
		d.txt(marge, y, 45, nom, 9.5, false, gris, "L")
		y = d.para(marge+48, y, d.l-2*marge-48, val, 9.5, false, encre) + 1.4
	}
	champ("Adresse mail", a.Mail)
	champ("Téléphone", a.Tel)
	champ("Établissement", d.e.Nom)
	if a.Arrivee != "" {
		champ("Arrivée", metier.DateMoyenne(a.Arrivee))
	}
	if a.Depart != "" {
		champ("Départ", metier.DateMoyenne(a.Depart))
	}
	titre := func(s string) {
		y += 5
		d.txt(marge, y, 150, s, 12, true, encre, "L")
		y += 8
	}
	suite := func() float64 {
		d.fermerPage()
		d.page()
		return d.tete("Dossier de "+a.NomComplet(), "Suite")
	}
	titre("Heures, année par année")
	var l [][]string
	for _, an := range c.D.Annees {
		if an.Debut > max(c.Jour, a.Depart) {
			continue
		}
		b := c.D.Bilan(a.ID, an, min(an.Fin, c.Jour))
		if b.Prevu == 0 && b.Solde == 0 {
			continue
		}
		statut, s := "", c.D.Situation(a.ID, an)
		if t := c.D.TypeAgent(s.Type); t != nil {
			statut = t.Nom
			if !t.Contrat {
				statut += fmt.Sprintf(" %d %%", s.Quotite)
			}
		}
		solde := "À jour"
		if b.Solde > 0 {
			solde = "Heures dues à l'agent : " + metier.Duree(b.Solde)
		} else if b.Solde < 0 {
			solde = "Heures dues par l'agent : " + metier.Duree(-b.Solde)
		}
		du := "~Non défini"
		if b.ADu {
			du = metier.Duree(b.Du)
		}
		l = append(l, []string{"*" + an.Libelle(), statut, du, metier.Duree(b.Prevu), metier.Duree(b.Fait), solde})
	}
	y = d.tableau([]colonne{{"Année", 24, "L"}, {"Statut", 36, "L"}, {"À faire", 26, "R"}, {"Prévues", 26, "R"}, {"Déjà faites", 26, "R"}, {"Compteur", 62, "L"}}, l, y, suite)

	if ct := c.D.ContratsDe(a.ID); len(ct) > 0 {
		titre("Contrats")
		l = nil
		for _, x := range ct {
			l = append(l, []string{metier.DateCourte(x.Debut), metier.DateCourte(x.Fin), metier.Duree(x.Semaine), metier.Duree(x.Vacances)})
		}
		y = d.tableau([]colonne{{"Du", 30, "L"}, {"Au", 30, "L"}, {"Par semaine de cours", 45, "R"}, {"Par semaine de vacances", 45, "R"}}, l, y, suite)
	}

	type mission struct {
		m  *metier.Mission
		an string
	}
	var ms []mission
	for i := range c.D.Missions {
		m := &c.D.Missions[i]
		for _, x := range m.Agents {
			if x == a.ID {
				an, _ := c.D.AnneeDe(m.Annee)
				ms = append(ms, mission{m, an.Libelle()})
			}
		}
	}
	if len(ms) > 0 {
		sort.SliceStable(ms, func(i, j int) bool { return ms[i].m.Debut < ms[j].m.Debut })
		if y > d.h-60 {
			y = suite()
		}
		titre("Missions")
		l = nil
		for _, x := range ms {
			l = append(l, []string{fmt.Sprintf("%s/%02d", x.an, x.m.Numero), "*" + x.m.Titre, metier.DateCourte(x.m.Debut), metier.DateCourte(x.m.Echeance), Etats[x.m.Etat]})
		}
		d.tableau([]colonne{{"N°", 28, "L"}, {"Mission", 85, "L"}, {"Début", 24, "L"}, {"Échéance", 24, "L"}, {"État", 22, "L"}}, l, y, suite)
	}
	d.fermerPage()
	un, err := d.octets()
	if err != nil || len(c.D.HorairesDe(a.ID)) == 0 {
		return un, err
	}
	deux, err := EmploiDuTemps(c, []int64{a.ID})
	if err != nil {
		return nil, err
	}
	trois, err := Annuel(c, []int64{a.ID})
	if err != nil {
		return nil, err
	}
	return Reunir([][]byte{un, deux, trois})
}

// Simple dessine une page de texte, pour les documents de la démonstration.
func Simple(c *Contexte, titre, sous string, textes []string) ([]byte, error) {
	d := nouveau(c, "P", titre)
	d.page()
	y := d.tete(titre, sous) + 6
	for _, t := range textes {
		y = d.para(marge+4, y, d.l-2*marge-8, t, 11, false, encre) + 5
	}
	d.fermerPage()
	return d.octets()
}
