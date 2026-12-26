// Package demo remplit une base avec un collège inventé, pour découvrir
// l'application et pour les essais. Personnes et établissement sont FICTIFS ;
// seul le calendrier 2026-2027 de la zone B est réel.
package demo

import (
	"strconv"
	"strings"

	"agendagent/internal/base"
	"agendagent/internal/calendrier"
	"agendagent/internal/metier"
)

// Dates simulées du mode démonstration.
const (
	Jour   = "2027-01-14" // une journée d'hiver avec des absences
	Juin   = "2027-06-03" // les rappels de fin d'année
	Minute = 10*60 + 15   // l'heure affichée
)

// An est l'année de la démonstration.
var An = metier.Annee{Debut: "2026-09-01", Fin: "2027-08-31"}

type agent struct {
	prenom, nom, role, couleur string
	quotite                    int
	std, mercredi, perm        string
	jours                      map[int]string // jours différents (0 = lundi)
}

var agents = []agent{
	{"Karim", "Benali", "Opérateur principal", "#2563eb", 100, "07:00-11:45 maintenance,11:45-12:30 repas,12:30-16:15 maintenance", "07:00-12:00 maintenance,12:00-13:00 repas,13:00-16:00 accueil", "maintenance", nil},
	{"Sylvie", "Marchand", "Cheffe de cuisine", "#ea580c", 100, "06:30-11:00 restauration S,11:00-11:30 repas,11:30-15:45 restauration S", "07:00-11:00 restauration S,11:00-11:30 repas,11:30-14:30 restauration S", "entretien S", nil},
	{"Thomas", "Vasseur", "Second de cuisine", "#0d9488", 100, "07:00-11:15 restauration S,11:15-11:45 repas,11:45-16:15 restauration S", "07:00-11:00 restauration S,11:00-11:30 repas,11:30-14:30 restauration S", "entretien S", nil},
	{"Nadia", "Ferrand", "Agent d'accueil", "#c026d3", 100, "07:30-12:15 accueil,12:15-13:00 repas,13:00-18:00 accueil", "07:30-11:00 accueil", "accueil", nil},
	{"Isabelle", "Costa", "Agent polyvalent", "#65a30d", 100, "06:00-11:00 entretien A,11:00-11:30 repas,11:30-13:45 restauration S,13:45-14:45 entretien A", "06:00-11:00 entretien A,11:00-11:30 repas,11:30-14:30 entretien E", "entretien A", nil},
	{"Patrick", "Lenoir", "Agent polyvalent", "#e11d48", 100, "06:00-11:30 entretien B,11:30-12:00 repas,12:00-14:00 restauration S,14:00-15:00 entretien B", "06:00-11:30 entretien B,11:30-12:00 repas,12:00-14:30 entretien B", "entretien B", map[int]string{1: "06:00-11:30 entretien A+B,11:30-12:00 repas,12:00-14:00 restauration S,14:00-15:00 entretien B"}},
	{"Fatou", "Diallo", "Agent polyvalent", "#0891b2", 100, "06:00-11:00 entretien C,11:00-11:30 repas,11:30-13:45 restauration S,13:45-15:00 entretien C", "06:00-11:00 entretien C,11:00-11:30 repas,11:30-14:30 entretien C", "entretien C", map[int]string{4: "06:00-11:00 entretien C,11:00-11:30 repas,11:30-13:45 restauration S,13:45-15:00 entretien E"}},
	{"Hugo", "Morel", "Agent polyvalent", "#a16207", 80, "06:30-11:15 entretien E+A,11:15-12:00 repas,12:00-14:00 restauration S,14:00-15:30 entretien A", "08:00-15:00 ext", "entretien A", nil},
	{"Monique", "Delattre", "Agent polyvalent", "#64748b", 100, "06:00-11:00 entretien D,11:00-11:30 repas,11:30-13:45 restauration S,13:45-14:45 entretien D", "06:00-11:00 entretien D,11:00-11:30 repas,11:30-14:30 entretien D", "entretien D", nil},
	{"Julie", "Renard", "Agent polyvalent", "#7c3aed", 100, "06:00-11:00 entretien D,11:00-11:30 repas,11:30-13:30 restauration S,13:30-14:00 entretien D", "06:00-11:00 entretien D", "entretien D", nil},
	{"Olivier", "Caron", "Agent polyvalent", "#15803d", 100, "13:00-19:00 entretien C+E", "08:00-12:00 entretien E", "entretien C", nil},
}

