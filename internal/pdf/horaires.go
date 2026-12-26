package pdf

import (
	"fmt"
	"sort"
	"strings"

	"agendagent/internal/metier"
)

// secteurs donne « A + B » ou « Secteur A + Secteur B ».
func (c *Contexte) secteurs(p metier.Plage, sep string) string {
	noms := map[int64]string{}
	for _, s := range c.D.SecteursAnnee(c.An) {
		noms[s.ID] = s.Code
	}
	var r []string
	for _, id := range p.Sect {
		if n := noms[id]; n != "" {
			r = append(r, n)
		}
	}
	return strings.Join(r, sep)
}

// libelle décrit une plage : « Entretien A + B », « Autre établissement »…
func (c *Contexte) libelle(a *metier.Agent, p metier.Plage) string {
	act := c.D.Activite(p.Act)
	if act == nil {
		return ""
	}
	t := act.Court
	if act.Genre == "" {
		if s := c.secteurs(p, " + "); s != "" {
			t += " " + s
		}
	}
	if p.Poste != "" {
		t += " (" + p.Poste + ")"
	}
	if e := c.D.Etab(p.Etab); e != nil && p.Etab != a.Etab {
		t += ", " + e.Nom
	}
	return t
}

// EmploiDuTemps dessine la semaine type, une page par agent.
func EmploiDuTemps(c *Contexte, agents []int64) ([]byte, error) {
	titre := "Emploi du temps"
	if a := c.D.Agent(agents[0]); len(agents) == 1 && a != nil {
		titre += " de " + a.NomComplet()
	}
	d := nouveau(c, "L", titre)
	for _, id := range agents {
		if a := c.D.Agent(id); a != nil {
			d.e = c.etab(a.Etab)
			d.page()
			d.semaineType(a)
			d.fermerPage()
		}
	}
	return d.octets()
}

func (c *Contexte) horaires(agent int64) *metier.Horaires {
	x := min(max(c.Jour, c.An.Debut), c.An.Fin)
	if h := c.D.HorairesAu(agent, x); h != nil {
		return h
	}
	for _, h := range c.D.HorairesDe(agent) { // commence plus tard dans l'année
		if h.Debut <= c.An.Fin {
			return h
		}
	}
	return &metier.Horaires{Semaine: make([][]metier.Plage, 7)}
}

// morceau est une plage telle que dessinée dans une colonne.
type morceau struct {
	metier.Plage
	suite bool // fin d'une nuit commencée la veille
	fin   int  // vraie heure de fin, même le lendemain
}

// colonnes répartit une semaine en sept journées de 0 h à 24 h, les plages de
// nuit débordant sur la colonne suivante.
func colonnes(sem [][]metier.Plage) [7][]morceau {
	var r [7][]morceau
	for j := 0; j < 7 && j < len(sem); j++ {
		for _, p := range sem[j] {
			fin := p.F
			if p.F > 1440 {
				q := p
				q.D, q.F = 0, p.F-1440
				r[(j+1)%7] = append(r[(j+1)%7], morceau{q, true, fin})
				p.F = 1440
			}
			r[j] = append(r[j], morceau{p, false, fin})
		}
	}
	return r
}

