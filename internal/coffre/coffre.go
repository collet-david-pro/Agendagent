// Package coffre protège les données de l'application.
//
// Une clé maîtresse aléatoire de 32 octets chiffre tout : la base (vfs/xts de
// modernc.org/sqlite) et les documents. Elle n'est jamais écrite en clair. Le
// fichier « coffre.json » en garde deux copies chiffrées : l'une s'ouvre avec
// le mot de passe, l'autre avec le code de secours. Changer de mot de passe ne
// demande donc pas de tout rechiffrer.
package coffre

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// NomFichier est le nom du coffre, rangé à côté de la base.
const NomFichier = "coffre.json"

// LongueurMini est la longueur minimale d'un mot de passe.
const LongueurMini = 8

// ErrSecret signale un mot de passe ou un code de secours incorrect.
var ErrSecret = errors.New("mot de passe ou code incorrect")

// Coût d'Argon2id pour les nouveaux coffres. Les réglages sont écrits dans
// chaque serrure : les anciens coffres restent lisibles s'ils changent ici.
var reglages = struct {
	Temps, Memoire uint32
	Fils           uint8
}{3, 64 * 1024, 4}

// serrure est une copie chiffrée de la clé maîtresse.
type serrure struct {
	Sel     []byte `json:"sel"`
	Temps   uint32 `json:"temps"`
	Memoire uint32 `json:"memoire"`
	Fils    uint8  `json:"fils"`
	Cle     []byte `json:"cle"` // nonce puis clé maîtresse chiffrée (AES-256-GCM)
}

// Coffre est le contenu de coffre.json.
type Coffre struct {
	Format     int     `json:"format"`
	ID         string  `json:"id"` // identifie la clé maîtresse, sans la révéler
	MotDePasse serrure `json:"motDePasse"`
	Secours    serrure `json:"secours"`
}

// Cles sont les clés tirées de la clé maîtresse, une par usage.
type Cles struct {
	maitresse []byte
	Base      []byte // chiffrement de la base
	documents []byte
}

// alphabet du code de secours : sans 0, O, 1, I, L, U, V, faciles à confondre.
const alphabet = "23456789ABCDEFGHJKMNPQRSTWXYZ"

// Creer fabrique un coffre neuf et son code de secours. Rien n'est écrit.
func Creer(motDePasse string) (*Coffre, *Cles, string, error) {
	if err := VerifierMotDePasse(motDePasse); err != nil {
		return nil, nil, "", err
	}
	maitresse := aleatoire(32)
	code := NouveauCode()
	c := &Coffre{Format: 1, ID: fmt.Sprintf("%x", aleatoire(8))}
	var err error
	if c.MotDePasse, err = fermer(motDePasse, maitresse, c.ID); err != nil {
		return nil, nil, "", err
	}
	if c.Secours, err = fermer(NormaliserCode(code), maitresse, c.ID); err != nil {
		return nil, nil, "", err
	}
	cles, err := deriver(maitresse)
	return c, cles, code, err
}

// VerifierMotDePasse refuse un mot de passe trop court.
func VerifierMotDePasse(m string) error {
	if utf8.RuneCountInString(m) < LongueurMini {
		return fmt.Errorf("le mot de passe doit avoir au moins %d caractères", LongueurMini)
	}
	return nil
}

// NouveauCode tire un code de secours « XXXX-XXXX-XXXX-XXXX » (77 bits).
func NouveauCode() string {
	var b strings.Builder
	for n := 0; n < 16; {
		o := aleatoire(1)[0]
		if int(o) >= 256-256%len(alphabet) {
			continue // évite de favoriser les premières lettres
		}
		if n > 0 && n%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(alphabet[int(o)%len(alphabet)])
		n++
	}
	return b.String()
}

// NormaliserCode ignore la casse, les espaces et les tirets d'un code saisi.
func NormaliserCode(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToUpper(s))
}

// OuvrirMotDePasse déverrouille les clés avec le mot de passe.
func (c *Coffre) OuvrirMotDePasse(m string) (*Cles, error) { return ouvrir(c.MotDePasse, m, c.ID) }

// OuvrirCode déverrouille les clés avec le code de secours.
func (c *Coffre) OuvrirCode(code string) (*Cles, error) {
	return ouvrir(c.Secours, NormaliserCode(code), c.ID)
}

// ChangerMotDePasse remplace le mot de passe ; l'ancien ne marche plus.
func (c *Coffre) ChangerMotDePasse(k *Cles, nouveau string) error {
	if err := VerifierMotDePasse(nouveau); err != nil {
		return err
	}
	s, err := fermer(nouveau, k.maitresse, c.ID)
	if err == nil {
		c.MotDePasse = s
	}
	return err
}

