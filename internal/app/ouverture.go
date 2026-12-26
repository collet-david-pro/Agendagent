package app

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"agendagent/internal/base"
	"agendagent/internal/coffre"
	"agendagent/internal/metier"
)

// Phases de l'application.
const (
	phasePremier = "premier" // aucune donnée : choisir un mot de passe
	phaseVerrou  = "verrou"
	phaseOuvert  = "ouvert"
)

// Etat dit quel écran afficher.
type Etat struct {
	Phase    string `json:"phase"`
	Demo     bool   `json:"demo"`
	Version  string `json:"version"`
	Dossier  string `json:"dossier"`
	Portable bool   `json:"portable"`
	Message  string `json:"message"` // à montrer après l'ouverture
}

type attente struct {
	coffre *coffre.Coffre
	cles   *coffre.Cles
	code   string
}

// Etat est la première chose que l'interface demande.
func (a *App) Etat() Etat {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.etat()
}

func (a *App) etat() Etat {
	e := Etat{Phase: phaseOuvert, Demo: a.demo != nil, Version: Version, Dossier: a.dossier, Portable: a.config == ""}
	if a.base == nil {
		e.Phase = phaseVerrou
		if _, err := os.Stat(filepath.Join(a.dossier, coffre.NomFichier)); os.IsNotExist(err) {
			e.Phase = phasePremier
		}
	}
	return e
}

// PreparerCoffre prépare le mot de passe et rend le code de secours à noter.
// Rien n'est écrit avant ConfirmerCode.
func (a *App) PreparerCoffre(motDePasse string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.etat().Phase != phasePremier {
		return "", errors.New("un mot de passe existe déjà pour ces données")
	}
	if _, err := os.Stat(filepath.Join(a.dossier, base.NomFichier)); err == nil {
		return "", errors.New("ce dossier contient une base sans son fichier coffre.json : restaurez une sauvegarde, ou choisissez un autre dossier")
	}
	c, k, code, err := coffre.Creer(motDePasse)
	if err != nil {
		return "", err
	}
	a.attente = &attente{c, k, code}
	return code, nil
}

// ConfirmerCode vérifie que le code a été noté, puis crée les données.
func (a *App) ConfirmerCode(code string) (Etat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	t := a.attente
	if t == nil || a.etat().Phase != phasePremier {
		return a.etat(), errors.New("recommencez depuis le choix du mot de passe")
	}
	if coffre.NormaliserCode(code) != coffre.NormaliserCode(t.code) {
		return a.etat(), errors.New("ce n'est pas le code affiché")
	}
	if err := a.preparerDossier(); err != nil {
		return a.etat(), err
	}
	b, err := base.Ouvrir(filepath.Join(a.dossier, base.NomFichier), t.cles.Base)
	if err != nil {
		return a.etat(), err
	}
	j, _ := a.jour()
	if err = b.Amorcer(anneeAutour(j, "09-01")); err == nil {
		err = t.coffre.Ecrire(a.dossier)
	}
	if err == nil {
		err = a.ecrireConfiguration()
	}
	if err != nil {
		_ = b.Fermer()
		_ = os.Remove(filepath.Join(a.dossier, base.NomFichier)) // créé à l'instant, vide
		return a.etat(), err
	}
	a.coffre, a.cles, a.base, a.attente = t.coffre, t.cles, b, nil
	return a.etat(), a.suivreAnnees()
}

// Ouvrir déverrouille avec le mot de passe.
func (a *App) Ouvrir(motDePasse string) (Etat, error) {
	return a.deverrouiller(func(c *coffre.Coffre) (*coffre.Cles, error) { return c.OuvrirMotDePasse(motDePasse) })
}

// OuvrirAvecCode déverrouille avec le code de secours et change le mot de
// passe oublié.
func (a *App) OuvrirAvecCode(code, nouveau string) (Etat, error) {
	return a.deverrouiller(func(c *coffre.Coffre) (*coffre.Cles, error) {
		k, err := c.OuvrirCode(code)
		if err != nil {
			return nil, err
		}
		if err := c.ChangerMotDePasse(k, nouveau); err != nil {
			return nil, err
		}
		return k, c.Ecrire(a.dossier)
	})
}

// VerifierCode dit si le code de secours est bon, avant de demander un nouveau
// mot de passe.
func (a *App) VerifierCode(code string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	c, err := coffre.Lire(a.dossier)
	if err != nil {
		return err
	}
	k, err := c.OuvrirCode(code)
	k.Effacer()
	if errors.Is(err, coffre.ErrSecret) {
		return errors.New("ce code n'est pas le bon")
	}
	return err
}

