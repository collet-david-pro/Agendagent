package demo

import (
	"bytes"
	"path/filepath"
	"testing"

	"agendagent/internal/base"
	"agendagent/internal/metier"
)

func ouvrir(t *testing.T) (*base.Base, *metier.Donnees) {
	t.Helper()
	b, err := base.Ouvrir(filepath.Join(t.TempDir(), "démo d'essai.db"), bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fermer() })
	if err := Remplir(b); err != nil {
		t.Fatal(err)
	}
	d, err := b.Donnees()
	if err != nil {
		t.Fatal(err)
	}
	return b, d
}

// Les totaux attendus sont ceux de la maquette validée.
func TestTotaux(t *testing.T) {
	_, d := ouvrir(t)
	h := func(h, m int) int { return h*60 + m }
	attendu := map[string][3]int{ // prévu, à faire, compteur au 14/01/2027
		"Karim": {h(1653, 30), h(1607, 0), 120}, "Sylvie": {h(1581, 15), h(1607, 0), -45}, "Thomas": {h(1573, 15), h(1607, 0), -135},
		"Nadia": {h(1621, 45), h(1607, 0), 300}, "Isabelle": {h(1578, 45), h(1607, 0), 0}, "Patrick": {h(1613, 30), h(1607, 0), 0},
		"Fatou": {h(1605, 30), h(1607, 0), -60}, "Hugo": {h(1298, 45), h(1285, 36), 0}, "Monique": {h(1578, 45), h(1607, 0), 0},
		"Julie": {h(396, 0), 0, 90}, "Olivier": {h(1086, 0), 0, -180},
	}
	an := d.Annees[0]
	n := 0
	for _, x := range metier.Jours(an.Debut, an.Fin) {
		if d.TypeJour(d.Etabs[0].ID, x).Type == metier.Ouvert {
			n++
		}
	}
	if n != 174 {
		t.Errorf("%d jours ouverts au lieu de 174", n)
	}
	if len(d.Agents) != len(attendu) {
		t.Fatalf("%d agents", len(d.Agents))
	}
	for _, a := range d.Agents {
		w, b := attendu[a.Prenom], d.Bilan(a.ID, an, Jour)
		if b.Prevu != w[0] || b.Solde != w[2] || (w[1] != 0 && b.Du != w[1]) {
			t.Errorf("%s : prévu %s, à faire %s, compteur %s", a.Prenom, metier.Duree(b.Prevu), metier.Duree(b.Du), metier.Duree(b.Solde))
		}
		t.Log(a.Prenom, metier.Duree(b.Prevu), metier.Duree(b.Fait), metier.Duree(b.Du), b.Jours, b.Permanences, b.Restants)
	}
}

func TestManques(t *testing.T) {
	_, d := ouvrir(t)
	l := d.Manques(Jour, 0)
	noms := map[string]int{}
	for _, m := range l {
		noms[d.Agent(m.Agent).Prenom]++
		t.Log(d.Agent(m.Agent).Prenom, metier.Heure(m.D), metier.Heure(m.F), d.NomActivite(m.Act), m.Sect, m.Couvert)
	}
	if noms["Monique"] != 0 {
		t.Error("Monique est remplacée par Julie : rien ne manque")
	}
	if noms["Patrick"] != 3 || noms["Thomas"] != 1 {
		t.Errorf("manques : %v", noms)
	}
	t.Log(d.TousPresents(Jour, 0))
}