// Numéros des agents ci-dessus, dans l'ordre.
const (
	karim = iota
	sylvie
	thomas
	nadia
	isabelle
	patrick
	fatou
	hugo
	monique
	julie
	olivier
)

var lieux = []struct {
	batiment, etage string
	salles          string // nom/catégorie, séparés par des virgules
}{
	{"Bâtiment principal", "Rez-de-chaussée", "Hall/Couloir,Loge/Bureau,Secrétariat/Bureau,Bureau principal/Bureau,Bureau gestion/Bureau,CDI/Autre,Salle des professeurs/Autre,Sanitaires élèves RDC/Sanitaire"},
	{"Bâtiment principal", "1er étage", "Salle 101/Salle de classe,Salle 102/Salle de classe,Salle 103/Salle de classe,Salle 104/Salle de classe,Labo sciences/Salle de classe,Couloir 1er/Couloir,Sanitaires 1er/Sanitaire"},
	{"Bâtiment principal", "2e étage", "Salle 201/Salle de classe,Salle 202/Salle de classe,Salle 203/Salle de classe,Salle 204/Salle de classe,Salle informatique/Salle de classe,Couloir 2e/Couloir,Sanitaires 2e/Sanitaire"},
	{"Demi-pension", "Rez-de-chaussée", "Cuisine/Autre,Self/Autre,Plonge/Autre,Sanitaires self/Sanitaire"},
	{"Gymnase et extérieurs", "Plain-pied", "Gymnase/Autre,Vestiaires/Sanitaire,Cour/Extérieur,Parking/Extérieur,Atelier OP/Autre"},
}

var secteurs = [][3]string{
	{"A", "1er étage", "Salle 101,Salle 102,Salle 103,Salle 104,Labo sciences,Couloir 1er,Sanitaires 1er"},
	{"B", "2e étage", "Salle 201,Salle 202,Salle 203,Salle 204,Salle informatique,Couloir 2e,Sanitaires 2e"},
	{"C", "Rez-de-chaussée", "Hall,CDI,Salle des professeurs,Sanitaires élèves RDC"},
	{"D", "Gymnase et extérieurs", "Gymnase,Vestiaires,Cour,Parking"},
	{"E", "Administration", "Secrétariat,Bureau principal,Bureau gestion"},
	{"S", "Demi-pension", "Cuisine,Self,Plonge,Sanitaires self"},
}

var titulaires = []int{karim, sylvie, thomas, nadia, isabelle, patrick, fatou, hugo, monique}

var permanences = []struct {
	dates string
	qui   []int
}{
	{"2026-10-19 2026-10-20", []int{karim, nadia, isabelle, patrick, fatou, hugo, olivier}},
	{"2026-10-30", []int{karim, nadia, sylvie, monique}},
	{"2026-12-21 2026-12-22", []int{karim, nadia, isabelle, patrick, hugo, julie}},
	{"2027-02-22 2027-02-23", []int{karim, sylvie, thomas, isabelle, fatou, nadia}},
	{"2027-03-05", []int{karim, patrick, hugo, monique}},
	{"2027-04-19 2027-04-20", []int{karim, patrick, fatou, hugo, monique, olivier}},
	{"2027-04-30", []int{nadia, isabelle, monique}},
	{"2027-07-05 2027-07-06 2027-07-07 2027-07-08 2027-07-09", append(titulaires[:9:9], olivier)},
	{"2027-07-12 2027-07-13", []int{karim, sylvie, isabelle, patrick, monique}},
	{"2027-08-23 2027-08-24", []int{karim, thomas, fatou, hugo, monique}},
	{"2027-08-25 2027-08-26 2027-08-27 2027-08-30 2027-08-31", append(titulaires[:9:9], olivier)},
}

var vacances = []metier.Vacances{
	{Nom: "Toussaint", Debut: "2026-10-17", Fin: "2026-11-01"}, {Nom: "Noël", Debut: "2026-12-19", Fin: "2027-01-03"},
	{Nom: "Hiver", Debut: "2027-02-20", Fin: "2027-03-07"}, {Nom: "Printemps", Debut: "2027-04-17", Fin: "2027-05-02"},
	{Nom: "Pont de l'Ascension", Debut: "2027-05-07", Fin: "2027-05-07"}, {Nom: "Été", Debut: "2027-07-03", Fin: "2027-08-31"},
}

