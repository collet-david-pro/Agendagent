package app

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"agendagent/internal/base"
	"agendagent/internal/demo"
	"agendagent/internal/metier"
	"agendagent/internal/pdf"
)

// fauxDialogues répond à la place de l'utilisateur.
type fauxDialogues struct{ ouvrir, enregistrer, dossier string }

func (f *fauxDialogues) Ouvrir(string, string, string) (string, error) { return f.ouvrir, nil }
func (f *fauxDialogues) Enregistrer(string, string, string, string) (string, error) {
	return f.enregistrer, nil
}
func (f *fauxDialogues) Dossier(string, string) (string, error) { return f.dossier, nil }
func (f *fauxDialogues) Naviguer(string)                        {}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func refus(t *testing.T, err error, contient string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contient) {
		t.Errorf("erreur attendue « %s », reçu : %v", contient, err)
	}
}

type banc struct {
	*App
	dial *fauxDialogues
	quel string // date du jour simulée
}

func neuf(t *testing.T, jour string) *banc {
	t.Helper()
	b := &banc{dial: &fauxDialogues{}, quel: jour}
	b.App = New(filepath.Join(t.TempDir(), "Données d'été"), "")
	b.App.dial = b.dial
	b.App.horloge = func() time.Time { x, _ := time.Parse("2006-01-02 15:04", b.quel+" 09:00"); return x }
	t.Cleanup(func() { b.Shutdown(t.Context()) })
	return b
}

const mdp = "mot de passe fictif"

func (b *banc) creer(t *testing.T) (code string, etab int64) {
	t.Helper()
	code, err := b.PreparerCoffre(mdp)
	ok(t, err)
	_, err = b.ConfirmerCode(strings.ToLower(strings.ReplaceAll(code, "-", " ")))
	ok(t, err)
	etab, err = b.SauverEtab(metier.Etablissement{Nom: "Lycée fictif", Genre: "lycée", Academie: "Strasbourg"})
	ok(t, err)
	return code, etab
}

func (b *banc) agent(t *testing.T, etab int64, nom string) int64 {
	t.Helper()
	id, err := b.SauverAgent(SaisieAgent{Agent: metier.Agent{Nom: nom, Prenom: "Zoé", Couleur: "#336699", Etab: etab}, Type: 1, Quotite: 100})
	ok(t, err)
	return id
}

func semaine(d, f int) [][]metier.Plage {
	s := make([][]metier.Plage, 7)
	for j := range 5 {
		s[j] = []metier.Plage{{D: d, F: f, Act: 1}}
	}
	return s
}

func TestOuverture(t *testing.T) {
	b := neuf(t, "2026-12-26")
	if e := b.Etat(); e.Phase != phasePremier {
		t.Fatal(e)
	}
	_, err := b.PreparerCoffre("court")
	refus(t, err, "au moins 8")
	_, err = b.Contexte("", 0)
	refus(t, err, "verrouillées")
	code, err := b.PreparerCoffre(mdp)
	ok(t, err)
	_, err = b.ConfirmerCode("AAAA-AAAA-AAAA-AAAA")
	refus(t, err, "pas le code")
	if _, err := os.Stat(b.dossier); err == nil {
		t.Error("rien ne doit être écrit avant la confirmation du code")
	}
	_, err = b.ConfirmerCode(code)
	ok(t, err)
	_, err = b.SauverEtab(metier.Etablissement{Nom: "Collège fictif"})
	ok(t, err)

	b.Verrouiller()
	_, err = b.Ouvrir("autre chose")
	refus(t, err, "pas le bon")
	_, err = b.Ouvrir(mdp)
	ok(t, err)

	// Code de secours, puis nouveau mot de passe.
	b.Verrouiller()
	refus(t, b.VerifierCode("AAAA"), "pas le bon")
	ok(t, b.VerifierCode(code))
	_, err = b.OuvrirAvecCode(code, "nouveau mot")
	ok(t, err)
	b.Verrouiller()
	if _, err = b.Ouvrir(mdp); err == nil {
		t.Error("l'ancien mot de passe marche encore")
	}
	_, err = b.Ouvrir("nouveau mot")
	ok(t, err)
	refus(t, b.ChangerMotDePasse("faux faux", "encore un autre"), "actuel")
	ok(t, b.ChangerMotDePasse("nouveau mot", "encore un autre"))
	n, err := b.PreparerNouveauCode("encore un autre")
	ok(t, err)
	refus(t, b.ConfirmerNouveauCode("XXXX"), "pas le code")
	ok(t, b.ConfirmerNouveauCode(n))
	b.Verrouiller()
	refus(t, b.VerifierCode(code), "pas le bon")
	ok(t, b.VerifierCode(n))
	_, err = b.Ouvrir("encore un autre")
	ok(t, err)
	c, err := b.Contexte("", 0)
	ok(t, err)
	if len(c.Etabs) != 1 || c.An.Libelle != "2026-2027" || len(c.Annees) != 2 || !c.MiseEnPlace {
		t.Errorf("%+v", c.Annees)
	}
}

