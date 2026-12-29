package metier

import "testing"

// equipe : un lycée ouvert du lundi au vendredi, une activité comptée (1) et un
// repas (2), un titulaire par an (1), un veilleur par semaine (2).
func equipe() *Donnees {
	d := &Donnees{
		Annees:    []Annee{{1, "2026-09-01", "2027-08-31"}, {2, "2027-09-01", "2028-08-31"}},
		Etabs:     []Etablissement{{ID: 1, Nom: "Lycée fictif"}, {ID: 2, Nom: "Annexe"}},
		Activites: []Activite{{ID: 1, Nom: "Veille", Comptee: true}, {ID: 2, Nom: "Repas"}},
		Types:     []TypeAgent{{ID: 1, Nom: "Titulaire"}, {ID: 2, Nom: "Hebdo"}, {ID: 3, Nom: "Contractuel", Contrat: true}},
		Volumes:   []Volume{{1, "2026-09-01", 96420, false}, {1, "2027-09-01", 90000, false}, {2, "2026-09-01", 2100, true}},
		Agents:    []Agent{{ID: 1, Nom: "Un", Etab: 1}, {ID: 2, Nom: "Deux", Etab: 1}, {ID: 3, Nom: "Trois", Etab: 1}},
		Situations: []Situation{
			{Agent: 1, Annee: "2026-09-01", Type: 1, Quotite: 80}, {Agent: 2, Annee: "2026-09-01", Type: 2, Quotite: 50},
			{Agent: 3, Annee: "2026-09-01", Type: 3, Quotite: 100},
		},
		Contrats: []Contrat{{ID: 1, Agent: 3, Debut: "2026-10-12", Fin: "2026-10-25", Semaine: 2100, Vacances: 600, Remplace: 1}},
		Vacances: []Vacances{{ID: 1, Etab: 1, Nom: "Toussaint", Debut: "2026-10-17", Fin: "2026-11-01"}},
		Pause:    Pause{20, 360, true},
	}
	for i := range d.Etabs {
		for j := range 7 {
			d.Etabs[i].Jours = append(d.Etabs[i].Jours, JourOuverture{j < 5, 360, 1440})
		}
	}
	nuit := make([][]Plage, 7)
	nuit[0] = []Plage{{D: 1320, F: 1800, Act: 1}} // lundi 22:00 à mardi 06:00
	nuit[5] = []Plage{{D: 480, F: 720, Act: 1}}   // samedi, jour de repos de l'établissement
	jour := make([][]Plage, 7)
	jour[0] = []Plage{{D: 480, F: 720, Act: 1}, {D: 720, F: 780, Act: 2}, {D: 780, F: 900, Act: 1, Etab: 2}}
	d.Horaires = []Horaires{{ID: 1, Agent: 1, Debut: "2026-09-01", Semaine: nuit}, {ID: 2, Agent: 2, Debut: "2026-09-01", Semaine: jour}, {ID: 3, Agent: 1, Debut: "2027-01-01", Semaine: jour}}
	d.PoserFerie(1, "2026-11-11", "11 novembre")
	d.Indexer()
	return d
}

func TestNuitEtSamedi(t *testing.T) {
	d := equipe()
	if n := d.Prevu(1, "2026-09-07"); n != 480 {
		t.Errorf("nuit du lundi : %d", n)
	}
	if l := d.PlagesVisibles(1, "2026-09-08"); len(l) != 1 || l[0].D != -120 || l[0].F != 360 {
		t.Errorf("fin de nuit du mardi : %+v", l)
	}
	if n := d.Prevu(1, "2026-09-12"); n != 240 {
		t.Errorf("samedi travaillé : %d", n)
	}
	if n := d.Prevu(1, "2026-10-24"); n != 0 {
		t.Errorf("samedi de vacances : %d", n)
	}
	if n := d.Prevu(1, "2027-01-04"); n != 360 {
		t.Errorf("nouvelle semaine type : %d", n)
	}
	// Une plage dans l'annexe suit le calendrier de l'annexe.
	if n := d.Prevu(2, "2026-10-19"); n != 120 {
		t.Errorf("annexe pendant les vacances du lycée : %d", n)
	}
}