var absences = []struct {
	agent      int
	debut, fin string
	heures     string
	genre      string
	rattrapage bool
}{
	{karim, "2026-10-08", "2026-10-08", "", "Formation", false},
	{karim, "2027-01-08", "2027-01-08", "14:15-16:15", metier.Recuperation, true},
	{sylvie, "2026-11-26", "2026-11-26", "13:00-15:45", "Rendez-vous médical", true},
	{thomas, "2027-01-14", "2027-01-14", "14:00-16:15", "Rendez-vous médical", true},
	{nadia, "2026-12-18", "2026-12-18", "16:00-18:00", metier.Recuperation, true},
	{isabelle, "2026-11-20", "2026-11-20", "", "Congé", true},
	{patrick, "2027-01-14", "2027-01-15", "", "Maladie", false},
	{fatou, "2026-12-17", "2026-12-17", "14:00-15:00", "Autre", true},
	{monique, "2026-11-02", "2027-01-31", "", "Maladie", false},
	{olivier, "2027-01-05", "2027-01-05", "13:00-16:00", "Autre", true},
}

var heuresPlus = []struct {
	agent   int
	date    string
	minutes int
	motif   string
}{
	{nadia, "2026-12-08", 180, "Réunion parents-professeurs"}, {sylvie, "2026-12-10", 120, "Repas de Noël"},
	{isabelle, "2026-12-03", 255, "Rattrapage"}, {isabelle, "2026-12-10", 240, "Rattrapage"}, {julie, "2026-12-10", 90, "Repas de Noël"},
}

var missions = []struct {
	metier.Mission
	qui    []int
	suivi  [2]string
	heures string
}{
	{metier.Mission{Titre: "Chercher le pain à la boulangerie", Detail: "Récupérer la commande de pain du self à la boulangerie du centre, avant 10 h, et la remettre à la cuisine.", Debut: "2026-09-01", Echeance: "2027-07-02", Frequence: "2 fois par semaine", Temps: "30 min par trajet", Libre: "Véhicule du collège (clés à la loge).", Etat: metier.EnCours}, []int{fatou}, [2]string{}, ""},
	{metier.Mission{Titre: "Fixer les bancs dans la cour", Detail: "Fixer au sol les 6 bancs livrés en décembre, côté préau. Vérifier la stabilité avant la remise en service.", Debut: "2027-01-11", Echeance: "2027-01-29", Temps: "6 h", Libre: "Perceuse et chevilles chimiques à l’atelier.", Etat: metier.EnCours}, []int{karim}, [2]string{"2027-01-12", "2 bancs posés sur 6."}, ""},
	{metier.Mission{Titre: "Remplacer les néons du gymnase", Detail: "Remplacer les tubes hors service par des tubes LED.", Debut: "2026-12-14", Echeance: "2027-01-08", Temps: "1 jour", Libre: "Échafaudage roulant.", Etat: metier.EnCours}, []int{karim, hugo}, [2]string{"2027-01-06", "En attente de la livraison des tubes."}, ""},
	{metier.Mission{Titre: "Installation des portes ouvertes", Detail: "Mise en place des grilles, tables et signalétique, puis accueil des familles.", Debut: "2026-12-05", Echeance: "2026-12-05", Temps: "4 h", Rattrapage: true, Etat: metier.Realisee}, []int{karim, nadia}, [2]string{}, "08:00-12:00"},
	{metier.Mission{Titre: "Grand nettoyage de la demi-pension", Detail: "Cuisine, self et plonge : nettoyage complet pendant les permanences des vacances d’hiver.", Debut: "2027-02-22", Echeance: "2027-02-23", Temps: "2 jours", Libre: "Monobrosse et produits dégraissants.", Etat: metier.AFaire}, []int{sylvie, thomas, isabelle, fatou}, [2]string{}, ""},
	{metier.Mission{Titre: "Déménager la salle 204", Detail: "Déplacement du mobilier vers la salle 101.", Debut: "2026-11-09", Echeance: "2026-11-20", Temps: "3 h", Etat: metier.Annulee}, []int{patrick}, [2]string{}, ""},
	{metier.Mission{Titre: "Installer les salles du brevet", Detail: "Disposer les tables en rang dans les salles 101 à 104, une table par élève.", Debut: "2027-06-07", Echeance: "2027-06-18", Temps: "1 jour", Libre: "Plan de salle au secrétariat.", Etat: metier.AFaire}, []int{patrick, hugo}, [2]string{}, ""},
}

