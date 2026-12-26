package coffre

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestCoffre(t *testing.T) {
	c, k, code, err := Creer("un bon mot de passe")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := c.Ecrire(dir); err != nil {
		t.Fatal(err)
	}
	if c, err = Lire(dir); err != nil {
		t.Fatal(err)
	}
	k1, err := c.OuvrirMotDePasse("un bon mot de passe")
	if err != nil || !bytes.Equal(k1.Base, k.Base) {
		t.Fatal("mot de passe refusé", err)
	}
	k2, err := c.OuvrirCode(strings.ToLower(strings.ReplaceAll(code, "-", " ")))
	if err != nil || !bytes.Equal(k2.Base, k.Base) {
		t.Fatal("code de secours refusé", err)
	}
	for _, m := range []string{"", "Un bon mot de passe", code} {
		if _, err := c.OuvrirMotDePasse(m); !errors.Is(err, ErrSecret) {
			t.Errorf("%q accepté : %v", m, err)
		}
	}

	if err := c.ChangerMotDePasse(k1, "nouveau secret"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OuvrirMotDePasse("un bon mot de passe"); err == nil {
		t.Error("l'ancien mot de passe marche encore")
	}
	if _, err := c.OuvrirCode(code); err != nil {
		t.Error("le code doit survivre au changement de mot de passe")
	}
	if err := c.ChangerCode(k1, NouveauCode()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OuvrirCode(code); err == nil {
		t.Error("l'ancien code marche encore")
	}
	if k3, err := c.OuvrirMotDePasse("nouveau secret"); err != nil || !bytes.Equal(k3.Base, k.Base) {
		t.Error("clé perdue après changement", err)
	}
	if _, _, _, err := Creer("court"); err == nil {
		t.Error("mot de passe trop court accepté")
	}
}

func TestDocuments(t *testing.T) {
	_, k, _, _ := Creer("un bon mot de passe")
	clair := []byte("Contrat fictif")
	b, err := k.Chiffrer("a", clair)
	if err != nil || bytes.Contains(b, clair) {
		t.Fatal("document lisible", err)
	}
	if r, err := k.Dechiffrer("a", b); err != nil || !bytes.Equal(r, clair) {
		t.Fatal(err)
	}
	if _, err := k.Dechiffrer("b", b); err == nil {
		t.Error("document échangé accepté")
	}
	b[len(b)-1] ^= 1
	if _, err := k.Dechiffrer("a", b); err == nil {
		t.Error("document modifié accepté")
	}
}

func TestCodeLisible(t *testing.T) {
	vus := map[string]bool{}
	for range 200 {
		c := NouveauCode()
		if len(c) != 19 || strings.ContainsAny(c, "01OILUV") || vus[c] {
			t.Fatalf("code %q", c)
		}
		vus[c] = true
	}
}
