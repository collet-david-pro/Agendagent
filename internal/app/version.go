package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// À l'ouverture, l'application demande à GitHub le numéro de la dernière
// version publiée. C'est une simple lecture : rien n'est envoyé sur les agents
// ou l'établissement, rien n'est téléchargé. Se coupe dans les paramètres.

// AdresseReleases est la page des versions publiées.
const AdresseReleases = "https://github.com/collet-david-pro/Agendagent/releases"

var adresseDerniere = "https://api.github.com/repos/collet-david-pro/Agendagent/releases/latest"

// NouvelleVersion est plus récente que celle installée.
type NouvelleVersion struct {
	Version string `json:"version"`
	Adresse string `json:"adresse"`
}

// ChercherVersion rend nil s'il n'y a rien de neuf, pas de réseau, ou si la
// vérification est coupée.
func (a *App) ChercherVersion() *NouvelleVersion {
	a.mu.Lock()
	non := a.base == nil || a.demo != nil || a.base.Param("verifier_version", "1") != "1" || strings.Contains(Version, "-dev")
	a.mu.Unlock()
	if non {
		return nil
	}
	ctx, fin := context.WithTimeout(context.Background(), 8*time.Second)
	defer fin()
	n := derniereVersion(ctx)
	if n == nil || !plusRecente(n.Version, Version) {
		return nil
	}
	return n
}

// OuvrirVersion ouvre la page de la version dans le navigateur.
func (a *App) OuvrirVersion(adresse string) {
	if !strings.HasPrefix(adresse, AdresseReleases) {
		adresse = AdresseReleases
	}
	a.dial.Naviguer(adresse)
}

func derniereVersion(ctx context.Context) *NouvelleVersion {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresseDerniere, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Agendagent")
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = rep.Body.Close() }()
	var r struct {
		Tag     string `json:"tag_name"`
		Adresse string `json:"html_url"`
	}
	if rep.StatusCode != http.StatusOK || json.NewDecoder(http.MaxBytesReader(nil, rep.Body, 1<<20)).Decode(&r) != nil {
		return nil
	}
	if !strings.HasPrefix(r.Adresse, AdresseReleases) {
		r.Adresse = AdresseReleases
	}
	return &NouvelleVersion{strings.TrimPrefix(r.Tag, "v"), r.Adresse}
}

// plusRecente compare « 1.2.10 » et « 1.2.9 ». Une préversion « 1.3.0-beta »
// est plus ancienne que « 1.3.0 ».
func plusRecente(nouvelle, actuelle string) bool {
	n, nPre := decouper(nouvelle)
	c, cPre := decouper(actuelle)
	if n == nil || c == nil {
		return false
	}
	for i := range 3 {
		if n[i] != c[i] {
			return n[i] > c[i]
		}
	}
	return !nPre && cPre
}

func decouper(v string) ([]int, bool) {
	v, pre, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), "v"), "-")
	l := strings.Split(v, ".")
	if len(l) != 3 {
		return nil, false
	}
	r := make([]int, 3)
	for i, p := range l {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		r[i] = n
	}
	return r, pre != ""
}
