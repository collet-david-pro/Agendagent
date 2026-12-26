package pdf_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"agendagent/internal/base"
	"agendagent/internal/demo"
	"agendagent/internal/metier"
	"agendagent/internal/pdf"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func contexte(t *testing.T) (*pdf.Contexte, *base.Base) {
	t.Helper()
	b, err := base.Ouvrir(filepath.Join(t.TempDir(), "x.db"), bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fermer() })
	if err := demo.Remplir(b); err != nil {
		t.Fatal(err)
	}
	d, err := b.Donnees()
	if err != nil {
		t.Fatal(err)
	}
	return &pdf.Contexte{D: d, An: d.Annees[0], Jour: demo.Jour}, b
}

// garder écrit le PDF dans AGENDAGENT_PDF, pour le regarder.
func garder(t *testing.T, nom string, p []byte, err error, pages int) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s : %v", nom, err)
	}
	if !pdf.Valide(p) {
		t.Fatalf("%s : PDF illisible", nom)
	}
	if n := pdf.Pages(p); pages > 0 && n != pages {
		t.Errorf("%s : %d pages au lieu de %d", nom, n, pages)
	}
	if d := os.Getenv("AGENDAGENT_PDF"); d != "" {
		_ = os.WriteFile(filepath.Join(d, nom+".pdf"), p, 0o600)
	}
}

func TestDocuments(t *testing.T) {
	c, b := contexte(t)
	ids := []int64{}
	par := map[string]int64{}
	for _, a := range c.D.Agents {
		ids = append(ids, a.ID)
		par[a.Prenom] = a.ID
	}
	s, _ := b.Signataires()
	p, err := pdf.EmploiDuTemps(c, []int64{par["Patrick"]})
	garder(t, "edt", p, err, 1)
	p, err = pdf.EmploiDuTemps(c, ids)
	garder(t, "edt-tous", p, err, 11)
	p, err = pdf.Annuel(c, []int64{par["Karim"]})
	garder(t, "annuel", p, err, 1)
	p, err = pdf.Equipe(c, "")
	garder(t, "equipe", p, err, 1)
	p, err = pdf.Equipe(c, "2026-11-09")
	garder(t, "equipe-semaine", p, err, 1)
	p, err = pdf.OrdreMission(c, &c.D.Missions[3], s[0])
	garder(t, "om", p, err, 1)
	p, err = pdf.BilanRH(c, pdf.OptionsRH{Du: c.An.Debut, Au: demo.Jour, Agents: ids})
	garder(t, "rh", p, err, 1)
	p, err = pdf.BilanRH(c, pdf.OptionsRH{Du: c.An.Debut, Au: demo.Jour, Agents: ids, Horaires: true, Absences: true, Missions: true})
	garder(t, "rh-annexes", p, err, 14)
	p, err = pdf.Dossier(c, c.D.Agent(par["Julie"]))
	garder(t, "dossier", p, err, 3)
	c.A3 = true
	p, err = pdf.Equipe(c, "")
	garder(t, "equipe-a3", p, err, 1)
}

// Une mission très longue et une grosse équipe tiennent toujours sur une page.
func TestTientSurUnePage(t *testing.T) {
	c, b := contexte(t)
	s, _ := b.Signataires()
	m := c.D.Missions[0]
	m.Detail = strings.Repeat("Un détail très long qui explique chaque étape de la mission. ", 40)
	m.Agents = nil
	for _, a := range c.D.Agents {
		m.Agents = append(m.Agents, a.ID)
	}
	p, err := pdf.OrdreMission(c, &m, s[0])
	garder(t, "om-long", p, err, 1)

	modele := c.D.Agents[4]
	h := *c.D.HorairesDe(modele.ID)[0]
	for i := range 29 {
		a := modele
		a.ID, a.Nom = int64(1000+i), fmt.Sprintf("Agent %d", i)
		h.Agent = a.ID
		c.D.Agents = append(c.D.Agents, a)
		c.D.Situations = append(c.D.Situations, metier.Situation{Agent: a.ID, Annee: c.An.Debut, Type: 1, Quotite: 100})
		c.D.Horaires = append(c.D.Horaires, h)
	}
	c.D.Indexer()
	p, err = pdf.Equipe(c, "")
	garder(t, "equipe-40", p, err, 1)
	var ids []int64
	for _, a := range c.D.Agents {
		ids = append(ids, a.ID)
	}
	p, err = pdf.BilanRH(c, pdf.OptionsRH{Du: c.An.Debut, Au: demo.Jour, Agents: ids})
	garder(t, "rh-40", p, err, 3)
}

func TestNuit(t *testing.T) {
	c, _ := contexte(t)
	id := c.D.Agents[0].ID
	h := c.D.HorairesDe(id)[0]
	h.Semaine = make([][]metier.Plage, 7)
	for j := range 4 {
		h.Semaine[j] = []metier.Plage{{D: 1290, F: 1800, Act: 3}}
	}
	p, err := pdf.EmploiDuTemps(c, []int64{id})
	garder(t, "edt-nuit", p, err, 1)
}

func TestProteger(t *testing.T) {
	c, _ := contexte(t)
	p, err := pdf.Equipe(c, "")
	if err != nil {
		t.Fatal(err)
	}
	q, err := pdf.Proteger(p, "secret été")
	if err != nil {
		t.Fatal(err)
	}
	if pdf.Valide(q) {
		t.Error("le PDF s'ouvre sans mot de passe")
	}
	cfg := model.NewAESConfiguration("secret été", "", 256)
	if n, err := api.PageCount(context.Background(), bytes.NewReader(q), cfg); err != nil || n != 1 {
		t.Errorf("mot de passe refusé : %v", err)
	}
	if pdf.Valide([]byte("MZ pas un pdf")) {
		t.Error("un faux PDF est accepté")
	}
}