// Remplir écrit la démonstration dans une base neuve.
func Remplir(b *base.Base) error {
	if err := b.Amorcer(An); err != nil {
		return err
	}
	if err := b.PoserParam("mise_en_place", ""); err != nil {
		return err
	}
	e := metier.Etablissement{Nom: "Collège des Tilleuls", Genre: "collège", Adresse: "12 avenue des Tilleuls, 00000 Villeneuve", Ville: "Villeneuve", Chef: "Mme Claire Fontaine, principale", Secretaire: "M. Alain Verdier, secrétaire général", Collectivite: "Conseil départemental", Academie: "Amiens", ZoneFeries: "metropole"}
	for j := range 7 {
		e.Jours = append(e.Jours, metier.JourOuverture{Ouvert: j < 5, Min: 360, Max: 1080})
	}
	if err := b.SauverEtab(&e); err != nil {
		return err
	}
	if err := b.RemplacerCalendrier(e.ID, An.Debut, An.Fin, vacances, calendrier.Feries("metropole", An.Debut, An.Fin), "2026-12-26"); err != nil {
		return err
	}
	if err := b.SauverSignataires([]base.Signataire{{Nom: "Alain Verdier", Fonction: "Secrétaire général"}, {Nom: "Claire Fontaine", Fonction: "Principale"}, {Nom: "Karim Benali", Fonction: "Agent-chef"}}); err != nil {
		return err
	}
	d, err := b.Donnees()
	if err != nil {
		return err
	}
	act := map[string]int64{"entretien": d.Activites[0].ID, "restauration": d.Activites[1].ID, "accueil": d.Activites[2].ID, "maintenance": d.Activites[3].ID, "repas": d.Activites[4].ID, "ext": d.Activites[5].ID}
	titulaire, contractuel := d.Types[0].ID, d.Types[1].ID

	sect, err := remplirLieux(b, e.ID)
	if err != nil {
		return err
	}
	plages := func(texte string) []metier.Plage { return lirePlages(texte, act, sect) }

	ids := make([]int64, len(agents))
	for i, a := range agents {
		p := metier.Agent{Nom: a.nom, Prenom: a.prenom, Fonction: a.role, Couleur: a.couleur, Etab: e.ID, Mail: strings.ToLower(a.prenom+"."+a.nom) + "@exemple.fr", Tel: "06 00 00 00 " + strconv.Itoa(101 + i)[1:]}
		s := metier.Situation{Annee: An.Debut, Type: titulaire, Quotite: a.quotite}
		if i >= julie {
			s.Type = contractuel
		}
		if err := b.SauverAgent(&p, s); err != nil {
			return err
		}
		ids[i] = p.ID
		h := metier.Horaires{Agent: p.ID, Debut: An.Debut, Semaine: make([][]metier.Plage, 7), Perm: plages("07:00-12:00 " + a.perm + ",12:00-13:00 repas,13:00-16:00 " + a.perm)}
		for j := range 7 {
			t := a.std
			if j == 2 {
				t = a.mercredi
			}
			if a.jours[j] != "" {
				t = a.jours[j]
			}
			if j > 4 {
				t = ""
			}
			h.Semaine[j] = plages(t)
		}
		if err := b.SauverHoraires(&h); err != nil {
			return err
		}
	}
	for _, c := range []metier.Contrat{
		{Agent: ids[julie], Debut: "2026-11-02", Fin: "2027-01-31", Semaine: 35 * 60, Vacances: 35 * 60, Remplace: ids[monique]},
		{Agent: ids[olivier], Debut: "2026-09-01", Fin: "2027-08-31", Semaine: 28 * 60, Vacances: 24 * 60},
	} {
		if err := b.SauverContrat(&c); err != nil {
			return err
		}
	}
	if err := b.PoserJourAgent(ids[fatou], "2027-01-19", plages("06:00-11:00 entretien A+C,11:00-11:30 repas,11:30-13:45 restauration S,13:45-15:00 entretien C"), false); err != nil {
		return err
	}
	for _, p := range permanences {
		if err := b.PoserJours(e.ID, strings.Fields(p.dates), metier.Permanence, choisir(ids, p.qui)); err != nil {
			return err
		}
	}
	for _, a := range absences {
		h1, h2 := creneau(a.heures)
		if err := b.SauverAbsence(&metier.Absence{Agent: ids[a.agent], Debut: a.debut, Fin: a.fin, H1: h1, H2: h2, Type: a.genre, Rattrapage: a.rattrapage}); err != nil {
			return err
		}
	}
	for _, p := range heuresPlus {
		if err := b.SauverPlus(&metier.HeuresPlus{Agent: ids[p.agent], Date: p.date, Minutes: p.minutes, Motif: p.motif}); err != nil {
			return err
		}
	}
	return remplirMissions(b, e.ID, ids)
}