func TestHorairesEtBascule(t *testing.T) {
	b := neuf(t, "2026-12-01")
	_, etab := b.creer(t)
	id := b.agent(t, etab, "Martin")

	// Mise en place : tout s'applique depuis le début de l'année.
	h, err := b.Horaires(id, "", "")
	ok(t, err)
	if h.Effet != "2026-09-01" {
		t.Errorf("effet pendant la mise en place : %s", h.Effet)
	}
	ok(t, b.SauverHoraires(id, h.Effet, semaine(420, 840), nil))
	ok(t, b.SauverReglage("mise_en_place", ""))
	if h, _ = b.Horaires(id, "", ""); h.Effet != "2026-12-01" || h.Version != "2026-09-01" {
		t.Errorf("effet ensuite : %+v", h)
	}
	avant := h.Bilan.Prevu
	ok(t, b.SauverHoraires(id, h.Effet, semaine(420, 900), nil))
	h, _ = b.Horaires(id, "", "")
	if len(h.Versions) != 2 || h.Bilan.Prevu <= avant {
		t.Errorf("nouvelle version : %+v", h.Versions)
	}
	if v, _ := b.Horaires(id, "", "2026-10-01"); v.Durees[0] != 420 {
		t.Error("le passé a changé")
	}
	s := semaine(420, 900)
	s[0] = append(s[0], metier.Plage{D: 800, F: 1000, Act: 1})
	refus(t, b.SauverHoraires(id, "2026-12-01", s, nil), "recouvrent")
	s = semaine(300, 900)
	s[1] = []metier.Plage{{D: 1320, F: 1440 + 330, Act: 1}}
	refus(t, b.SauverHoraires(id, "2026-12-01", s, nil), "nuit de mardi")

	// Préparer l'année suivante ne touche pas à celle-ci.
	total := h.Bilan.Prevu
	n, err := b.Horaires(id, "2027-09-01", "")
	ok(t, err)
	if n.Effet != "2027-09-01" || n.Durees[0] != 480 {
		t.Errorf("N+1 prérempli : %+v", n)
	}
	ok(t, b.SauverHoraires(id, n.Effet, semaine(480, 720), nil))
	if h, _ = b.Horaires(id, "", ""); h.Bilan.Prevu != total {
		t.Error("l'année en cours a changé")
	}
	ok(t, b.SauverJours(etab, []string{"2026-12-21"}, metier.Permanence, []int64{id, id}))
	ok(t, b.SauverPlus(metier.HeuresPlus{Agent: id, Date: "2026-12-01", Minutes: 90}))

	// 1er septembre : tout bascule seul, le passé se fige.
	b.quel = "2027-09-02"
	c, err := b.Contexte("", 0)
	ok(t, err)
	if c.An.Libelle != "2027-2028" || len(c.Annees) != 3 || c.Annees[0].Etat != "passee" {
		t.Errorf("bascule : %+v", c.Annees)
	}
	if h, _ = b.Horaires(id, "", ""); h.Durees[0] != 240 || h.Bilan.Solde != 0 {
		t.Errorf("semaine préparée non reprise : %+v", h)
	}
	f, err := b.Fiche(id, "")
	ok(t, err)
	if len(f.Historique) != 1 || f.Historique[0].Bilan.Solde != 90 {
		t.Errorf("historique : %+v", f.Historique)
	}
	refus(t, b.SauverHoraires(id, "2027-05-01", semaine(420, 840), nil), "terminée")
	refus(t, b.SauverAbsence(metier.Absence{Agent: id, Debut: "2027-06-01", Fin: "2027-06-01", H1: -1, Type: "Congé"}), "terminée")
	refus(t, b.SauverJours(etab, []string{"2026-12-21"}, "", nil), "terminée")
	if c, _ = b.Contexte("2026-09-01", 0); !c.LectureSeule {
		t.Error("l'année passée doit être en lecture seule")
	}
}

