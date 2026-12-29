package base

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"agendagent/internal/metier"
)

var cle = bytes.Repeat([]byte{3}, 32)

func ouvrir(t *testing.T) (*Base, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "Données d'été #1.db")
	b, err := Ouvrir(p, cle)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fermer() })
	return b, p
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// monter crée une petite équipe et rend l'établissement et l'agent.
func monter(t *testing.T, b *Base) (metier.Etablissement, metier.Agent) {
	t.Helper()
	ok(t, b.Amorcer(metier.Annee{Debut: "2026-09-01", Fin: "2027-08-31"}))
	e := metier.Etablissement{Nom: "Collège fictif", Genre: "collège", ZoneFeries: "metropole", Jours: make([]metier.JourOuverture, 7)}
	ok(t, b.SauverEtab(&e))
	a := metier.Agent{Nom: "Dupont", Prenom: "Zoé", Couleur: "#112233", Etab: e.ID}
	ok(t, b.SauverAgent(&a, metier.Situation{Annee: "2026-09-01", Type: 1, Quotite: 100}))
	return e, a
}

func TestChiffrement(t *testing.T) {
	b, p := ouvrir(t)
	monter(t, b)
	ok(t, b.Verifier())
	copie := filepath.Join(filepath.Dir(p), "copie d'été.db")
	ok(t, b.Copier(copie))
	for _, f := range []string{p, copie} {
		o, err := os.ReadFile(f)
		ok(t, err)
		if bytes.Contains(o, []byte("SQLite format")) || bytes.Contains(o, []byte("Dupont")) {
			t.Errorf("%s contient des données lisibles", filepath.Base(f))
		}
	}
	c, err := Ouvrir(copie, cle)
	ok(t, err)
	d, err := c.Donnees()
	ok(t, err)
	if len(d.Agents) != 1 || d.Agents[0].Nom != "Dupont" {
		t.Error("copie incomplète")
	}
	ok(t, c.Fermer())
	if m, err := Ouvrir(copie, bytes.Repeat([]byte{4}, 32)); err == nil {
		_ = m.Fermer()
		t.Error("ouverte avec une mauvaise clé")
	}
}

func TestConversion(t *testing.T) {
	b, p := ouvrir(t)
	monter(t, b)
	ok(t, b.Fermer())

	// Une version future ajoute une étape : les données doivent suivre.
	avant, version := etapes, VersionActuelle
	defer func() { etapes, VersionActuelle = avant, version }()
	etapes = append(append([]func(*sql.Tx) error{}, avant...), func(tx *sql.Tx) error {
		_, err := tx.Exec("ALTER TABLE agents ADD COLUMN essai TEXT NOT NULL DEFAULT 'x'")
		return err
	})
	VersionActuelle = len(etapes)
	b, err := Ouvrir(p, cle)
	ok(t, err)
	if c, _ := b.AConvertir(); !c {
		t.Fatal("conversion non demandée")
	}
	ok(t, b.Convertir())
	var s string
	ok(t, b.db.QueryRow("SELECT nom || essai FROM agents").Scan(&s))
	if s != "Dupontx" {
		t.Error(s)
	}

	// Une étape qui échoue ne change rien.
	etapes = append(etapes, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM agents"); err != nil {
			return err
		}
		return errors.New("panne")
	})
	VersionActuelle = len(etapes)
	if b.Convertir() == nil {
		t.Error("échec non signalé")
	}
	ok(t, b.db.QueryRow("SELECT nom FROM agents").Scan(&s))
	ok(t, b.Fermer())

	// L'ancienne application refuse cette base, sans y toucher.
	etapes, VersionActuelle = avant, version
	if _, err := Ouvrir(p, cle); !errors.Is(err, ErrPlusRecente) {
		t.Error(err)
	}
}

// TestDepuis100 ouvre une base telle que la 1.0.0 l'enregistre : rien ne doit
// bouger dans les compteurs.
func TestDepuis100(t *testing.T) {
	avant, version := etapes, VersionActuelle
	defer func() { etapes, VersionActuelle = avant, version }()
	etapes, VersionActuelle = avant[:1], 1
	p := filepath.Join(t.TempDir(), "a.db")
	b, err := Ouvrir(p, cle)
	ok(t, err)
	e, a := monter(t, b)
	for _, q := range []string{
		"INSERT INTO missions(annee, numero, etab, titre, debut, echeance, h1, h2, rattrapage, etat) VALUES('2026-09-01', 1, ?1, 'Portes ouvertes', '2026-12-05', '2026-12-05', 480, 720, 1, 'fait')",
		"INSERT INTO heures_plus(agent, date, minutes, motif) VALUES(?2, '2026-12-01', 90, 'Rattrapage')",
		"INSERT INTO heures_plus(agent, date, minutes, motif, mission) VALUES(?2, '2026-12-05', 240, 'Portes ouvertes', 1)",
	} {
		_, err := b.db.Exec(q, e.ID, a.ID)
		ok(t, err)
	}
	ok(t, b.Fermer())

	etapes, VersionActuelle = avant, version
	b, err = Ouvrir(p, cle)
	ok(t, err)
	if c, _ := b.AConvertir(); !c {
		t.Fatal("conversion non demandée")
	}
	ok(t, b.Convertir())
	d, err := b.Donnees()
	ok(t, err)
	if s, _ := d.Compteur(a.ID, d.Annees[0], "2027-01-01"); s != 330 || d.Missions[0].Coef != 100 || len(d.PlusDe(a.ID)) != 2 {
		t.Errorf("après conversion : solde %d, mission %+v", s, d.Missions[0])
	}
	ok(t, b.Fermer())
}