// ChangerCode remplace le code de secours ; l'ancien ne marche plus.
func (c *Coffre) ChangerCode(k *Cles, code string) error {
	s, err := fermer(NormaliserCode(code), k.maitresse, c.ID)
	if err == nil {
		c.Secours = s
	}
	return err
}

// Lire charge le coffre d'un dossier.
func Lire(dossier string) (*Coffre, error) {
	b, err := os.ReadFile(filepath.Join(dossier, NomFichier))
	if err != nil {
		return nil, err
	}
	return Decoder(b)
}

// Decoder lit un coffre depuis son contenu (sauvegardes).
func Decoder(b []byte) (*Coffre, error) {
	c := &Coffre{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("coffre illisible : %w", err)
	}
	if c.Format != 1 {
		return nil, fmt.Errorf("ce coffre vient d'une version plus récente d'Agend'agent (format %d)", c.Format)
	}
	return c, nil
}

// Encoder donne le contenu de coffre.json.
func (c *Coffre) Encoder() ([]byte, error) { return json.MarshalIndent(c, "", "  ") }

// Ecrire enregistre le coffre. Le fichier est écrit à part puis renommé : une
// coupure de courant ne laisse jamais un coffre à moitié écrit.
func (c *Coffre) Ecrire(dossier string) error {
	b, err := c.Encoder()
	if err != nil {
		return err
	}
	final := filepath.Join(dossier, NomFichier)
	provisoire := final + ".nouveau"
	f, err := os.OpenFile(provisoire, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(provisoire, final)
}

// Effacer vide les clés de la mémoire (verrouillage).
func (k *Cles) Effacer() {
	if k == nil {
		return
	}
	clear(k.maitresse)
	clear(k.Base)
	clear(k.documents)
}

// Chiffrer protège un document. nom est lié au contenu : un fichier renommé
// ou échangé avec un autre est refusé à la lecture.
func (k *Cles) Chiffrer(nom string, clair []byte) ([]byte, error) {
	g, err := gcm(k.documents)
	if err != nil {
		return nil, err
	}
	nonce := aleatoire(g.NonceSize())
	return g.Seal(append([]byte("ADG1"), nonce...), nonce, clair, []byte(nom)), nil
}

// Dechiffrer rend un document en clair, en mémoire seulement.
func (k *Cles) Dechiffrer(nom string, b []byte) ([]byte, error) {
	g, err := gcm(k.documents)
	if err != nil {
		return nil, err
	}
	if len(b) < 4+g.NonceSize() || string(b[:4]) != "ADG1" {
		return nil, errors.New("document illisible")
	}
	b = b[4:]
	clair, err := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], []byte(nom))
	if err != nil {
		return nil, errors.New("document illisible : il a été modifié ou vient d'une autre installation")
	}
	return clair, nil
}

func deriver(maitresse []byte) (*Cles, error) {
	k := &Cles{maitresse: maitresse}
	var err error
	if k.Base, err = hkdf.Key(sha256.New, maitresse, nil, "agendagent base 1", 32); err != nil {
		return nil, err
	}
	k.documents, err = hkdf.Key(sha256.New, maitresse, nil, "agendagent documents 1", 32)
	return k, err
}

func fermer(secret string, maitresse []byte, id string) (serrure, error) {
	s := serrure{Sel: aleatoire(16), Temps: reglages.Temps, Memoire: reglages.Memoire, Fils: reglages.Fils}
	g, err := gcm(s.derive(secret))
	if err != nil {
		return s, err
	}
	nonce := aleatoire(g.NonceSize())
	s.Cle = g.Seal(nonce, nonce, maitresse, []byte(id))
	return s, nil
}

func ouvrir(s serrure, secret, id string) (*Cles, error) {
	// Bornes : un fichier abîmé ne doit pas bloquer l'ordinateur.
	if s.Temps < 1 || s.Temps > 20 || s.Memoire < 8 || s.Memoire > 1<<20 || s.Fils < 1 {
		return nil, errors.New("coffre illisible")
	}
	g, err := gcm(s.derive(secret))
	if err != nil {
		return nil, err
	}
	if len(s.Cle) < g.NonceSize() {
		return nil, errors.New("coffre illisible")
	}
	m, err := g.Open(nil, s.Cle[:g.NonceSize()], s.Cle[g.NonceSize():], []byte(id))
	if err != nil {
		return nil, ErrSecret
	}
	return deriver(m)
}

func (s serrure) derive(secret string) []byte {
	return argon2.IDKey([]byte(secret), s.Sel, s.Temps, s.Memoire, s.Fils, 32)
}

func gcm(cle []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(cle)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

func aleatoire(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // ne renvoie jamais d'erreur (documentation de crypto/rand)
	return b
}