func (a *App) deverrouiller(cle func(*coffre.Coffre) (*coffre.Cles, error)) (Etat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base != nil {
		return a.etat(), nil
	}
	c, err := coffre.Lire(a.dossier)
	if err != nil {
		return a.etat(), err
	}
	k, err := cle(c)
	if err != nil {
		if errors.Is(err, coffre.ErrSecret) {
			err = errors.New("ce mot de passe n'est pas le bon")
		}
		return a.etat(), err
	}
	chemin := filepath.Join(a.dossier, base.NomFichier)
	if _, err := os.Stat(chemin); err != nil {
		k.Effacer()
		return a.etat(), errors.New("la base est introuvable dans " + a.dossier + " : restaurez une sauvegarde")
	}
	b, err := base.Ouvrir(chemin, k.Base)
	if err != nil {
		k.Effacer()
		return a.etat(), err
	}
	a.coffre, a.cles, a.base = c, k, b
	message, err := a.mettreANiveau()
	if err == nil {
		err = a.suivreAnnees()
	}
	if err != nil {
		a.fermer()
		return a.etat(), err
	}
	a.sauvegardeDuJour()
	e := a.etat()
	e.Message = message
	return e, nil
}

// mettreANiveau convertit une base d'une version précédente, après en avoir
// gardé une copie.
func (a *App) mettreANiveau() (string, error) {
	oui, err := a.base.AConvertir()
	if err != nil || !oui {
		return "", err
	}
	v, _ := a.base.Version()
	nom, err := a.archiver(filepath.Join(a.dossier, "sauvegardes"), "avant-mise-a-jour-"+string(rune('0'+v%10)), false)
	if err != nil {
		return "", errors.New("mise à jour des données annulée, la copie de sécurité a échoué : " + err.Error())
	}
	if err := a.base.Convertir(); err != nil {
		return "", err
	}
	return "Vos données ont été adaptées à cette version. Une copie d'avant est gardée : " + filepath.Base(nom), nil
}

// Verrouiller ferme les données et revient au mot de passe.
func (a *App) Verrouiller() Etat {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.quitterDemo()
	a.fermer()
	return a.etat()
}

// ChangerMotDePasse demande le mot de passe actuel.
func (a *App) ChangerMotDePasse(actuel, nouveau string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.controler(actuel); err != nil {
		return err
	}
	copie := *a.coffre
	if err := copie.ChangerMotDePasse(a.cles, nouveau); err != nil {
		return err
	}
	if err := copie.Ecrire(a.dossier); err != nil {
		return err
	}
	a.coffre = &copie
	return nil
}

// PreparerNouveauCode tire un nouveau code ; l'ancien reste valable jusqu'à
// ConfirmerNouveauCode.
func (a *App) PreparerNouveauCode(actuel string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.controler(actuel); err != nil {
		return "", err
	}
	a.attente = &attente{code: coffre.NouveauCode()}
	return a.attente.code, nil
}

// ConfirmerNouveauCode remplace le code de secours.
func (a *App) ConfirmerNouveauCode(code string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil || a.attente == nil {
		return errors.New("recommencez depuis les paramètres")
	}
	if coffre.NormaliserCode(code) != coffre.NormaliserCode(a.attente.code) {
		return errors.New("ce n'est pas le code affiché")
	}
	copie := *a.coffre
	if err := copie.ChangerCode(a.cles, code); err != nil {
		return err
	}
	if err := copie.Ecrire(a.dossier); err != nil {
		return err
	}
	a.coffre, a.attente = &copie, nil
	return nil
}

func (a *App) controler(actuel string) error {
	if a.demo != nil {
		return errors.New("la démonstration n'a pas de mot de passe")
	}
	if a.base == nil {
		return errFerme
	}
	k, err := a.coffre.OuvrirMotDePasse(actuel)
	if err != nil {
		return errors.New("le mot de passe actuel n'est pas le bon")
	}
	k.Effacer()
	return nil
}

// ---------- années ----------

// anneeAutour donne l'année qui contient x, débutant au jour mmjj (« 09-01 »).
func anneeAutour(x, mmjj string) metier.Annee {
	debut := x[:4] + "-" + mmjj
	if debut > x {
		debut = metier.Texte(metier.Jour(debut).AddDate(-1, 0, 0))
	}
	return metier.Annee{Debut: debut, Fin: metier.Texte(metier.Jour(debut).AddDate(1, 0, -1))}
}

// suivreAnnees fait exister l'année en cours et la suivante. Au changement
// d'année, rien d'autre n'est à faire : tout est daté. Les réglages, les
// semaines types et les secteurs non préparés continuent, les contrats non.
func (a *App) suivreAnnees() error {
	d, err := a.donnees()
	if err != nil {
		return err
	}
	j, _ := a.jour()
	cree := false
	for n := len(d.Annees); n == 0 || !(d.Annees[n-1].Debut > j); n = len(d.Annees) {
		if n > 60 {
			return errors.New("la date de l'ordinateur semble incorrecte : " + metier.DateCourte(j))
		}
		an := anneeAutour(j, "09-01")
		if n > 0 {
			debut := metier.Plus(d.Annees[n-1].Fin, 1)
			an = metier.Annee{Debut: debut, Fin: metier.Texte(metier.Jour(debut).AddDate(1, 0, -1))}
		}
		if _, err := a.base.CreerAnnee(an.Debut, an.Fin); err != nil {
			return err
		}
		cree = true
		if d, err = a.donnees(); err != nil {
			return err
		}
	}
	if cree {
		return a.poserFeries(d)
	}
	return nil
}

func (a *App) maintenant() time.Time {
	if a.demo != nil {
		return metier.Jour(a.demo.jour).Add(demoMinute * time.Minute)
	}
	return a.horloge()
}
