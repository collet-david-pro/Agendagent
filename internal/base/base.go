// Package base range les données dans un fichier SQLite chiffré (AES-256, voir
// modernc.org/sqlite/vfs/xts). Il connaît la structure des tables, sait la
// convertir d'une version à l'autre, et charge tout en un instantané pour le
// moteur de calcul (metier.Donnees).
package base

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"agendagent/internal/metier"

	_ "modernc.org/sqlite" // pilote « sqlite »
	"modernc.org/sqlite/vfs/xts"
)

// NomFichier est le nom de la base dans le dossier des données.
const NomFichier = "agendagent.db"

// ErrPlusRecente refuse une base créée par une version plus récente.
var ErrPlusRecente = errors.New("ces données viennent d'une version plus récente d'Agend'agent : installez la dernière version pour les ouvrir. Rien n'a été modifié")

// Base est une base ouverte.
type Base struct {
	db     *sql.DB
	vfs    string
	ferme  io.Closer
	chemin string

	mu      sync.Mutex
	instant *metier.Donnees
}

// Ouvrir ouvre (ou crée) la base chiffrée, sans la convertir : voir AConvertir.
func Ouvrir(chemin string, cle []byte) (*Base, error) {
	vfs, ferme, err := xts.Register("", cle)
	if err != nil {
		return nil, err
	}
	b := &Base{vfs: vfs, ferme: ferme, chemin: chemin}
	if b.db, err = sql.Open("sqlite", uri(chemin, vfs)+"&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)&_pragma=synchronous(FULL)"); err != nil {
		_ = ferme.Close()
		return nil, err
	}
	// Une seule connexion : un seul poste, un seul utilisateur.
	b.db.SetMaxOpenConns(1)
	v, err := b.Version()
	if err == nil && v > VersionActuelle {
		err = ErrPlusRecente
	}
	if err == nil && v == 0 {
		err = b.convertirDepuis(0)
	}
	if err != nil {
		_ = b.Fermer()
		return nil, err
	}
	return b, nil
}

// uri construit l'adresse SQLite d'un fichier, accents et espaces compris.
func uri(chemin, vfs string) string {
	p := filepath.ToSlash(chemin)
	if runtime.GOOS == "windows" && !strings.HasPrefix(p, "/") {
		p = "/" + p // file:///C:/…
	}
	u := url.URL{Scheme: "file", Path: p}
	s := u.String()
	if !strings.HasPrefix(s, "file://") {
		s = "file:" + strings.TrimPrefix(s, "file:")
	}
	return s + "?vfs=" + vfs
}

// Fermer ferme la base et oublie la clé.
func (b *Base) Fermer() error {
	err := b.db.Close()
	if e := b.ferme.Close(); err == nil {
		err = e
	}
	return err
}

// Copier écrit une copie complète et cohérente, chiffrée avec la même clé.
func (b *Base) Copier(vers string) error {
	if _, err := os.Stat(vers); err == nil {
		return fmt.Errorf("le fichier %s existe déjà", filepath.Base(vers))
	}
	_, err := b.db.Exec("VACUUM INTO ?", uri(vers, b.vfs))
	return err
}

// Verifier contrôle l'intégrité du fichier.
func (b *Base) Verifier() error {
	var r string
	if err := b.db.QueryRow("PRAGMA quick_check").Scan(&r); err != nil {
		return err
	}
	if r != "ok" {
		return fmt.Errorf("base endommagée : %s", r)
	}
	return nil
}

// Version lit le numéro de structure de la base (0 : base neuve).
func (b *Base) Version() (int, error) {
	var v int
	err := b.db.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

// AConvertir dit si la base vient d'une version plus ancienne.
func (b *Base) AConvertir() (bool, error) {
	v, err := b.Version()
	return v < VersionActuelle, err
}

// Convertir met la structure à niveau. Tout se fait dans une transaction : en
// cas d'échec, la base reste comme avant.
func (b *Base) Convertir() error {
	v, err := b.Version()
	if err != nil {
		return err
	}
	return b.convertirDepuis(v)
}

func (b *Base) convertirDepuis(v int) error {
	for ; v < VersionActuelle; v++ {
		if err := b.tx(func(tx *sql.Tx) error {
			if err := etapes[v](tx); err != nil {
				return fmt.Errorf("conversion vers la structure %d : %w", v+1, err)
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v+1))
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// tx exécute f dans une transaction et périme l'instantané.
func (b *Base) tx(f func(*sql.Tx) error) error {
	t, err := b.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = t.Rollback() }()
	if err := f(t); err != nil {
		return err
	}
	err = t.Commit()
	b.perimer() // après la transaction : Donnees attend la même connexion
	return err
}

func (b *Base) perimer() {
	b.mu.Lock()
	b.instant = nil
	b.mu.Unlock()
}

// exec lance une modification simple.
func (b *Base) exec(q string, args ...any) (int64, error) {
	r, err := b.db.Exec(q, args...)
	b.perimer()
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// Param lit un réglage ; defaut si absent.
func (b *Base) Param(cle, defaut string) string {
	var v string
	if b.db.QueryRow("SELECT valeur FROM parametres WHERE cle = ?", cle).Scan(&v) != nil {
		return defaut
	}
	return v
}

// PoserParam enregistre un réglage.
func (b *Base) PoserParam(cle, valeur string) error {
	_, err := b.exec("INSERT INTO parametres(cle, valeur) VALUES(?, ?) ON CONFLICT(cle) DO UPDATE SET valeur = excluded.valeur", cle, valeur)
	return err
}
