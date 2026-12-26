package app

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"agendagent/internal/base"
	"agendagent/internal/coffre"
)

// Une sauvegarde est une archive ZIP : la base, coffre.json et les documents.
// Tout y est déjà chiffré ; il faut le mot de passe de l'époque pour l'ouvrir.

const gardees = 15 // sauvegardes automatiques conservées

var nomDocument = regexp.MustCompile(`^[0-9a-f]{32}\.agd$`)

// archiver écrit une sauvegarde et rend son chemin.
func (a *App) archiver(dossier, prefixe string, documents bool) (chemin string, err error) {
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return "", fmt.Errorf("impossible de créer le dossier %s", dossier)
	}
	copie := filepath.Join(a.dossier, "copie-"+a.maintenant().Format("150405.000000")+".tmp")
	if err := a.base.Copier(copie); err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(copie) }()

	chemin = filepath.Join(dossier, prefixe+"-"+a.maintenant().Format("2006-01-02-150405")+".zip")
	provisoire := chemin + ".partiel"
	f, err := os.OpenFile(provisoire, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("impossible d'écrire dans %s", dossier)
	}
	z := zip.NewWriter(f)
	err = ajouter(z, base.NomFichier, copie)
	if err == nil {
		var b []byte
		if b, err = a.coffre.Encoder(); err == nil {
			var w io.Writer
			if w, err = z.Create(coffre.NomFichier); err == nil {
				_, err = w.Write(b)
			}
		}
	}
	if err == nil && documents {
		l, e := os.ReadDir(a.dossierDocuments())
		if e != nil && !os.IsNotExist(e) {
			err = e
		}
		for _, x := range l {
			if err == nil && nomDocument.MatchString(x.Name()) {
				err = ajouter(z, "documents/"+x.Name(), filepath.Join(a.dossierDocuments(), x.Name()))
			}
		}
	}
	if e := z.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(provisoire, chemin)
	}
	if err != nil {
		_ = os.Remove(provisoire)
		return "", err
	}
	return chemin, nil
}

func ajouter(z *zip.Writer, nom, source string) error {
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	w, err := z.CreateHeader(&zip.FileHeader{Name: nom, Method: zip.Store}) // chiffré : incompressible
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

func (a *App) dossierSauvegardes() string {
	if d := a.base.Param("dossier_sauvegardes", ""); d != "" {
		return d
	}
	return filepath.Join(a.dossier, "sauvegardes")
}

// sauvegardeDuJour fait une copie par jour, sans déranger : un échec est
// signalé dans les paramètres.
func (a *App) sauvegardeDuJour() {
	j, _ := a.jour()
	if a.demo != nil || strings.HasPrefix(a.base.Param("derniere_sauvegarde", ""), j) {
		return
	}
	d := a.dossierSauvegardes()
	// Sur le même disque, inutile de recopier les documents chaque jour.
	ailleurs := a.base.Param("dossier_sauvegardes", "") != ""
	if _, err := a.archiver(d, "auto", ailleurs); err != nil {
		_ = a.base.PoserParam("erreur_sauvegarde", err.Error())
		return
	}
	_ = a.base.PoserParam("erreur_sauvegarde", "")
	_ = a.base.PoserParam("derniere_sauvegarde", a.maintenant().Format("2006-01-02 15:04"))
	l, _ := filepath.Glob(filepath.Join(d, "auto-*.zip"))
	sort.Strings(l)
	for len(l) > gardees {
		_ = os.Remove(l[0])
		l = l[1:]
	}
}

// Sauvegarder fait une sauvegarde complète dans le dossier prévu.
func (a *App) Sauvegarder() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return "", errFerme
	}
	if a.demo != nil {
		return "", errors.New("la démonstration ne se sauvegarde pas")
	}
	p, err := a.archiver(a.dossierSauvegardes(), "agendagent", true)
	if err != nil {
		return "", err
	}
	_ = a.base.PoserParam("erreur_sauvegarde", "")
	return p, a.base.PoserParam("derniere_sauvegarde", a.maintenant().Format("2006-01-02 15:04"))
}

// ChoisirDossierSauvegardes change la destination (clé USB, lecteur réseau…).
func (a *App) ChoisirDossierSauvegardes() (string, error) {
	return a.changerDossier("Où garder les sauvegardes ?", "dossier_sauvegardes", nil)
}

// Sauvegarde décrit une archive choisie, avant restauration.
type Sauvegarde struct {
	Jeton     string `json:"jeton"`
	Nom       string `json:"nom"`
	Date      string `json:"date"`
	Documents int    `json:"documents"`
}

// ChoisirSauvegarde ouvre une archive et vérifie qu'elle vient d'Agend'agent.
func (a *App) ChoisirSauvegarde() (*Sauvegarde, error) {
	p, err := a.dial.Ouvrir("Choisir une sauvegarde", "Sauvegardes d'Agend'agent (*.zip)", "*.zip")
	if err != nil || p == "" {
		return nil, err
	}
	z, err := zip.OpenReader(p)
	if err != nil {
		return nil, errors.New("ce fichier n'est pas une sauvegarde d'Agend'agent")
	}
	defer func() { _ = z.Close() }()
	s := &Sauvegarde{Nom: filepath.Base(p), Jeton: jeton()}
	vus := 0
	for _, f := range z.File {
		switch {
		case f.Name == base.NomFichier:
			vus++
			s.Date = f.Modified.Format("2006-01-02")
		case f.Name == coffre.NomFichier:
			vus++
		case nomDocument.MatchString(strings.TrimPrefix(f.Name, "documents/")):
			s.Documents++
		}
	}
	if vus != 2 {
		return nil, errors.New("ce fichier n'est pas une sauvegarde d'Agend'agent")
	}
	if i, err := os.Stat(p); err == nil {
		s.Date = i.ModTime().Format("2006-01-02")
	}
	a.mu.Lock()
	a.choix[s.Jeton] = p
	a.mu.Unlock()
	return s, nil
}