func TestEcritures(t *testing.T) {
	b, _ := ouvrir(t)
	e, a := monter(t, b)
	c := metier.Contrat{Agent: a.ID, Debut: "2026-09-01", Fin: "2026-12-31", Semaine: 2100, Vacances: 1200}
	ok(t, b.SauverContrat(&c))
	c.Fin = "2027-01-31"
	ok(t, b.SauverContrat(&c))
	s := metier.Secteur{Etab: e.ID, Annee: "2026-09-01", Code: "A", Nom: "Étage", Salles: []int64{1, 2}, Actif: true}
	ok(t, b.SauverSecteur(&s))
	s.Annee, s.Salles = "2027-09-01", []int64{1}
	ok(t, b.SauverSecteur(&s))
	h := metier.Horaires{Agent: a.ID, Debut: "2026-09-01", Semaine: make([][]metier.Plage, 7), Perm: []metier.Plage{{D: 420, F: 720, Act: 1}}}
	ok(t, b.SauverHoraires(&h))
	m := metier.Mission{Annee: "2026-09-01", Etab: e.ID, Titre: "Essai", Debut: "2026-10-01", Echeance: "2026-10-02", H1: 480, H2: 600, Rattrapage: true, Coef: 125, Etat: metier.AFaire, Agents: []int64{a.ID}}
	ok(t, b.SauverMission(&m))
	ok(t, b.PoserEtatMission(m.ID, metier.Realisee, []metier.HeuresPlus{{Agent: a.ID, Date: "2026-10-01", Minutes: 120, Coef: 125}}))
	ok(t, b.AjouterNote(m.ID, "2026-10-01", "Fini"))
	ok(t, b.AjouterDocument(&Document{Genre: "mission", Nom: "m.pdf", Fichier: "x1", AjouteLe: "2026-10-01", Mission: m.ID}))
	ok(t, b.AjouterDocument(&Document{Genre: "contrat", Nom: "c.pdf", Fichier: "x2", AjouteLe: "2026-10-02", Agent: a.ID}))
	if b.AjouterDocument(&Document{Genre: "arrêt maladie", Nom: "a.pdf", Fichier: "x3"}) == nil {
		t.Error("seuls les contrats et les ordres de mission sont acceptés")
	}
	ok(t, b.SauverVacances(&metier.Vacances{Etab: e.ID, Nom: "Pont local", Debut: "2027-06-04", Fin: "2027-06-04"}))
	ok(t, b.RemplacerCalendrier(e.ID, "2026-09-01", "2027-08-31", []metier.Vacances{{Nom: "Noël", Debut: "2026-12-19", Fin: "2027-01-03"}}, map[string]string{"2026-12-25": "Noël"}, "2026-12-26"))
	ok(t, b.PoserJours(e.ID, []string{"2026-12-21"}, metier.Permanence, []int64{a.ID}))

	d, err := b.Donnees()
	ok(t, err)
	an := d.Annees[0]
	if d.ContratAu(a.ID, "2027-01-10") == nil || len(d.PlusDe(a.ID)) != 1 || len(d.Missions[0].Notes) != 1 {
		t.Error("lecture incomplète")
	}
	if d.PlusDe(a.ID)[0].Comptees() != 150 || d.Missions[0].Coef != 125 {
		t.Error("coefficient perdu")
	}
	if l := d.SecteursAnnee(an); len(l) != 1 || len(l[0].Salles) != 2 {
		t.Errorf("secteurs de l'année : %+v", l)
	}
	if l := d.SecteursAnnee(metier.Annee{Debut: "2027-09-01", Fin: "2028-08-31"}); len(l[0].Salles) != 1 {
		t.Errorf("secteurs de l'année suivante : %+v", l)
	}
	if len(d.Vacances) != 2 || d.Prevu(a.ID, "2026-12-21") != 300 {
		t.Errorf("calendrier : %+v", d.Vacances)
	}

	ok(t, b.ModifierAnnees(metier.Annee{ID: an.ID, Debut: "2026-08-24", Fin: "2027-08-23"}))
	d, err = b.Donnees()
	ok(t, err)
	if d.Missions[0].Annee != "2026-08-24" || d.Situation(a.ID, d.Annees[0]).Annee != "2026-08-24" || d.HorairesAu(a.ID, "2026-08-25") == nil {
		t.Error("changement d'année incomplet")
	}

	if err := b.SupprimerEtab(e.ID); err == nil {
		t.Error("établissement occupé supprimé")
	}
	f, err := b.SupprimerAgent(a.ID)
	ok(t, err)
	d, err = b.Donnees()
	ok(t, err)
	if len(f) != 2 || len(d.Agents)+len(d.Missions)+len(d.Contrats)+len(d.Plus)+len(d.Horaires) != 0 {
		t.Errorf("suppression incomplète : %v", f)
	}
	ok(t, b.SupprimerEtab(e.ID))
}