func TestVolumes(t *testing.T) {
	d := equipe()
	if v, _ := d.VolumeAgent(1, d.Annees[0]); v != 77136 {
		t.Errorf("80 %% : %s", Duree(v))
	}
	if v, _ := d.VolumeAgent(1, d.Annees[1]); v != 72000 {
		t.Errorf("l'année suivante a son propre volume : %s", Duree(v))
	}
	// Contrat : cinq jours de cours à 7 h, cinq jours de vacances à 2 h.
	if v, ok := d.VolumeAgent(3, d.Annees[0]); !ok || v != 2700 {
		t.Errorf("contractuel : %s", Duree(v))
	}
	if v, ok := d.VolumeAgent(3, d.Annees[1]); ok {
		t.Errorf("aucun contrat l'année suivante : %s", Duree(v))
	}
	n := 0
	for _, x := range Jours("2026-09-01", "2027-08-31") {
		if JourSemaine(x) < 5 && !d.EnVacances(1, x) && x != "2026-11-11" {
			n++
		}
	}
	if v, _ := d.VolumeAgent(2, d.Annees[0]); v != n*210 {
		t.Errorf("mi-temps hebdomadaire : %s", Duree(v))
	}
	// Un férié travaillé redevient dû ; une saisie à la main remplace tout.
	d.Situations[0].AManuel, d.Situations[0].Manuel = true, 600
	if v, _ := d.VolumeAgent(1, d.Annees[0]); v != 600 {
		t.Errorf("saisi à la main : %s", Duree(v))
	}
}

func TestEquipeEtAbsences(t *testing.T) {
	d := equipe()
	if d.EnPoste(3, "2026-10-01") || !d.EnPoste(3, "2026-10-12") || d.Remplacant(1, "2026-10-12") == nil {
		t.Error("contrat et remplacement")
	}
	d.Agents[1].Depart = "2026-12-31"
	if d.EnPoste(2, "2027-01-01") || d.Prevu(2, "2027-01-04") != 0 {
		t.Error("agent parti")
	}
	d.Absences = []Absence{
		{ID: 1, Agent: 1, Debut: "2026-09-07", Fin: "2026-09-07", H1: 1380, H2: 1500, Rattrapage: true}, // 23:00 à 01:00
		{ID: 2, Agent: 1, Debut: "2027-01-04", Fin: "2027-01-11", H1: -1, H2: -1, Rattrapage: true},
		{ID: 3, Agent: 1, Debut: "2027-02-01", Fin: "2027-02-01", H1: -1, H2: -1},
	}
	d.Plus = []HeuresPlus{{Agent: 1, Date: "2026-09-10", Minutes: 200}, {Agent: 1, Date: "2025-09-10", Minutes: 999}}
	d.Indexer()
	if s, a := d.Compteur(1, d.Annees[0], "2027-01-05"); s != 200-120-360 || a != -360 {
		t.Errorf("compteur : %d, à venir %d", s, a)
	}
	d.Plus[0].Coef, d.Plus[1].Coef = 150, 150 // triés par date : 2025 puis 2026
	if s, _ := d.Compteur(1, d.Annees[0], "2027-01-05"); s != 300-120-360 {
		t.Errorf("compteur avec coefficient : %d", s)
	}
	if s, a := d.Compteur(1, d.Annees[1], "2027-01-05"); s != 0 || a != 0 {
		t.Errorf("remis à zéro au 1er septembre : %d %d", s, a)
	}
	if n := d.HorsHoraires(1, "2027-01-04", 420, 840); n != 60+60 {
		t.Errorf("mission hors horaires : %d", n)
	}
	if l := d.Manques("2027-01-04", 1); len(l) != 1 || l[0].Couvert {
		t.Errorf("manques du lycée : %+v", l)
	}
}

func TestControles(t *testing.T) {
	d := equipe()
	if !d.PauseDue([]Plage{{D: 480, F: 840, Act: 1}}) || d.PauseDue([]Plage{{D: 480, F: 780, Act: 1}, {D: 780, F: 840, Act: 2}}) {
		t.Error("pause obligatoire")
	}
	if l := d.Depassements(&d.Agents[0], &d.Horaires[0]); len(l) != 1 || l[0].Jour != 0 {
		t.Errorf("dépassements : %+v", l)
	}
	for _, c := range []struct {
		l    []Plage
		bien bool
	}{
		{[]Plage{{D: 480, F: 720}, {D: 720, F: 780}}, true}, {[]Plage{{D: 480, F: 720}, {D: 700, F: 780}}, false},
		{[]Plage{{D: 480, F: 480}}, false}, {[]Plage{{D: 1320, F: 1800}}, true}, {[]Plage{{D: -60, F: 60}}, false},
	} {
		if (VerifierPlages(c.l) == "") != c.bien {
			t.Errorf("%+v : %q", c.l, VerifierPlages(c.l))
		}
	}
}

func TestCoefficient(t *testing.T) {
	for _, c := range []struct {
		minutes, coef, comptees int
		texte                   string
	}{{120, 100, 120, "1"}, {120, 125, 150, "1,25"}, {120, 150, 180, "1,5"}, {120, 50, 60, "0,5"}, {50, 125, 63, "1,25"}, {90, 200, 180, "2"}, {90, 133, 120, "1,33"}} {
		if n := Majorer(c.minutes, c.coef); n != c.comptees || CoefTexte(c.coef) != c.texte {
			t.Errorf("%d x %d : %d, %s", c.minutes, c.coef, n, CoefTexte(c.coef))
		}
	}
	if Majorer(75, 0) != 75 {
		t.Error("sans coefficient, une heure compte pour une heure")
	}
}
