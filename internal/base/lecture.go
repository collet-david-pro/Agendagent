package base

import (
	"database/sql"
	"encoding/json"

	"agendagent/internal/metier"
)

// lire parcourt une requête et confie chaque ligne à f.
func lire(db *sql.DB, q string, f func(*sql.Rows) error, args ...any) error {
	r, err := db.Query(q, args...)
	if err != nil {
		return err
	}
	defer r.Close()
	for r.Next() {
		if err := f(r); err != nil {
			return err
		}
	}
	return r.Err()
}

// Donnees charge toute la base. Le résultat est gardé jusqu'à la prochaine
// modification et ne doit pas être modifié.
func (b *Base) Donnees() (*metier.Donnees, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.instant != nil {
		return b.instant, nil
	}
	d := &metier.Donnees{}
	// ajouter charge une table dans une liste.
	var err error
	charge := func(q string, f func(*sql.Rows) error) {
		if err == nil {
			err = lire(b.db, q, f)
		}
	}
	charge("SELECT id, debut, fin FROM annees", func(r *sql.Rows) error {
		var a metier.Annee
		e := r.Scan(&a.ID, &a.Debut, &a.Fin)
		d.Annees = append(d.Annees, a)
		return e
	})
	charge("SELECT id, nom, genre, adresse, ville, chef, secretaire, collectivite, academie, zone_feries, jours, synchro_le FROM etablissements ORDER BY id", func(r *sql.Rows) error {
		var a metier.Etablissement
		var j string
		if e := r.Scan(&a.ID, &a.Nom, &a.Genre, &a.Adresse, &a.Ville, &a.Chef, &a.Secretaire, &a.Collectivite, &a.Academie, &a.ZoneFeries, &j, &a.SynchroLe); e != nil {
			return e
		}
		e := json.Unmarshal([]byte(j), &a.Jours)
		d.Etabs = append(d.Etabs, a)
		return e
	})
	charge("SELECT id, nom, court, icone, genre, comptee, COALESCE(etab, 0), archivee FROM activites ORDER BY id", func(r *sql.Rows) error {
		var a metier.Activite
		e := r.Scan(&a.ID, &a.Nom, &a.Court, &a.Icone, &a.Genre, &a.Comptee, &a.Etab, &a.Archivee)
		d.Activites = append(d.Activites, a)
		return e
	})
	charge("SELECT id, nom, contrat, COALESCE(etab, 0), archive FROM types_agents ORDER BY id", func(r *sql.Rows) error {
		var a metier.TypeAgent
		e := r.Scan(&a.ID, &a.Nom, &a.Contrat, &a.Etab, &a.Archive)
		d.Types = append(d.Types, a)
		return e
	})
	charge("SELECT type, annee, minutes, par_semaine FROM volumes", func(r *sql.Rows) error {
		var a metier.Volume
		e := r.Scan(&a.Type, &a.Annee, &a.Minutes, &a.ParSem)
		d.Volumes = append(d.Volumes, a)
		return e
	})
	charge("SELECT id, nom, prenom, mail, tel, fonction, couleur, etab, arrivee, depart, archive FROM agents", func(r *sql.Rows) error {
		var a metier.Agent
		e := r.Scan(&a.ID, &a.Nom, &a.Prenom, &a.Mail, &a.Tel, &a.Fonction, &a.Couleur, &a.Etab, &a.Arrivee, &a.Depart, &a.Archive)
		d.Agents = append(d.Agents, a)
		return e
	})
	charge("SELECT agent, annee, type, quotite, manuel FROM situations", func(r *sql.Rows) error {
		var a metier.Situation
		var m sql.NullInt64
		e := r.Scan(&a.Agent, &a.Annee, &a.Type, &a.Quotite, &m)
		a.Manuel, a.AManuel = int(m.Int64), m.Valid
		d.Situations = append(d.Situations, a)
		return e
	})
	charge("SELECT id, agent, debut, fin, semaine, vacances, COALESCE(remplace, 0) FROM contrats", func(r *sql.Rows) error {
		var a metier.Contrat
		e := r.Scan(&a.ID, &a.Agent, &a.Debut, &a.Fin, &a.Semaine, &a.Vacances, &a.Remplace)
		d.Contrats = append(d.Contrats, a)
		return e
	})
	charge("SELECT id, agent, debut, semaine, permanence FROM horaires", func(r *sql.Rows) error {
		var a metier.Horaires
		var s, p string
		if e := r.Scan(&a.ID, &a.Agent, &a.Debut, &s, &p); e != nil {
			return e
		}
		if e := json.Unmarshal([]byte(s), &a.Semaine); e != nil {
			return e
		}
		e := json.Unmarshal([]byte(p), &a.Perm)
		d.Horaires = append(d.Horaires, a)
		return e
	})
	charge("SELECT agent, date, plages FROM jours_agents", func(r *sql.Rows) error {
		var id int64
		var x, p string
		if e := r.Scan(&id, &x, &p); e != nil {
			return e
		}
		l := []metier.Plage{}
		e := json.Unmarshal([]byte(p), &l)
		d.PoserException(id, x, l)
		return e
	})
	charge("SELECT s.id, s.etab, a.annee, a.code, a.nom, a.salles, a.actif FROM secteurs s JOIN secteurs_annees a ON a.secteur = s.id", func(r *sql.Rows) error {
		var a metier.Secteur
		var s string
		if e := r.Scan(&a.ID, &a.Etab, &a.Annee, &a.Code, &a.Nom, &s, &a.Actif); e != nil {
			return e
		}
		e := json.Unmarshal([]byte(s), &a.Salles)
		d.Secteurs = append(d.Secteurs, a)
		return e
	})
	charge("SELECT id, etab, nom, debut, fin, manuel FROM vacances ORDER BY debut", func(r *sql.Rows) error {
		var a metier.Vacances
		e := r.Scan(&a.ID, &a.Etab, &a.Nom, &a.Debut, &a.Fin, &a.Manuel)
		d.Vacances = append(d.Vacances, a)
		return e
	})
	jour := func(poser func(int64, string, string)) func(*sql.Rows) error {
		return func(r *sql.Rows) error {
			var id int64
			var x, v string
			e := r.Scan(&id, &x, &v)
			poser(id, x, v)
			return e
		}
	}
	charge("SELECT etab, date, nom FROM feries", jour(d.PoserFerie))
	charge("SELECT etab, date, type FROM jours_corriges", jour(d.PoserCorrection))
	charge("SELECT etab, date, agent FROM permanences", func(r *sql.Rows) error {
		var e, a int64
		var x string
		err := r.Scan(&e, &x, &a)
		d.PoserPermanence(e, x, a)
		return err
	})
	charge("SELECT id, agent, debut, fin, h1, h2, type, rattrapage FROM absences", func(r *sql.Rows) error {
		var a metier.Absence
		e := r.Scan(&a.ID, &a.Agent, &a.Debut, &a.Fin, &a.H1, &a.H2, &a.Type, &a.Rattrapage)
		d.Absences = append(d.Absences, a)
		return e
	})
	charge("SELECT id, agent, date, minutes, coef, motif, COALESCE(mission, 0) FROM heures_plus", func(r *sql.Rows) error {
		var a metier.HeuresPlus
		e := r.Scan(&a.ID, &a.Agent, &a.Date, &a.Minutes, &a.Coef, &a.Motif, &a.Mission)
		d.Plus = append(d.Plus, a)
		return e
	})
	rang := map[int64]int{}
	charge("SELECT id, annee, numero, etab, titre, detail, debut, echeance, frequence, temps, libre, h1, h2, rattrapage, coef, etat, COALESCE(signataire, 0) FROM missions ORDER BY annee, numero", func(r *sql.Rows) error {
		m := metier.Mission{Agents: []int64{}, Notes: []metier.Note{}}
		e := r.Scan(&m.ID, &m.Annee, &m.Numero, &m.Etab, &m.Titre, &m.Detail, &m.Debut, &m.Echeance, &m.Frequence, &m.Temps, &m.Libre, &m.H1, &m.H2, &m.Rattrapage, &m.Coef, &m.Etat, &m.Signataire)
		rang[m.ID] = len(d.Missions)
		d.Missions = append(d.Missions, m)
		return e
	})
	charge("SELECT mission, agent FROM missions_agents ORDER BY mission, rang", func(r *sql.Rows) error {
		var m, a int64
		e := r.Scan(&m, &a)
		p := &d.Missions[rang[m]]
		p.Agents = append(p.Agents, a)
		return e
	})
	charge("SELECT mission, id, date, texte FROM missions_notes ORDER BY date, id", func(r *sql.Rows) error {
		var m int64
		var n metier.Note
		e := r.Scan(&m, &n.ID, &n.Date, &n.Texte)
		p := &d.Missions[rang[m]]
		p.Notes = append(p.Notes, n)
		return e
	})
	charge("SELECT valeur FROM parametres WHERE cle = 'pause'", func(r *sql.Rows) error {
		var v string
		if e := r.Scan(&v); e != nil {
			return e
		}
		return json.Unmarshal([]byte(v), &d.Pause)
	})
	if err != nil {
		return nil, err
	}
	metier.Trier(d.Agents)
	d.Indexer()
	b.instant = d
	return d, nil
}
