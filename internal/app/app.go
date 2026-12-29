// Package app relie l'interface au moteur. Chaque méthode publique d'App est
// appelable depuis l'écran ; elle vérifie la saisie, puis lit ou écrit la base.
package app

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"agendagent/internal/base"
	"agendagent/internal/coffre"
	"agendagent/internal/metier"
)

// Version de l'application, remplacée à la compilation (-ldflags).
var Version = "1.1.0-dev"

// Dialogues ouvre les fenêtres du système ; remplacé dans les essais.
type Dialogues interface {
	Ouvrir(titre, nature, motif string) (string, error)
	Enregistrer(titre, nom, nature, motif string) (string, error)
	Dossier(titre, depart string) (string, error)
	Naviguer(adresse string)
}

// App est le service unique exposé à l'interface.
type App struct {
	ctx  context.Context
	dial Dialogues

	mu      sync.Mutex
	dossier string // dossier des données
	config  string // fichier de réglage du poste (version installée)
	coffre  *coffre.Coffre
	cles    *coffre.Cles
	base    *base.Base
	attente *attente // coffre ou code pas encore confirmé
	demo    *modeDemo
	apercus map[string]apercu
	choix   map[string]string // fichiers choisis par l'utilisateur
	horloge func() time.Time
}

// Erreurs communes.
var (
	errFerme  = errors.New("les données sont verrouillées")
	errPassee = errors.New("cette année est terminée : elle se consulte et s'imprime, mais ne se modifie plus")
)

// New crée le service. config est vide pour la version portable.
func New(dossier, config string) *App {
	return &App{ctx: context.Background(), dossier: dossier, config: config, dial: wailsDialogues{}, apercus: map[string]apercu{}, choix: map[string]string{}, horloge: time.Now}
}

// Startup est appelé par Wails à l'ouverture de la fenêtre.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.dial = wailsDialogues{ctx}
}

// Shutdown ferme proprement la base.
func (a *App) Shutdown(context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.quitterDemo()
	a.fermer()
}

// fermer verrouille : base fermée, clés effacées, aperçus oubliés.
func (a *App) fermer() {
	if a.base != nil {
		_ = a.base.Fermer()
	}
	a.cles.Effacer()
	a.base, a.cles, a.attente = nil, nil, nil
	a.apercus, a.choix = map[string]apercu{}, map[string]string{}
}

// donnees rend l'instantané ; la base doit être ouverte.
func (a *App) donnees() (*metier.Donnees, error) {
	if a.base == nil {
		return nil, errFerme
	}
	return a.base.Donnees()
}

// jour rend la date et l'heure, réelles ou simulées par la démonstration.
func (a *App) jour() (string, int) {
	if a.demo != nil {
		return a.demo.jour, demoMinute
	}
	t := a.horloge()
	return t.Format("2006-01-02"), t.Hour()*60 + t.Minute()
}

// modifiable vérifie qu'on peut écrire aux dates données : ni dans une année
// terminée, ni dans une année qui n'existe pas encore.
func (a *App) modifiable(dates ...string) (*metier.Donnees, error) {
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	j, _ := a.jour()
	for _, x := range dates {
		if !metier.DateValide(x) {
			return nil, errors.New("une date est manquante ou incorrecte")
		}
		an, ok := d.AnneeDe(x)
		if !ok {
			return nil, errors.New("le " + metier.DateCourte(x) + " est en dehors des années gérées par l'application")
		}
		if an.Fin < j {
			return nil, errPassee
		}
	}
	return d, nil
}

// annee retrouve une année par sa date de début ; vide : l'année en cours.
func (a *App) annee(d *metier.Donnees, debut string) metier.Annee {
	j, _ := a.jour()
	for _, an := range d.Annees {
		if an.Debut == debut || (debut == "" && an.Contient(j)) {
			return an
		}
	}
	an, _ := d.AnneeDe(j)
	return an
}

// reference donne la date à laquelle on regarde une année : aujourd'hui, la fin
// d'une année passée, le début d'une année à venir.
func (a *App) reference(an metier.Annee) string {
	j, _ := a.jour()
	return min(max(j, an.Debut), an.Fin)
}

func (a *App) dossierDocuments() string {
	if a.demo != nil {
		return filepath.Join(a.demo.dossier, "documents")
	}
	if d := a.base.Param("dossier_documents", ""); d != "" {
		return d
	}
	return filepath.Join(a.dossier, "documents")
}