func (d *doc) semaineType(a *metier.Agent) {
	h := d.c.horaires(a.ID)
	total, pause := 0, false
	for _, l := range h.Semaine {
		total += d.c.D.Compte(l)
		pause = pause || d.c.D.PauseDue(l)
	}
	sous := "Emploi du temps " + d.c.An.Libelle()
	if a.Fonction != "" {
		sous += ", " + minuscule(a.Fonction)
	}
	haut := d.tete(a.NomComplet(), sous+", "+metier.Duree(total)+" par semaine")

	col := colonnes(h.Semaine)
	jours := []int{}
	d0, d1 := 1440, 0
	for j := range 7 {
		if j < 5 || len(col[j]) > 0 {
			jours = append(jours, j)
		}
		for _, p := range col[j] {
			d0, d1 = min(d0, p.D), max(d1, p.F)
		}
	}
	if d1 == 0 {
		d0, d1 = 7*60, 18*60
	}
	d0, d1 = d0/60*60, (d1+59)/60*60
	if d1-d0 < 480 {
		d1 = min(1440, d0+480)
		d0 = max(0, d1-480)
	}

	bas := d.h - marge - 7 - 11
	gx, gy := marge+11, haut+10
	lc, pm := (d.l-marge-gx)/float64(len(jours)), (bas-gy)/float64(d1-d0)
	d.cadre(marge, haut, d.l-2*marge, bas-haut, 2.5, trait, nil)
	for m := d0; m <= d1; m += 60 {
		y := gy + float64(m-d0)*pm
		if m < d1 {
			d.filet(gx, y, d.l-marge, y, 0.15, trait)
		}
		if m > d0 && m < d1 {
			d.txt(marge, y-1.6, 9.5, fmt.Sprintf("%d h", m/60), 7.5, false, gris, "R")
		}
	}
	coul := lireCouleur(a.Couleur)
	for i, j := range jours {
		x := gx + float64(i)*lc
		d.filet(x, haut, x, bas, 0.15, trait)
		d.txt(x, haut+1.2, lc, metier.Capitale(metier.JoursSemaine[j]), 10, true, encre, "C")
		duree := "Ne travaille pas"
		if n := d.c.D.Compte(h.Semaine[j]); n > 0 {
			duree = metier.Duree(n)
		} else if len(col[j]) > 0 {
			duree = "fin de nuit"
		}
		d.txt(x, haut+5.6, lc, duree, 7.5, false, gris, "C")
		for _, p := range col[j] {
			d.bloc(a, p, coul, x+0.8, gy+float64(p.D-d0)*pm+0.25, lc-1.6, float64(p.F-p.D)*pm-0.5)
		}
	}

	var t []string
	if pause {
		t = append(t, fmt.Sprintf("%d minutes de pause incluses par jour de %s ou plus.", d.c.D.Pause.Minutes, metier.Duree(d.c.D.Pause.Seuil)))
	}
	t = append(t, "Les repas ne sont pas comptés dans les heures.")
	if s := d.c.creneaux(h.Perm); s != "" {
		t = append(t, "Journée de permanence : "+s+".")
	}
	d.txt(marge, bas+2.2, d.l-2*marge, strings.Join(t, "   "), 8.5, false, encre, "L")
	d.txt(marge, bas+6.4, d.l-2*marge, d.c.legendeSecteurs(a, h), 7.5, false, gris, "L")
}

// creneaux écrit « 07:00 à 12:00 et 13:00 à 16:00 », sans les repas.
func (c *Contexte) creneaux(l []metier.Plage) string {
	var r []string
	for _, p := range l {
		if !c.D.Comptee(p) {
			continue
		}
		r = append(r, metier.Heure(p.D)+" à "+metier.Heure(p.F))
	}
	return strings.Join(r, " et ")
}

func (c *Contexte) legendeSecteurs(a *metier.Agent, h *metier.Horaires) string {
	vu := map[int64]bool{}
	for _, l := range append(append([][]metier.Plage{}, h.Semaine...), h.Perm) {
		for _, p := range l {
			for _, s := range p.Sect {
				vu[s] = true
			}
		}
	}
	var r []string
	for _, s := range c.D.SecteursAnnee(c.An) {
		if vu[s.ID] || (a == nil && (c.Etab == 0 || s.Etab == c.Etab)) {
			r = append(r, s.Code+" : "+s.Nom)
		}
	}
	return strings.Join(r, "     ")
}