func TestDebutAnnee(t *testing.T) {
	b := neuf(t, "2026-12-26")
	_, etab := b.creer(t)
	id := b.agent(t, etab, "Martin")
	ok(t, b.SauverHoraires(id, "2026-09-01", semaine(420, 840), nil))
	ok(t, b.SauverReglage("debut_annee", "01-01"))
	c, err := b.Contexte("", 0)
	ok(t, err)
	if c.An.Libelle != "2026" || c.Annees[1].Debut != "2027-01-01" || len(c.Annees) != 2 {
		t.Errorf("%+v", c.Annees)
	}
	b.quel = "2027-01-05"
	c, _ = b.Contexte("", 0)
	if c.An.Libelle != "2027" {
		t.Errorf("%+v", c.An)
	}
	ok(t, b.SauverReglage("debut_annee", "09-01")) // année de transition
	c, _ = b.Contexte("", 0)
	if c.An.Debut != "2027-01-01" || c.An.Fin != "2027-08-31" || c.Annees[2].Debut != "2027-09-01" || c.Annees[2].Fin != "2028-08-31" {
		t.Errorf("transition : %+v", c.Annees)
	}
}

func TestAbsencesEtMissions(t *testing.T) {
	b := neuf(t, "2027-01-14")
	_, etab := b.creer(t)
	id := b.agent(t, etab, "Martin")
	ok(t, b.SauverHoraires(id, "2026-09-01", semaine(420, 900), nil)) // 7 h à 15 h
	abs := metier.Absence{Agent: id, Debut: "2027-01-14", Fin: "2027-01-14", H1: 780, H2: 900, Type: "Autre", Rattrapage: true}
	s, err := b.SimulerAbsence(abs)
	ok(t, err)
	if s.Minutes != 120 || s.Apres != -120 || len(s.Manques) != 1 {
		t.Errorf("simulation : %+v", s)
	}
	ok(t, b.SauverAbsence(abs))
	refus(t, b.SauverAbsence(abs), "déjà une absence")
	refus(t, b.SauverAbsence(metier.Absence{Agent: id, Debut: "2027-02-14", Fin: "2027-02-14", H1: -1, Type: "Arrêt du médecin"}), "type")
	ok(t, b.SauverPlus(metier.HeuresPlus{Agent: id, Date: "2027-01-14", Minutes: 180}))
	solde := func() int {
		r, err := b.Absences("", 0)
		ok(t, err)
		return r.Compteurs[0].Solde
	}
	if solde() != 60 { // l'exemple du cadrage : on lui doit 1 h
		t.Errorf("solde : %d", solde())
	}

	m := metier.Mission{Titre: "Réunion", Debut: "2027-01-12", Echeance: "2027-01-12", H1: 840, H2: 1080, Rattrapage: true, Agents: []int64{id}}
	mid, err := b.SauverMission(m)
	ok(t, err)
	n, err := b.EtatMission(mid, metier.Realisee)
	ok(t, err)
	if n != 180 || solde() != 240 {
		t.Errorf("mission réalisée : %d, solde %d", n, solde())
	}
	m.ID, m.H2 = mid, 1020
	_, err = b.SauverMission(m)
	ok(t, err)
	if solde() != 180 {
		t.Errorf("mission corrigée : %d", solde())
	}
	m.Coef = 150 // 2 h faites, 3 h comptées
	_, err = b.SauverMission(m)
	ok(t, err)
	if solde() != 240 {
		t.Errorf("mission à 1,5 : %d", solde())
	}
	m.Coef = 900
	_, err = b.SauverMission(m)
	refus(t, err, "coefficient")
	plus := metier.HeuresPlus{Agent: id, Date: "2027-01-13", Minutes: 60, Coef: 50}
	ok(t, b.SauverPlus(plus))
	if solde() != 270 {
		t.Errorf("une heure à 0,5 : %d", solde())
	}
	plus.Coef = 5
	refus(t, b.SauverPlus(plus), "coefficient")
	r, err := b.Absences("", 0)
	ok(t, err)
	for _, x := range r.Mouvements {
		if x.Genre == "plus" && x.Plus.Coef == 50 {
			ok(t, b.SupprimerPlus(x.Plus.ID))
		}
	}
	c, _ := b.Contexte("", 0)
	if g := c.Missions[0].Gains; len(g) != 1 || g[0].Minutes != 120 || g[0].Comptees != 180 {
		t.Errorf("gains : %+v", g)
	}
	if len(c.Documents) != 1 || c.Missions[0].Original == 0 || c.Missions[0].Signe != 0 {
		t.Errorf("un seul original : %+v", c.Documents)
	}
	refus(t, b.SupprimerPlus(2), "mission")
	_, err = b.EtatMission(mid, metier.EnCours)
	ok(t, err)
	if solde() != 60 {
		t.Errorf("retour en arrière : %d", solde())
	}
	ok(t, b.SupprimerMission(mid))
	if l, _ := os.ReadDir(filepath.Join(b.dossier, "documents")); len(l) != 0 {
		t.Error("fichier oublié sur le disque")
	}
}

