package base

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"agendagent/internal/metier"
)

// json1 encode une liste ; nil devient [].
func json1[T any](l []T) string {
	if l == nil {
		l = []T{}
	}
	b, _ := json.Marshal(l) // types simples : pas d'erreur possible
	return string(b)
}

// nul écrit NULL à la place de 0 (référence absente).
func nul(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// ---------- année, établissement, réglages ----------

// CreerAnnee ajoute une année de référence.
func (b *Base) CreerAnnee(debut, fin string) (int64, error) {
	return b.exec("INSERT INTO annees(debut, fin) VALUES(?, ?)", debut, fin)
}

// ModifierAnnees change les dates d'années, dans l'ordre donné, avec tout ce
// qui s'y rattache.
func (b *Base) ModifierAnnees(l ...metier.Annee) error {
	return b.tx(func(tx *sql.Tx) error {
		for _, a := range l {
			var ancien string
			if err := tx.QueryRow("SELECT debut FROM annees WHERE id = ?", a.ID).Scan(&ancien); err != nil {
				return err
			}
			for _, q := range []string{"UPDATE volumes SET annee = ?1 WHERE annee = ?2", "UPDATE situations SET annee = ?1 WHERE annee = ?2", "UPDATE secteurs_annees SET annee = ?1 WHERE annee = ?2", "UPDATE missions SET annee = ?1 WHERE annee = ?2", "UPDATE OR IGNORE horaires SET debut = ?1 WHERE debut = ?2"} {
				if _, err := tx.Exec(q, a.Debut, ancien); err != nil {
					return err
				}
			}
			if _, err := tx.Exec("UPDATE annees SET debut = ?, fin = ? WHERE id = ?", a.Debut, a.Fin, a.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// OublierSynchro force une nouvelle lecture du calendrier.
func (b *Base) OublierSynchro(etab int64) error {
	_, err := b.exec("UPDATE etablissements SET synchro_le='' WHERE id=?", etab)
	return err
}

// SauverEtab crée (ID 0) ou modifie un établissement.
func (b *Base) SauverEtab(e *metier.Etablissement) error {
	j := json1(e.Jours)
	if e.ID == 0 {
		id, err := b.exec("INSERT INTO etablissements(nom, genre, adresse, ville, chef, secretaire, collectivite, academie, zone_feries, jours) VALUES(?,?,?,?,?,?,?,?,?,?)",
			e.Nom, e.Genre, e.Adresse, e.Ville, e.Chef, e.Secretaire, e.Collectivite, e.Academie, e.ZoneFeries, j)
		e.ID = id
		return err
	}
	_, err := b.exec("UPDATE etablissements SET nom=?, genre=?, adresse=?, ville=?, chef=?, secretaire=?, collectivite=?, academie=?, zone_feries=?, jours=? WHERE id=?",
		e.Nom, e.Genre, e.Adresse, e.Ville, e.Chef, e.Secretaire, e.Collectivite, e.Academie, e.ZoneFeries, j, e.ID)
	return err
}

// SupprimerEtab efface un établissement qui n'a ni agent ni mission.
func (b *Base) SupprimerEtab(id int64) error {
	var n int
	if err := b.db.QueryRow("SELECT (SELECT COUNT(*) FROM agents WHERE etab = ?1) + (SELECT COUNT(*) FROM missions WHERE etab = ?1)", id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("cet établissement a encore des agents ou des missions")
	}
	d, err := b.Donnees()
	if err != nil {
		return err
	}
	for _, h := range d.Horaires {
		for _, l := range append(slices.Clone(h.Semaine), h.Perm) {
			if slices.ContainsFunc(l, func(p metier.Plage) bool { return p.Etab == id }) {
				return errors.New("des emplois du temps utilisent encore cet établissement")
			}
		}
	}
	_, err = b.exec("DELETE FROM etablissements WHERE id = ?", id)
	return err
}

// colonneLogo choisit le logo : l'établissement ou la collectivité.
func colonneLogo(collectivite bool) string {
	if collectivite {
		return "logo_collectivite"
	}
	return "logo"
}

// PoserLogo enregistre un logo (nil : aucun).
func (b *Base) PoserLogo(etab int64, collectivite bool, image []byte) error {
	_, err := b.exec("UPDATE etablissements SET "+colonneLogo(collectivite)+" = ? WHERE id = ?", image, etab)
	return err
}

// Logo lit un logo (nil : aucun).
func (b *Base) Logo(etab int64, collectivite bool) []byte {
	var i []byte
	_ = b.db.QueryRow("SELECT "+colonneLogo(collectivite)+" FROM etablissements WHERE id = ?", etab).Scan(&i)
	return i
}

// SauverActivite crée ou modifie une activité.
func (b *Base) SauverActivite(a *metier.Activite) error {
	if a.ID == 0 {
		id, err := b.exec("INSERT INTO activites(nom, court, icone, genre, comptee, etab) VALUES(?,?,?,?,?,?)", a.Nom, a.Court, a.Icone, a.Genre, a.Comptee, nul(a.Etab))
		a.ID = id
		return err
	}
	_, err := b.exec("UPDATE activites SET nom=?, court=?, icone=?, genre=?, comptee=?, etab=?, archivee=? WHERE id=?", a.Nom, a.Court, a.Icone, a.Genre, a.Comptee, nul(a.Etab), a.Archivee, a.ID)
	return err
}

// SauverType crée ou modifie un type d'agent et son volume pour une année.
func (b *Base) SauverType(t *metier.TypeAgent, annee string) error {
	return b.tx(func(tx *sql.Tx) error {
		if t.ID == 0 {
			r, err := tx.Exec("INSERT INTO types_agents(nom, contrat, etab) VALUES(?,?,?)", t.Nom, t.Contrat, nul(t.Etab))
			if err != nil {
				return err
			}
			t.ID, _ = r.LastInsertId()
		} else if _, err := tx.Exec("UPDATE types_agents SET nom=?, contrat=?, etab=?, archive=? WHERE id=?", t.Nom, t.Contrat, nul(t.Etab), t.Archive, t.ID); err != nil {
			return err
		}
		_, err := tx.Exec("INSERT INTO volumes(type, annee, minutes, par_semaine) VALUES(?,?,?,?) ON CONFLICT(type, annee) DO UPDATE SET minutes=excluded.minutes, par_semaine=excluded.par_semaine", t.ID, annee, t.Minutes, t.ParSem)
		return err
	})
}

// Signataire peut signer les ordres de mission.
type Signataire struct {
	ID       int64  `json:"id"`
	Nom      string `json:"nom"`
	Fonction string `json:"fonction"`
	Rang     int    `json:"rang"`
}

// Signataires les liste ; le premier est proposé par défaut.
func (b *Base) Signataires() ([]Signataire, error) {
	l := []Signataire{}
	err := lire(b.db, "SELECT id, nom, fonction, rang FROM signataires ORDER BY rang, id", func(r *sql.Rows) error {
		var s Signataire
		e := r.Scan(&s.ID, &s.Nom, &s.Fonction, &s.Rang)
		l = append(l, s)
		return e
	})
	return l, err
}

// SauverSignataires remplace la liste, dans l'ordre donné.
func (b *Base) SauverSignataires(l []Signataire) error {
	return b.tx(func(tx *sql.Tx) error {
		garde := []int64{}
		for i, s := range l {
			if s.ID == 0 {
				r, err := tx.Exec("INSERT INTO signataires(nom, fonction, rang) VALUES(?,?,?)", s.Nom, s.Fonction, i)
				if err != nil {
					return err
				}
				s.ID, _ = r.LastInsertId()
			} else if _, err := tx.Exec("UPDATE signataires SET nom=?, fonction=?, rang=? WHERE id=?", s.Nom, s.Fonction, i, s.ID); err != nil {
				return err
			}
			garde = append(garde, s.ID)
		}
		_, err := tx.Exec("DELETE FROM signataires WHERE id NOT IN (SELECT value FROM json_each(?))", json1(garde))
		return err
	})
}

// ---------- lieux et secteurs ----------

// Salle est un espace d'un bâtiment.
type Salle struct {
	ID        int64  `json:"id"`
	Batiment  int64  `json:"batiment"`
	Etage     string `json:"etage"`
	Nom       string `json:"nom"`
	Categorie string `json:"categorie"`
}

// Batiment regroupe des salles.
type Batiment struct {
	ID     int64   `json:"id"`
	Etab   int64   `json:"etab"`
	Nom    string  `json:"nom"`
	Salles []Salle `json:"salles"`
}

// Batiments liste les bâtiments et leurs salles.
func (b *Base) Batiments() ([]Batiment, error) {
	l, rang := []Batiment{}, map[int64]int{}
	if err := lire(b.db, "SELECT id, etab, nom FROM batiments ORDER BY id", func(r *sql.Rows) error {
		x := Batiment{Salles: []Salle{}}
		e := r.Scan(&x.ID, &x.Etab, &x.Nom)
		rang[x.ID] = len(l)
		l = append(l, x)
		return e
	}); err != nil {
		return nil, err
	}
	err := lire(b.db, "SELECT id, batiment, etage, nom, categorie FROM salles ORDER BY id", func(r *sql.Rows) error {
		var s Salle
		e := r.Scan(&s.ID, &s.Batiment, &s.Etage, &s.Nom, &s.Categorie)
		p := &l[rang[s.Batiment]]
		p.Salles = append(p.Salles, s)
		return e
	})
	return l, err
}

// SauverBatiment crée ou renomme un bâtiment.
func (b *Base) SauverBatiment(x *Batiment) error {
	if x.ID == 0 {
		id, err := b.exec("INSERT INTO batiments(etab, nom) VALUES(?,?)", x.Etab, x.Nom)
		x.ID = id
		return err
	}
	_, err := b.exec("UPDATE batiments SET nom=? WHERE id=?", x.Nom, x.ID)
	return err
}

// SupprimerBatiment efface un bâtiment et ses salles.
func (b *Base) SupprimerBatiment(id int64) error {
	_, err := b.exec("DELETE FROM batiments WHERE id = ?", id)
	return err
}

// SauverSalle crée ou modifie une salle.
func (b *Base) SauverSalle(s *Salle) error {
	if s.ID == 0 {
		id, err := b.exec("INSERT INTO salles(batiment, etage, nom, categorie) VALUES(?,?,?,?)", s.Batiment, s.Etage, s.Nom, s.Categorie)
		s.ID = id
		return err
	}
	_, err := b.exec("UPDATE salles SET batiment=?, etage=?, nom=?, categorie=? WHERE id=?", s.Batiment, s.Etage, s.Nom, s.Categorie, s.ID)
	return err
}

// SupprimerSalle efface une salle.
func (b *Base) SupprimerSalle(id int64) error {
	_, err := b.exec("DELETE FROM salles WHERE id = ?", id)
	return err
}

// SauverSecteur crée ou modifie un secteur à partir d'une année : les années
// précédentes gardent leur définition.
func (b *Base) SauverSecteur(s *metier.Secteur) error {
	return b.tx(func(tx *sql.Tx) error {
		if s.ID == 0 {
			r, err := tx.Exec("INSERT INTO secteurs(etab) VALUES(?)", s.Etab)
			if err != nil {
				return err
			}
			s.ID, _ = r.LastInsertId()
		}
		_, err := tx.Exec("INSERT INTO secteurs_annees(secteur, annee, code, nom, salles, actif) VALUES(?,?,?,?,?,?) ON CONFLICT(secteur, annee) DO UPDATE SET code=excluded.code, nom=excluded.nom, salles=excluded.salles, actif=excluded.actif",
			s.ID, s.Annee, s.Code, s.Nom, json1(s.Salles), s.Actif)
		return err
	})
}

// ---------- agents ----------

// SauverAgent crée ou modifie un agent et sa situation pour une année.
func (b *Base) SauverAgent(a *metier.Agent, s metier.Situation) error {
	return b.tx(func(tx *sql.Tx) error {
		if a.ID == 0 {
			r, err := tx.Exec("INSERT INTO agents(nom, prenom, mail, tel, fonction, couleur, etab, arrivee, depart) VALUES(?,?,?,?,?,?,?,?,?)", a.Nom, a.Prenom, a.Mail, a.Tel, a.Fonction, a.Couleur, a.Etab, a.Arrivee, a.Depart)
			if err != nil {
				return err
			}
			a.ID, _ = r.LastInsertId()
		} else if _, err := tx.Exec("UPDATE agents SET nom=?, prenom=?, mail=?, tel=?, fonction=?, couleur=?, etab=?, arrivee=?, depart=?, archive=? WHERE id=?", a.Nom, a.Prenom, a.Mail, a.Tel, a.Fonction, a.Couleur, a.Etab, a.Arrivee, a.Depart, a.Archive, a.ID); err != nil {
			return err
		}
		var manuel any
		if s.AManuel {
			manuel = s.Manuel
		}
		_, err := tx.Exec("INSERT INTO situations(agent, annee, type, quotite, manuel) VALUES(?,?,?,?,?) ON CONFLICT(agent, annee) DO UPDATE SET type=excluded.type, quotite=excluded.quotite, manuel=excluded.manuel", a.ID, s.Annee, s.Type, s.Quotite, manuel)
		return err
	})
}

// ArchiverAgent note le départ d'un agent. Rien n'est effacé, sauf sa venue aux
// permanences d'après son départ.
func (b *Base) ArchiverAgent(id int64, depart string) error {
	return b.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("UPDATE agents SET depart=?, archive=1 WHERE id=?", depart, id); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM permanences WHERE agent=? AND date>?", id, depart)
		return err
	})
}

// ReprendreAgent annule un départ.
func (b *Base) ReprendreAgent(id int64) error {
	_, err := b.exec("UPDATE agents SET depart='', archive=0 WHERE id=?", id)
	return err
}

// SupprimerAgent efface définitivement un agent et tout ce qui le concerne. Il
// renvoie les fichiers chiffrés à effacer du disque.
func (b *Base) SupprimerAgent(id int64) ([]string, error) {
	fichiers := []string{}
	err := b.tx(func(tx *sql.Tx) error {
		// Ses contrats, et les missions qui ne concernaient que lui.
		const seul = "SELECT mission FROM missions_agents GROUP BY mission HAVING COUNT(*) = 1 AND MAX(agent) = ?1"
		r, err := tx.Query("SELECT fichier FROM documents WHERE agent = ?1 OR mission IN ("+seul+")", id)
		if err != nil {
			return err
		}
		for r.Next() {
			var f string
			if err := r.Scan(&f); err != nil {
				_ = r.Close()
				return err
			}
			fichiers = append(fichiers, f)
		}
		if err := r.Close(); err != nil {
			return err
		}
		for _, q := range []string{"DELETE FROM documents WHERE agent = ?1 OR mission IN (" + seul + ")", "DELETE FROM missions WHERE id IN (" + seul + ")", "DELETE FROM agents WHERE id = ?1"} {
			if _, err := tx.Exec(q, id); err != nil {
				return err
			}
		}
		return nil
	})
	return fichiers, err
}

// SauverContrat crée ou modifie un contrat.
func (b *Base) SauverContrat(c *metier.Contrat) error {
	if c.ID == 0 {
		id, err := b.exec("INSERT INTO contrats(agent, debut, fin, semaine, vacances, remplace) VALUES(?,?,?,?,?,?)", c.Agent, c.Debut, c.Fin, c.Semaine, c.Vacances, nul(c.Remplace))
		c.ID = id
		return err
	}
	_, err := b.exec("UPDATE contrats SET debut=?, fin=?, semaine=?, vacances=?, remplace=? WHERE id=?", c.Debut, c.Fin, c.Semaine, c.Vacances, nul(c.Remplace), c.ID)
	return err
}

// SupprimerContrat efface un contrat.
func (b *Base) SupprimerContrat(id int64) error {
	_, err := b.exec("DELETE FROM contrats WHERE id = ?", id)
	return err
}

// SauverHoraires enregistre une semaine type à sa date d'effet.
func (b *Base) SauverHoraires(h *metier.Horaires) error {
	_, err := b.exec("INSERT INTO horaires(agent, debut, semaine, permanence) VALUES(?,?,?,?) ON CONFLICT(agent, debut) DO UPDATE SET semaine=excluded.semaine, permanence=excluded.permanence", h.Agent, h.Debut, json1(h.Semaine), json1(h.Perm))
	return err
}

// SupprimerHoraires efface une version de la semaine type.
func (b *Base) SupprimerHoraires(id int64) error {
	_, err := b.exec("DELETE FROM horaires WHERE id = ?", id)
	return err
}

// PoserJourAgent fixe les horaires d'un jour précis ; nil revient à la
// semaine type.
func (b *Base) PoserJourAgent(agent int64, x string, l []metier.Plage, retablir bool) error {
	if retablir {
		_, err := b.exec("DELETE FROM jours_agents WHERE agent=? AND date=?", agent, x)
		return err
	}
	_, err := b.exec("INSERT INTO jours_agents(agent, date, plages) VALUES(?,?,?) ON CONFLICT(agent, date) DO UPDATE SET plages=excluded.plages", agent, x, json1(l))
	return err
}

// ---------- calendrier ----------

// PoserJours corrige à la main des journées d'un établissement ; genre vide
// revient au calendrier. agents dit qui vient, pour une permanence.
func (b *Base) PoserJours(etab int64, dates []string, genre string, agents []int64) error {
	return b.tx(func(tx *sql.Tx) error {
		for _, x := range dates {
			if _, err := tx.Exec("DELETE FROM permanences WHERE etab=? AND date=?", etab, x); err != nil {
				return err
			}
			if genre == "" {
				if _, err := tx.Exec("DELETE FROM jours_corriges WHERE etab=? AND date=?", etab, x); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.Exec("INSERT INTO jours_corriges(etab, date, type) VALUES(?,?,?) ON CONFLICT(etab, date) DO UPDATE SET type=excluded.type", etab, x, genre); err != nil {
				return err
			}
			if genre != metier.Permanence {
				continue
			}
			for _, a := range agents {
				if _, err := tx.Exec("INSERT INTO permanences(etab, date, agent) VALUES(?,?,?)", etab, x, a); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// RemplacerCalendrier met à jour les vacances et les jours fériés entre deux
// dates. Les corrections et les vacances saisies à la main sont gardées.
func (b *Base) RemplacerCalendrier(etab int64, du, au string, vacances []metier.Vacances, feries map[string]string, synchro string) error {
	return b.tx(func(tx *sql.Tx) error {
		if vacances != nil {
			if _, err := tx.Exec("DELETE FROM vacances WHERE etab=? AND manuel=0 AND fin>=? AND debut<=?", etab, du, au); err != nil {
				return err
			}
			for _, v := range vacances {
				if v.Fin < du || v.Debut > au {
					continue
				}
				if _, err := tx.Exec("INSERT INTO vacances(etab, nom, debut, fin) VALUES(?,?,?,?)", etab, v.Nom, v.Debut, v.Fin); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec("DELETE FROM feries WHERE etab=? AND date BETWEEN ? AND ?", etab, du, au); err != nil {
			return err
		}
		for x, n := range feries {
			if x >= du && x <= au {
				if _, err := tx.Exec("INSERT INTO feries(etab, date, nom) VALUES(?,?,?)", etab, x, n); err != nil {
					return err
				}
			}
		}
		if synchro == "" {
			return nil
		}
		_, err := tx.Exec("UPDATE etablissements SET synchro_le=? WHERE id=?", synchro, etab)
		return err
	})
}

// SauverVacances crée ou modifie une période saisie à la main.
func (b *Base) SauverVacances(v *metier.Vacances) error {
	if v.ID == 0 {
		id, err := b.exec("INSERT INTO vacances(etab, nom, debut, fin, manuel) VALUES(?,?,?,?,1)", v.Etab, v.Nom, v.Debut, v.Fin)
		v.ID = id
		return err
	}
	_, err := b.exec("UPDATE vacances SET nom=?, debut=?, fin=?, manuel=1 WHERE id=?", v.Nom, v.Debut, v.Fin, v.ID)
	return err
}

// SupprimerVacances efface une période.
func (b *Base) SupprimerVacances(id int64) error {
	_, err := b.exec("DELETE FROM vacances WHERE id=?", id)
	return err
}

// ---------- absences et heures ----------

// SauverAbsence crée ou modifie une absence.
func (b *Base) SauverAbsence(a *metier.Absence) error {
	if a.ID == 0 {
		id, err := b.exec("INSERT INTO absences(agent, debut, fin, h1, h2, type, rattrapage) VALUES(?,?,?,?,?,?,?)", a.Agent, a.Debut, a.Fin, a.H1, a.H2, a.Type, a.Rattrapage)
		a.ID = id
		return err
	}
	_, err := b.exec("UPDATE absences SET agent=?, debut=?, fin=?, h1=?, h2=?, type=?, rattrapage=? WHERE id=?", a.Agent, a.Debut, a.Fin, a.H1, a.H2, a.Type, a.Rattrapage, a.ID)
	return err
}

// SupprimerAbsence efface une absence.
func (b *Base) SupprimerAbsence(id int64) error {
	_, err := b.exec("DELETE FROM absences WHERE id=?", id)
	return err
}

// coef remplace un coefficient absent par 1.
func coef(c int) int {
	if c == 0 {
		return metier.CoefNormal
	}
	return c
}

// SauverPlus crée ou modifie des heures en plus saisies à la main.
func (b *Base) SauverPlus(p *metier.HeuresPlus) error {
	if p.ID == 0 {
		id, err := b.exec("INSERT INTO heures_plus(agent, date, minutes, coef, motif) VALUES(?,?,?,?,?)", p.Agent, p.Date, p.Minutes, coef(p.Coef), p.Motif)
		p.ID = id
		return err
	}
	_, err := b.exec("UPDATE heures_plus SET agent=?, date=?, minutes=?, coef=?, motif=? WHERE id=? AND mission IS NULL", p.Agent, p.Date, p.Minutes, coef(p.Coef), p.Motif, p.ID)
	return err
}

// SupprimerPlus efface des heures en plus.
func (b *Base) SupprimerPlus(id int64) error {
	_, err := b.exec("DELETE FROM heures_plus WHERE id=? AND mission IS NULL", id)
	return err
}

// ---------- missions ----------

// SauverMission crée ou modifie une mission ; le numéro est donné à la création.
func (b *Base) SauverMission(m *metier.Mission) error {
	return b.tx(func(tx *sql.Tx) error {
		if m.ID == 0 {
			if err := tx.QueryRow("SELECT COALESCE(MAX(numero), 0) + 1 FROM missions WHERE annee = ?", m.Annee).Scan(&m.Numero); err != nil {
				return err
			}
			r, err := tx.Exec("INSERT INTO missions(annee, numero, etab, titre, detail, debut, echeance, frequence, temps, libre, h1, h2, rattrapage, coef, etat, signataire) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
				m.Annee, m.Numero, m.Etab, m.Titre, m.Detail, m.Debut, m.Echeance, m.Frequence, m.Temps, m.Libre, m.H1, m.H2, m.Rattrapage, coef(m.Coef), m.Etat, nul(m.Signataire))
			if err != nil {
				return err
			}
			m.ID, _ = r.LastInsertId()
		} else if _, err := tx.Exec("UPDATE missions SET etab=?, titre=?, detail=?, debut=?, echeance=?, frequence=?, temps=?, libre=?, h1=?, h2=?, rattrapage=?, coef=?, signataire=? WHERE id=?",
			m.Etab, m.Titre, m.Detail, m.Debut, m.Echeance, m.Frequence, m.Temps, m.Libre, m.H1, m.H2, m.Rattrapage, coef(m.Coef), nul(m.Signataire), m.ID); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM missions_agents WHERE mission=?", m.ID); err != nil {
			return err
		}
		for i, a := range m.Agents {
			if _, err := tx.Exec("INSERT INTO missions_agents(mission, agent, rang) VALUES(?,?,?)", m.ID, a, i); err != nil {
				return err
			}
		}
		return nil
	})
}

// PoserEtatMission change l'état et remplace les heures gagnées par la mission.
func (b *Base) PoserEtatMission(id int64, etat string, gains []metier.HeuresPlus) error {
	return b.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("UPDATE missions SET etat=? WHERE id=?", etat, id); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM heures_plus WHERE mission=?", id); err != nil {
			return err
		}
		for _, g := range gains {
			if _, err := tx.Exec("INSERT INTO heures_plus(agent, date, minutes, coef, motif, mission) VALUES(?,?,?,?,?,?)", g.Agent, g.Date, g.Minutes, coef(g.Coef), g.Motif, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// SupprimerMission efface une mission ; ses documents sont rendus à l'appelant.
func (b *Base) SupprimerMission(id int64) ([]string, error) {
	fichiers := []string{}
	if err := lire(b.db, "SELECT fichier FROM documents WHERE mission=?", func(r *sql.Rows) error {
		var f string
		e := r.Scan(&f)
		fichiers = append(fichiers, f)
		return e
	}, id); err != nil {
		return nil, err
	}
	return fichiers, b.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM documents WHERE mission=?", id); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM missions WHERE id=?", id)
		return err
	})
}

// AjouterNote ajoute une ligne de suivi.
func (b *Base) AjouterNote(mission int64, date, texte string) error {
	_, err := b.exec("INSERT INTO missions_notes(mission, date, texte) VALUES(?,?,?)", mission, date, texte)
	return err
}

// SupprimerNote efface une ligne de suivi.
func (b *Base) SupprimerNote(id int64) error {
	_, err := b.exec("DELETE FROM missions_notes WHERE id=?", id)
	return err
}

// ---------- documents ----------

// Document est un contrat ou un ordre de mission rangé, chiffré, sur le disque.
type Document struct {
	ID       int64  `json:"id"`
	Genre    string `json:"genre"` // contrat ou mission
	Nom      string `json:"nom"`
	Fichier  string `json:"-"`
	Taille   int64  `json:"taille"`
	AjouteLe string `json:"ajouteLe"`
	Signe    bool   `json:"signe"`
	Agent    int64  `json:"agent"`
	Mission  int64  `json:"mission"`
}

// Documents les liste, du plus récent au plus ancien.
func (b *Base) Documents() ([]Document, error) {
	l := []Document{}
	err := lire(b.db, "SELECT id, genre, nom, fichier, taille, ajoute_le, signe, COALESCE(agent, 0), COALESCE(mission, 0) FROM documents ORDER BY ajoute_le DESC, id DESC", func(r *sql.Rows) error {
		var d Document
		e := r.Scan(&d.ID, &d.Genre, &d.Nom, &d.Fichier, &d.Taille, &d.AjouteLe, &d.Signe, &d.Agent, &d.Mission)
		l = append(l, d)
		return e
	})
	return l, err
}

// Document en donne un seul.
func (b *Base) Document(id int64) (Document, error) {
	l, err := b.Documents()
	if err != nil {
		return Document{}, err
	}
	for _, d := range l {
		if d.ID == id {
			return d, nil
		}
	}
	return Document{}, fmt.Errorf("document introuvable")
}

// AjouterDocument enregistre un document déjà chiffré sur le disque.
func (b *Base) AjouterDocument(d *Document) error {
	id, err := b.exec("INSERT INTO documents(genre, nom, fichier, taille, ajoute_le, signe, agent, mission) VALUES(?,?,?,?,?,?,?,?)", d.Genre, d.Nom, d.Fichier, d.Taille, d.AjouteLe, d.Signe, nul(d.Agent), nul(d.Mission))
	d.ID = id
	return err
}

// ModifierDocument change le nom et la signature.
func (b *Base) ModifierDocument(id int64, nom string, signe bool) error {
	_, err := b.exec("UPDATE documents SET nom=?, signe=? WHERE id=?", nom, signe, id)
	return err
}

// SupprimerDocument oublie un document.
func (b *Base) SupprimerDocument(id int64) error {
	_, err := b.exec("DELETE FROM documents WHERE id=?", id)
	return err
}