// bloc dessine une plage dans la grille.
func (d *doc) bloc(a *metier.Agent, p morceau, coul rvb, x, y, l, h float64) {
	act := d.c.D.Activite(p.Act)
	if act == nil {
		act = &metier.Activite{Comptee: true}
	}
	if act.Comptee {
		d.boite(x, y, l, h, teinte(coul, 0.13))
		if act.Genre == "restauration" {
			d.hachures(x, y, l, h, 1.9, 0.35, teinte(coul, 0.3))
		}
		d.boite(x, y, 0.8, h, coul)
	} else {
		d.SetDashPattern([]float64{0.8, 0.8}, 0)
		d.SetDrawColor(gris.r, gris.v, gris.b)
		d.SetLineWidth(0.2)
		d.Rect(x, y, l, h, "D")
		d.SetDashPattern([]float64{}, 0)
	}
	nom, heures := act.Court, metier.Heure(p.D)+" à "+metier.Heure(p.fin)
	if p.suite {
		heures = "suite de la nuit, jusqu'à " + metier.Heure(p.F)
	}
	c := encre
	if !act.Comptee {
		c = gris
	}
	detail := d.c.secteurs(p.Plage, " + ")
	if detail != "" {
		detail = "Secteur " + detail
	}
	if p.Poste != "" {
		detail = strings.TrimPrefix(detail+", "+p.Poste, ", ")
	}
	if e := d.c.D.Etab(p.Etab); e != nil && p.Etab != a.Etab {
		detail = strings.TrimPrefix(detail+", "+e.Nom, ", ")
	}
	tx, tl := x+2, l-3
	if act.Genre == "restauration" && h >= 3.4 { // texte lisible sur les hachures
		d.police(8.5, true, c)
		w := d.GetStringWidth(nom)
		d.police(7.5, false, c)
		n := 1.0
		if h >= 7.6 {
			w, n = max(w, d.GetStringWidth(heures)), 2
			if h >= 11.5 && detail != "" {
				w, n = max(w, d.GetStringWidth(detail)), 3
			}
		} else {
			w += d.GetStringWidth(heures) + 2
		}
		d.boite(x+0.8, y+0.3, min(w+2.6, l-1), min(h-0.6, 3.8*n+0.5), teinte(coul, 0.13))
	}
	switch {
	case h < 3:
		return
	case h < 7.6:
		t := min(8.0, h*2)
		d.police(t, true, c)
		w := d.GetStringWidth(nom)
		d.txt(tx, y+(h-ligne(t))/2, tl, nom, t, true, c, "L")
		if tl-w > 12 {
			d.txt(tx+w+1.5, y+(h-ligne(t))/2, tl-w-1.5, heures, t-0.7, false, gris, "L")
		}
	default:
		d.txt(tx, y+0.7, tl, nom, 8.5, true, c, "L")
		d.txt(tx, y+4.5, tl, heures, 7.5, false, gris, "L")
		if h >= 11.5 {
			d.txt(tx, y+8.1, tl, detail, 7.5, false, gris, "L")
		}
	}
}

// Annuel dessine les jours travaillés et non travaillés, une page par agent.
// Les absences n'y figurent pas.
func Annuel(c *Contexte, agents []int64) ([]byte, error) {
	titre := "Calendrier annuel"
	if a := c.D.Agent(agents[0]); len(agents) == 1 && a != nil {
		titre += " de " + a.NomComplet()
	}
	d := nouveau(c, "L", titre)
	for _, id := range agents {
		if a := c.D.Agent(id); a != nil {
			d.e = c.etab(a.Etab)
			d.page()
			d.calendrier(a)
			d.fermerPage()
		}
	}
	return d.octets()
}