func TestDocumentsEtSauvegardes(t *testing.T) {
	b := neuf(t, "2027-01-14")
	_, etab := b.creer(t)
	id := b.agent(t, etab, "Martin")
	tmp := t.TempDir()

	// Un PDF accepté, un faux refusé.
	p, err := b.Preparer(Demande{Genre: "edt", Agents: []int64{id}})
	ok(t, err)
	b.dial.enregistrer = filepath.Join(tmp, "contrat")
	_, err = b.EnregistrerApercu(p.Jeton, "")
	ok(t, err)
	faux := filepath.Join(tmp, "faux.pdf")
	ok(t, os.WriteFile(faux, []byte("pas un pdf"), 0o600))
	b.dial.ouvrir = faux
	f, err := b.ChoisirPDF()
	ok(t, err)
	refus(t, b.AjouterDocument(f.Jeton, "contrat", "x", id, 0), "PDF lisible")
	b.dial.ouvrir = filepath.Join(tmp, "contrat.pdf")
	f, err = b.ChoisirPDF()
	ok(t, err)
	refus(t, b.AjouterDocument(f.Jeton, "arrêt", "x", id, 0), "seuls les contrats")
	ok(t, b.AjouterDocument(f.Jeton, "contrat", "Contrat: Zoé/Martin", id, 0))
	c, _ := b.Contexte("", 0)
	doc := c.Documents[0]
	if doc.Nom != "Contrat  Zoé Martin.pdf" {
		t.Error(doc.Nom)
	}
	l, _ := os.ReadDir(filepath.Join(b.dossier, "documents"))
	brut, _ := os.ReadFile(filepath.Join(b.dossier, "documents", l[0].Name()))
	if bytes.Contains(brut, []byte("%PDF")) {
		t.Error("document rangé en clair")
	}

	// Aperçu servi à la fenêtre, puis plus rien après verrouillage.
	v, err := b.VoirDocument(doc.ID)
	ok(t, err)
	srv := httptest.NewServer(Middleware(b.App)(http.NotFoundHandler()))
	defer srv.Close()
	lire := func(u string) (int, []byte) {
		r, err := http.Get(srv.URL + u)
		ok(t, err)
		defer func() { _ = r.Body.Close() }()
		o, _ := io.ReadAll(r.Body)
		return r.StatusCode, o
	}
	if n, o := lire(v.URL); n != 200 || !pdf.Valide(o) {
		t.Errorf("aperçu : %d", n)
	}

	// Dossier de l'agent, avec son contrat.
	d1, err := b.Preparer(Demande{Genre: "dossier", Agents: []int64{id}})
	ok(t, err)
	d2, err := b.Preparer(Demande{Genre: "dossier", Agents: []int64{id}, Documents: true})
	ok(t, err)
	if d2.Pages != d1.Pages+1 {
		t.Errorf("dossier : %d puis %d pages", d1.Pages, d2.Pages)
	}

	// Bilan RH : mot de passe exigé.
	rh, err := b.Preparer(Demande{Genre: "rh", RH: pdf.OptionsRH{Au: "2027-01-14", Agents: []int64{id}}})
	ok(t, err)
	_, err = b.EnregistrerApercu(rh.Jeton, "")
	refus(t, err, "mot de passe")
	b.dial.enregistrer = filepath.Join(tmp, "rh.pdf")
	_, err = b.EnregistrerApercu(rh.Jeton, "secret")
	ok(t, err)
	if o, _ := os.ReadFile(b.dial.enregistrer); pdf.Valide(o) {
		t.Error("bilan RH lisible sans mot de passe")
	}

	// Logo réduit et converti.
	var img bytes.Buffer
	ok(t, png.Encode(&img, image.NewGray(image.Rect(0, 0, 2000, 500))))
	b.dial.ouvrir = filepath.Join(tmp, "logo.png")
	ok(t, os.WriteFile(b.dial.ouvrir, img.Bytes(), 0o600))
	_, err = b.ChoisirLogo(etab, false)
	ok(t, err)
	if n, _ := lire("/logo/1/0"); n != 200 {
		t.Error("logo non servi")
	}
	_, err = b.Preparer(Demande{Genre: "equipe", A3: true})
	ok(t, err)

	// Sauvegarde complète, modification, puis restauration.
	b.dial.dossier = filepath.Join(tmp, "clé usb")
	ok(t, os.Mkdir(b.dial.dossier, 0o700))
	_, err = b.ChoisirDossierSauvegardes()
	ok(t, err)
	zipe, err := b.Sauvegarder()
	ok(t, err)
	z, err := zip.OpenReader(zipe)
	ok(t, err)
	if len(z.File) != 3 {
		t.Errorf("%d fichiers dans la sauvegarde", len(z.File))
	}
	_ = z.Close()
	b.dial.dossier = filepath.Join(tmp, "docs")
	ok(t, os.Mkdir(b.dial.dossier, 0o700))
	_, err = b.ChoisirDossierDocuments()
	ok(t, err)
	if _, err := b.VoirDocument(doc.ID); err != nil {
		t.Error("document perdu au déplacement :", err)
	}
	ok(t, b.SupprimerDocument(doc.ID))
	b.agent(t, etab, "Ajouté après")
	b.dial.ouvrir = zipe
	s, err := b.ChoisirSauvegarde()
	ok(t, err)
	_, err = b.Restaurer(s.Jeton, "mauvais mot")
	refus(t, err, "pas le mot de passe")
	_, err = b.Restaurer(s.Jeton, mdp)
	ok(t, err)
	c, err = b.Contexte("", 0)
	ok(t, err)
	if len(c.Agents) != 1 || len(c.Documents) != 1 {
		t.Errorf("restauration : %d agents", len(c.Agents))
	}
	if _, err := b.VoirDocument(doc.ID); err != nil {
		t.Error(err)
	}
	b.Verrouiller()
	if n, _ := lire(v.URL); n != 404 {
		t.Error("aperçu encore servi après verrouillage")
	}

	// Restauration sur un poste neuf.
	autre := neuf(t, "2027-01-20")
	autre.dial.ouvrir = zipe
	s, err = autre.ChoisirSauvegarde()
	ok(t, err)
	_, err = autre.Restaurer(s.Jeton, mdp)
	ok(t, err)
	if _, err := autre.VoirDocument(doc.ID); err != nil {
		t.Error("document illisible sur l'autre poste :", err)
	}
}

