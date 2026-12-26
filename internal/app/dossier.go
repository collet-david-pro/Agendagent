package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"agendagent/internal/coffre"
)

// NomDossier est le dossier des données de la version portable, à côté de
// l'exécutable.
const NomDossier = "agendagent_donnees"

type configuration struct {
	Dossier string `json:"dossier"`
}

// LireConfiguration donne le dossier des données d'une version installée.
func LireConfiguration(fichier string) string {
	var c configuration
	if b, err := os.ReadFile(fichier); err == nil && json.Unmarshal(b, &c) == nil && c.Dossier != "" {
		return c.Dossier
	}
	maison, err := os.UserHomeDir()
	if err != nil {
		maison = "."
	}
	return filepath.Join(maison, "Documents", "Agend'agent")
}

func (a *App) ecrireConfiguration() error {
	if a.config == "" {
		return nil
	}
	b, err := json.MarshalIndent(configuration{a.dossier}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.config), 0o700); err != nil {
		return err
	}
	return os.WriteFile(a.config, b, 0o600)
}

// ChoisirDossier change le dossier des données, au premier lancement. Si le
// dossier choisi contient déjà des données, elles seront ouvertes.
func (a *App) ChoisirDossier() (Etat, error) {
	if a.config == "" {
		return a.Etat(), errors.New("la version portable garde ses données à côté du programme")
	}
	d, err := a.dial.Dossier("Où garder les données ?", filepath.Dir(a.dossier))
	if err != nil || d == "" {
		return a.Etat(), err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base != nil {
		return a.etat(), errors.New("verrouillez d'abord l'application")
	}
	if _, err := os.Stat(filepath.Join(d, coffre.NomFichier)); err != nil {
		if l, err := os.ReadDir(d); err == nil && len(l) > 0 && filepath.Base(d) != "Agend'agent" {
			d = filepath.Join(d, "Agend'agent") // pas de mélange avec d'autres fichiers
		}
	}
	avant := a.dossier
	a.dossier = d
	if err := a.preparerDossier(); err != nil {
		a.dossier = avant
		return a.etat(), err
	}
	return a.etat(), a.ecrireConfiguration()
}

// preparerDossier crée le dossier et vérifie qu'on peut y écrire.
func (a *App) preparerDossier() error {
	if err := os.MkdirAll(a.dossier, 0o700); err != nil {
		return errors.New("impossible de créer le dossier " + a.dossier)
	}
	f, err := os.CreateTemp(a.dossier, "essai-*")
	if err != nil {
		return errors.New("impossible d'écrire dans le dossier " + a.dossier)
	}
	_ = f.Close()
	return os.Remove(f.Name())
}