func (d *doc) calendrier(a *metier.Agent) {
	c := d.c
	b := c.D.Bilan(a.ID, c.An, c.Jour)
	haut := d.tete("Calendrier annuel de "+a.NomComplet(), fmt.Sprintf("Du %s au %s : %s, dont %s, %s", metier.DateMoyenne(c.An.Debut), metier.DateMoyenne(c.An.Fin), pluriel(b.Jours+b.Permanences, "jour travaillé", "jours travaillés"), pluriel(b.Permanences, "permanence", "permanences"), metier.Duree(b.Prevu)))
	mois := []string{}
	for x := c.An.Debut; x <= c.An.Fin; x = metier.Plus(x, 1) {
		if m := x[:7]; len(mois) == 0 || mois[len(mois)-1] != m {
			mois = append(mois, m)
		}
	}
	lc := (d.l - 2*marge) / float64(len(mois))
	hc := (d.h - marge - 7 - 7 - haut - 6) / 31
	coul := lireCouleur(a.Couleur)
	travail, perm := teinte(coul, 0.16), teinte(coul, 0.5)
	for i, m := range mois {
		x := marge + float64(i)*lc
		t := metier.Jour(m + "-01")
		d.txt(x, haut, lc, metier.Capitale(metier.NomsMois[t.Month()-1])+" "+m[2:4], 8, true, encre, "C")
		for j := range 31 {
			u := t.AddDate(0, 0, j)
			if u.Month() != t.Month() {
				break
			}
			jour := metier.Texte(u)
			if !c.An.Contient(jour) {
				continue
			}
			y := haut + 6 + float64(j)*hc
			f, texte := fond, ""
			type1 := c.D.TypeJour(a.Etab, jour)
			n := c.D.Prevu(a.ID, jour)
			switch {
			case n > 0 && c.permanence(a, jour):
				f, texte = perm, court(n)
			case n > 0:
				f, texte = travail, court(n)
			case type1.Type == metier.Ferie:
				f, texte = blanc, "férié"
			}
			d.boite(x+0.2, y+0.15, lc-0.4, hc-0.3, f)
			if type1.Type == metier.Ferie && n == 0 {
				d.SetDrawColor(gris.r, gris.v, gris.b)
				d.SetLineWidth(0.15)
				d.Rect(x+0.3, y+0.25, lc-0.6, hc-0.5, "D")
			}
			cj := gris
			if n > 0 {
				cj = encre
			}
			yy := y + (hc-ligne(7))/2
			d.txt(x+0.8, yy, lc/2, "LMMJVSD"[metier.JourSemaine(jour):metier.JourSemaine(jour)+1]+" "+fmt.Sprint(j+1), 7, false, cj, "L")
			d.txt(x+lc*0.4, yy, lc*0.6-1, texte, 7, n > 0, cj, "R")
		}
	}
	y := d.h - marge - 7 - 5
	x := marge
	for _, l := range []struct {
		t string
		c rvb
		b bool
	}{{"Travaille", travail, false}, {"Permanence", perm, false}, {"Ne travaille pas", fond, false}, {"Férié", blanc, true}} {
		d.boite(x, y, 5, 3.2, l.c)
		if l.b {
			d.SetDrawColor(gris.r, gris.v, gris.b)
			d.Rect(x, y, 5, 3.2, "D")
		}
		d.txt(x+6.5, y, 40, l.t, 8, false, gris, "L")
		d.police(8, false, gris)
		x += 13 + d.GetStringWidth(l.t)
	}
}

// permanence dit si l'agent vient ce jour-là pour une permanence.
func (c *Contexte) permanence(a *metier.Agent, x string) bool {
	for _, p := range c.D.PlagesJour(a.ID, x) {
		e := p.Etab
		if e == 0 {
			e = a.Etab
		}
		if c.D.Comptee(p) && c.D.TypeJour(e, x).Type == metier.Permanence {
			return true
		}
	}
	return false
}