func TestDepartEtSuppression(t *testing.T) {
	b := neuf(t, "2027-01-14")
	_, etab := b.creer(t)
	id := b.agent(t, etab, "Martin")
	ok(t, b.SauverHoraires(id, "2026-09-01", semaine(420, 900), nil))
	refus(t, b.SupprimerAgent(id, "Zoé Martin"), "archivez")
	ok(t, b.ArchiverAgent(id, "2027-01-15"))
	j, err := b.Journee("2027-01-18", 0)
	ok(t, err)
	if len(j.Lignes) != 0 {
		t.Error("agent parti encore au planning")
	}
	if j, _ = b.Journee("2027-01-15", 0); len(j.Lignes) != 1 {
		t.Error("dernier jour perdu")
	}
	refus(t, b.SupprimerAgent(id, "Zoé"), "nom tapé")
	ok(t, b.SupprimerAgent(id, "zoé martin"))

	// Contractuel : contrat obligatoire dans l'année, jamais repris ensuite.
	s := SaisieAgent{Agent: metier.Agent{Nom: "Petit", Couleur: "#112233", Etab: etab}, Type: 2, Quotite: 100, Contrat: &metier.Contrat{Debut: "2027-01-01", Fin: "2027-02-10", Semaine: 2100, Vacances: 2100}}
	pid, err := b.SauverAgent(s)
	ok(t, err)
	refus(t, b.SauverContrat(metier.Contrat{Agent: pid, Debut: "2027-02-10", Fin: "2027-03-10", Semaine: 2100}), "recouvre")
	bord, err := b.Bord(0)
	ok(t, err)
	if len(bord.Contrats) != 1 || bord.Contrats[0].Jours != 27 {
		t.Errorf("fin de contrat : %+v", bord.Contrats)
	}
	c, _ := b.Contexte("2027-09-01", 0)
	if c.Agents[0].DansAnnee {
		t.Error("contractuel repris sans contrat")
	}
}