func remplirMissions(b *base.Base, etab int64, ids []int64) error {
	sign, err := b.Signataires()
	if err != nil {
		return err
	}
	for _, x := range missions {
		m := x.Mission
		m.Annee, m.Etab, m.Agents, m.Signataire = An.Debut, etab, choisir(ids, x.qui), sign[0].ID
		m.H1, m.H2 = creneau(x.heures)
		if err := b.SauverMission(&m); err != nil {
			return err
		}
		if m.Etat == metier.Realisee && m.Rattrapage {
			gains := []metier.HeuresPlus{}
			for _, a := range m.Agents {
				gains = append(gains, metier.HeuresPlus{Agent: a, Date: m.Debut, Minutes: m.H2 - m.H1, Motif: m.Titre})
			}
			if err := b.PoserEtatMission(m.ID, m.Etat, gains); err != nil {
				return err
			}
		}
		if x.suivi[0] != "" {
			if err := b.AjouterNote(m.ID, x.suivi[0], x.suivi[1]); err != nil {
				return err
			}
		}
	}
	return nil
}

// remplirLieux crée les bâtiments, les salles et les secteurs.
func remplirLieux(b *base.Base, etab int64) (map[string]int64, error) {
	bat, salle, sect := map[string]int64{}, map[string]int64{}, map[string]int64{}
	for _, l := range lieux {
		if bat[l.batiment] == 0 {
			x := base.Batiment{Etab: etab, Nom: l.batiment}
			if err := b.SauverBatiment(&x); err != nil {
				return nil, err
			}
			bat[l.batiment] = x.ID
		}
		for _, s := range strings.Split(l.salles, ",") {
			nom, cat, _ := strings.Cut(s, "/")
			x := base.Salle{Batiment: bat[l.batiment], Etage: l.etage, Nom: nom, Categorie: cat}
			if err := b.SauverSalle(&x); err != nil {
				return nil, err
			}
			salle[nom] = x.ID
		}
	}
	for _, s := range secteurs {
		x := metier.Secteur{Etab: etab, Annee: An.Debut, Code: s[0], Nom: s[1], Actif: true}
		for _, n := range strings.Split(s[2], ",") {
			x.Salles = append(x.Salles, salle[n])
		}
		if err := b.SauverSecteur(&x); err != nil {
			return nil, err
		}
		sect[s[0]] = x.ID
	}
	return sect, nil
}

func choisir(ids []int64, qui []int) []int64 {
	r := make([]int64, len(qui))
	for i, q := range qui {
		r[i] = ids[q]
	}
	return r
}

// lirePlages lit « 06:00-11:00 entretien A+B,11:00-11:30 repas ».
func lirePlages(texte string, act, sect map[string]int64) []metier.Plage {
	l := []metier.Plage{}
	if texte == "" {
		return l
	}
	for _, t := range strings.Split(texte, ",") {
		m := strings.Fields(t)
		p := metier.Plage{Act: act[m[1]], Sect: []int64{}}
		p.D, p.F = creneau(m[0])
		if len(m) > 2 {
			for _, s := range strings.Split(m[2], "+") {
				p.Sect = append(p.Sect, sect[s])
			}
		}
		l = append(l, p)
	}
	return l
}

// creneau lit « 08:00-12:00 » ; vide donne -1, -1.
func creneau(t string) (int, int) {
	d, f, ok := strings.Cut(t, "-")
	if !ok {
		return -1, -1
	}
	min := func(s string) int {
		h, m, _ := strings.Cut(s, ":")
		a, _ := strconv.Atoi(h)
		b, _ := strconv.Atoi(m)
		return a*60 + b
	}
	return min(d), min(f)
}