// court écrit « 8h30 » pour les petites cases.
func court(m int) string {
	if m%60 == 0 {
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh%02d", m/60, m%60)
}

func pluriel(n int, un, des string) string {
	if n < 2 {
		return fmt.Sprintf("%d %s", n, un)
	}
	return fmt.Sprintf("%d %s", n, des)
}

func minuscule(s string) string {
	for i, r := range s {
		return strings.ToLower(string(r)) + s[i+len(string(r)):]
	}
	return s
}

// Equipe dessine la semaine de tous les agents sur une page : la semaine type
// (lundi vide) ou une semaine réelle, avec fériés et permanences. Les absences
// n'y figurent pas.
func Equipe(c *Contexte, lundi string) ([]byte, error) {
	d := nouveau(c, "L", "Planning de l'équipe")
	ref := lundi
	if ref == "" {
		ref = min(max(c.Jour, c.An.Debut), c.An.Fin)
	}
	type rang struct {
		a     *metier.Agent
		jours [7][]metier.Plage
	}
	var l []rang
	jours := []int{0, 1, 2, 3, 4}
	we := [7]bool{}
	for i := range c.D.Agents {
		a := &c.D.Agents[i]
		r := rang{a: a}
		vu := a.Etab == c.Etab || c.Etab == 0
		en := false
		for j := range 7 {
			if lundi != "" {
				r.jours[j] = c.D.PlagesJour(a.ID, metier.Plus(lundi, j))
				en = en || c.D.EnPoste(a.ID, metier.Plus(lundi, j))
			} else {
				en = en || c.D.EnPoste(a.ID, ref)
				r.jours[j] = c.horaires(a.ID).Semaine[j]
			}
			var t []metier.Plage
			for _, p := range r.jours[j] {
				if c.Etab == 0 || p.Etab == c.Etab || (p.Etab == 0 && a.Etab == c.Etab) {
					t = append(t, p)
				}
			}
			r.jours[j] = t
			vu = vu || len(t) > 0
		}
		if !vu || !en {
			continue
		}
		for j := 5; j < 7; j++ {
			we[j] = we[j] || len(r.jours[j]) > 0
		}
		l = append(l, r)
	}
	for j := 5; j < 7; j++ {
		if we[j] {
			jours = append(jours, j)
		}
	}
	sous := "Semaine type, année " + c.An.Libelle()
	if lundi != "" {
		sous = "Semaine du " + metier.DateMoyenne(lundi) + " au " + metier.DateMoyenne(metier.Plus(lundi, 6))
	}
	dessin := func(d *doc) float64 {
		y := d.tete("Planning de l'équipe", sous)
		t := 8 * d.k
		hl := ligne(t) * 1.12
		la := d.l * 0.135
		lc := (d.l - 2*marge - la) / float64(len(jours))
		d.txt(marge+2.5, y, la, "Agent", 8, true, gris, "L")
		for i, j := range jours {
			n := metier.Capitale(metier.JoursSemaine[j])
			if lundi != "" {
				x := metier.Plus(lundi, j)
				n += " " + x[8:10] + "/" + x[5:7]
				if d.l < d.h {
					n = n[:2] + x[8:10] + "/" + x[5:7]
				}
				switch i := c.D.TypeJour(d.e.ID, x); i.Type {
				case metier.Ferie:
					n += " (férié)"
				case metier.Permanence:
					n += " (permanence)"
				}
			}
			d.txt(marge+la+float64(i)*lc+1.8, y, lc-2, n, 8, true, gris, "L")
		}
		y += 5
		haut := y
		for _, r := range l {
			n := 2
			for _, j := range jours {
				n = max(n, len(comptees(c, r.jours[j])))
			}
			h := float64(n)*hl + 1.8*d.k
			d.filet(marge, y, d.l-marge, y, 0.15, trait)
			d.boite(marge, y+0.3, 1.2, h-0.6, lireCouleur(r.a.Couleur))
			d.txt(marge+2.5, y+0.8*d.k, la-3, r.a.NomComplet(), t+0.8, true, encre, "L")
			d.txt(marge+2.5, y+0.8*d.k+hl*1.1, la-3, r.a.Fonction, t-0.4, false, gris, "L")
			for i, j := range jours {
				x := marge + la + float64(i)*lc + 1.8
				ps := comptees(c, r.jours[j])
				if len(ps) == 0 {
					d.txt(x, y+0.8*d.k, lc-2.4, "Ne travaille pas", t, false, gris, "L")
				}
				for k, p := range ps {
					yy := y + 0.8 + float64(k)*hl
					heures := metier.Heure(p.D) + " à " + metier.Heure(p.F)
					d.txt(x, yy, lc, heures, t, true, encre, "L")
					w := d.GetStringWidth(heures) + 1.2
					lib := c.libelle(r.a, p)
					if act := c.D.Activite(p.Act); act != nil && act.Genre == "exterieur" {
						lib = "Autre étab."
					}
					d.txt(x+w, yy, lc-2.4-w, lib, t, false, encre, "L")
				}
			}
			y += h
		}
		d.filet(marge, y, d.l-marge, y, 0.15, trait)
		for i := range jours {
			d.filet(marge+la+float64(i)*lc, haut, marge+la+float64(i)*lc, y, 0.15, trait)
		}
		if len(l) == 0 {
			d.txt(marge, y+3, 150, "Aucun agent pour cette semaine.", 10, false, gris, "L")
		}
		return d.para(marge, y+2, d.l-2*marge, c.legendeSecteurs(nil, &metier.Horaires{}), 7.5, false, gris)
	}
	// Une grande équipe se lit mieux en hauteur.
	if k := d.reduction(dessin); k < 0.72 {
		if p := nouveau(c, "P", "Planning de l'équipe"); p.reduction(dessin) > k {
			d = p
		}
	}
	d.ajuster(dessin)
	return d.octets()
}

// comptees retire les repas d'un planning d'équipe.
func comptees(c *Contexte, l []metier.Plage) []metier.Plage {
	var r []metier.Plage
	for _, p := range l {
		if a := c.D.Activite(p.Act); a == nil || a.Genre != "repas" {
			r = append(r, p)
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].D < r[j].D })
	return r
}