func TestDemonstration(t *testing.T) {
	b := neuf(t, "2026-12-26")
	b.creer(t)
	_, err := b.OuvrirDemo()
	refus(t, err, "verrouillez")
	b.Verrouiller()
	e, err := b.OuvrirDemo()
	ok(t, err)
	if !e.Demo {
		t.Error("démonstration non signalée")
	}
	dossier := b.demo.dossier
	bord, err := b.Bord(0)
	ok(t, err)
	du, par := 0, 0
	for _, c := range bord.Compteurs {
		du += max(0, c.Solde)
		par -= min(0, c.Solde)
	}
	if du != 510 || par != 420 || len(bord.Contrats) != 1 || bord.Rappel || len(bord.Journee.Manques) != 4 {
		t.Errorf("tableau de bord : %d %d %+v", du, par, bord.Contrats)
	}
	if bord.Compteurs[0].Agent == 0 || len(bord.Missions) != 2 {
		t.Errorf("missions proches : %v", bord.Missions)
	}
	c, err := b.Contexte("", 0)
	ok(t, err)
	if len(c.Agents) != 11 || len(c.Documents) != 7 || c.Jour != demo.Jour {
		t.Errorf("%d agents, %d documents", len(c.Agents), len(c.Documents))
	}
	ok(t, b.DateDemo("juin"))
	if bord, _ = b.Bord(0); !bord.Rappel {
		t.Error("rappel de juin absent")
	}
	for _, q := range []Demande{{Genre: "equipe"}, {Genre: "annuel", Agents: []int64{1, 2}}, {Genre: "mission", Mission: 1, Signataire: 2}, {Genre: "equipe", Lundi: "2027-01-14"}} {
		_, err := b.Preparer(q)
		ok(t, err)
	}
	for _, x := range c.Agents {
		if _, err := b.Fiche(x.ID, ""); err != nil {
			t.Error(err)
		}
		if _, err := b.CalendrierAgent(x.ID, ""); err != nil {
			t.Error(err)
		}
	}
	if p, err := b.Preparation(); err != nil || p.Annee.Libelle != "2027-2028" {
		t.Error(err)
	}
	_, err = b.Sauvegarder()
	refus(t, err, "démonstration")
	b.Verrouiller()
	if _, err := os.Stat(dossier); err == nil {
		t.Error("dossier de démonstration oublié")
	}
	_, err = b.Ouvrir(mdp)
	ok(t, err)
	if c, _ = b.Contexte("", 0); len(c.Agents) != 0 {
		t.Error("la démonstration a touché aux vraies données")
	}
}

func TestVersion(t *testing.T) {
	for _, c := range []struct {
		n, a string
		oui  bool
	}{{"1.2.10", "1.2.9", true}, {"1.0.0", "1.0.0", false}, {"v2.0.0", "1.9.9", true}, {"1.3.0", "1.3.0-beta.1", true}, {"n'importe", "1.0.0", false}} {
		if plusRecente(c.n, c.a) != c.oui {
			t.Error(c)
		}
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v9.0.0","html_url":"https://exemple.invalid/"}`))
	}))
	defer s.Close()
	a, v := adresseDerniere, Version
	adresseDerniere, Version = s.URL, "1.0.0"
	defer func() { adresseDerniere, Version = a, v }()
	b := neuf(t, "2026-12-26")
	b.creer(t)
	if n := b.ChercherVersion(); n == nil || n.Version != "9.0.0" || n.Adresse != AdresseReleases {
		t.Errorf("%+v", n)
	}
	ok(t, b.SauverReglage("verifier_version", "0"))
	if b.ChercherVersion() != nil {
		t.Error("vérification coupée, mais faite")
	}
}

func TestDossierInstalle(t *testing.T) {
	tmp := t.TempDir()
	cfg := filepath.Join(tmp, "profil", "configuration.json")
	a := New(filepath.Join(tmp, "defaut"), cfg)
	f := &fauxDialogues{dossier: filepath.Join(tmp, "choisi")}
	a.dial = f
	ok(t, os.Mkdir(f.dossier, 0o700))
	ok(t, os.WriteFile(filepath.Join(f.dossier, "autre.txt"), nil, 0o600))
	e, err := a.ChoisirDossier()
	ok(t, err)
	if want := filepath.Join(f.dossier, "Agend'agent"); e.Dossier != want || LireConfiguration(cfg) != want {
		t.Errorf("%s", e.Dossier)
	}
	if _, err := os.Stat(filepath.Join(a.dossier, base.NomFichier)); err == nil {
		t.Error("base créée trop tôt")
	}
}