// Restaurer remplace les données par celles d'une sauvegarde. Le mot de passe
// demandé est celui de la sauvegarde. Les données actuelles sont d'abord mises
// de côté.
func (a *App) Restaurer(jeton, motDePasse string) (Etat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.demo != nil {
		return a.etat(), errors.New("quittez d'abord la démonstration")
	}
	p := a.choix[jeton]
	if p == "" {
		return a.etat(), errors.New("choisissez de nouveau la sauvegarde")
	}
	if err := a.preparerDossier(); err != nil {
		return a.etat(), err
	}
	tmp, err := os.MkdirTemp(a.dossier, "restauration-")
	if err != nil {
		return a.etat(), err
	}
	defer func() { _ = os.RemoveAll(tmp) }() // dossier créé à l'instant
	docs, err := extraire(p, tmp)
	if err != nil {
		return a.etat(), err
	}

	// La sauvegarde doit s'ouvrir avant de toucher à quoi que ce soit.
	c, err := coffre.Lire(tmp)
	if err != nil {
		return a.etat(), err
	}
	k, err := c.OuvrirMotDePasse(motDePasse)
	if err != nil {
		return a.etat(), errors.New("ce n'est pas le mot de passe de cette sauvegarde")
	}
	b, err := base.Ouvrir(filepath.Join(tmp, base.NomFichier), k.Base)
	if err == nil {
		err = b.Verifier()
		if e := b.Fermer(); err == nil {
			err = e
		}
	}
	if err != nil {
		k.Effacer()
		return a.etat(), err
	}

	// Mettre de côté les données actuelles.
	docsDir := filepath.Join(a.dossier, "documents")
	if a.base != nil {
		docsDir = a.dossierDocuments()
		if _, err := a.archiver(filepath.Join(a.dossier, "sauvegardes"), "avant-restauration", true); err != nil {
			k.Effacer()
			return a.etat(), errors.New("restauration annulée, la copie de sécurité a échoué : " + err.Error())
		}
		a.fermer()
	}
	cote := filepath.Join(a.dossier, "sauvegardes", "remplace-le-"+a.maintenant().Format("2006-01-02-150405"))
	for _, n := range []string{base.NomFichier, coffre.NomFichier} {
		actuel := filepath.Join(a.dossier, n)
		if _, err := os.Stat(actuel); err == nil {
			if err := os.MkdirAll(cote, 0o700); err != nil {
				return a.etat(), err
			}
			if err := os.Rename(actuel, filepath.Join(cote, n)); err != nil {
				return a.etat(), err
			}
		}
		if err := os.Rename(filepath.Join(tmp, n), actuel); err != nil {
			return a.etat(), err
		}
	}
	if len(docs) > 0 {
		if err := os.MkdirAll(docsDir, 0o700); err != nil {
			return a.etat(), err
		}
		for _, n := range docs {
			if err := os.Rename(filepath.Join(tmp, n), filepath.Join(docsDir, n)); err != nil {
				return a.etat(), err
			}
		}
	}
	if b, err = base.Ouvrir(filepath.Join(a.dossier, base.NomFichier), k.Base); err != nil {
		k.Effacer()
		return a.etat(), err
	}
	a.coffre, a.cles, a.base = c, k, b
	// Les dossiers réglés dans la sauvegarde peuvent être ceux d'un autre poste.
	if a.dossierDocuments() != docsDir {
		if docsDir == filepath.Join(a.dossier, "documents") {
			docsDir = ""
		}
		_ = a.base.PoserParam("dossier_documents", docsDir)
	}
	if _, err := os.Stat(a.dossierSauvegardes()); err != nil {
		_ = a.base.PoserParam("dossier_sauvegardes", "")
	}
	message, err := a.mettreANiveau()
	if err == nil {
		err = a.suivreAnnees()
	}
	if err == nil {
		err = a.ecrireConfiguration()
	}
	e := a.etat()
	e.Message = message
	if e.Message == "" {
		e.Message = "Sauvegarde restaurée. Les données d'avant sont gardées dans le dossier des sauvegardes."
	}
	return e, err
}

// extraire sort les seuls fichiers attendus, à plat, et rend les documents.
func extraire(archive, vers string) ([]string, error) {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return nil, errors.New("sauvegarde illisible")
	}
	defer func() { _ = z.Close() }()
	docs := []string{}
	for _, f := range z.File {
		nom := strings.TrimPrefix(f.Name, "documents/")
		switch {
		case f.Name == base.NomFichier || f.Name == coffre.NomFichier:
		case nomDocument.MatchString(nom):
			docs = append(docs, nom)
		default:
			continue
		}
		if err := sortir(f, filepath.Join(vers, nom)); err != nil {
			return nil, err
		}
	}
	return docs, nil
}

func sortir(f *zip.File, vers string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	w, err := os.OpenFile(vers, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, io.LimitReader(r, 2<<30))
	if e := w.Close(); err == nil {
		err = e
	}
	return err
}
