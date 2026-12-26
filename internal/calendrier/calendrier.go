// Package calendrier fournit les jours fériés et les vacances scolaires.
//
// Les jours fériés sont calculés sur le poste : ils sont donc toujours là, même
// sans internet. Les vacances viennent du ministère de l'Éducation nationale
// (data.education.gouv.fr) et les fériés sont confirmés par
// calendrier.api.gouv.fr. Les deux sources sont sous Licence Ouverte 2.0.
//
// Seules des lectures sont faites : aucune donnée de l'établissement ni des
// agents n'est envoyée, à part le nom de l'académie demandée.
package calendrier

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	_ "time/tzdata" // Windows n'a pas la base des fuseaux horaires

	"agendagent/internal/metier"
)

// Adresses des sources, remplacées dans les essais.
var (
	sourceVacances = "https://data.education.gouv.fr/api/explore/v2.1/catalog/datasets/fr-en-calendrier-scolaire/records"
	sourceFeries   = "https://calendrier.api.gouv.fr/jours-feries"
)

// Academie relie un nom d'académie à sa zone de vacances et de jours fériés.
type Academie struct {
	Nom        string `json:"nom"`
	Zone       string `json:"zone"`
	ZoneFeries string `json:"zoneFeries"`
}

// Academies est la liste proposée dans les réglages.
var Academies = []Academie{
	{"Aix-Marseille", "zone B", "metropole"}, {"Amiens", "zone B", "metropole"}, {"Besançon", "zone A", "metropole"},
	{"Bordeaux", "zone A", "metropole"}, {"Clermont-Ferrand", "zone A", "metropole"}, {"Corse", "Corse", "metropole"},
	{"Créteil", "zone C", "metropole"}, {"Dijon", "zone A", "metropole"}, {"Grenoble", "zone A", "metropole"},
	{"Guadeloupe", "Guadeloupe", "guadeloupe"}, {"Guyane", "Guyane", "guyane"}, {"Lille", "zone B", "metropole"},
	{"Limoges", "zone A", "metropole"}, {"Lyon", "zone A", "metropole"}, {"Martinique", "Martinique", "martinique"},
	{"Mayotte", "Mayotte", "mayotte"}, {"Montpellier", "zone C", "metropole"}, {"Nancy-Metz", "zone B", "metropole"},
	{"Nantes", "zone B", "metropole"}, {"Nice", "zone B", "metropole"}, {"Normandie", "zone B", "metropole"},
	{"Nouvelle Calédonie", "Nouvelle-Calédonie", "nouvelle-caledonie"}, {"Orléans-Tours", "zone B", "metropole"}, {"Paris", "zone C", "metropole"},
	{"Poitiers", "zone A", "metropole"}, {"Polynésie", "Polynésie", "polynesie-francaise"}, {"Reims", "zone B", "metropole"},
	{"Rennes", "zone B", "metropole"}, {"Réunion", "Réunion", "la-reunion"}, {"Saint Pierre et Miquelon", "Saint-Pierre-et-Miquelon", "saint-pierre-et-miquelon"},
	{"Strasbourg", "zone B", "alsace-moselle"}, {"Toulouse", "zone C", "metropole"}, {"Versailles", "zone C", "metropole"},
	{"Wallis et Futuna", "Wallis-et-Futuna", "wallis-et-futuna"},
}

// ZonesFeries sont les listes de jours fériés possibles.
var ZonesFeries = []struct {
	Code string `json:"code"`
	Nom  string `json:"nom"`
}{
	{"metropole", "Métropole"}, {"alsace-moselle", "Alsace et Moselle"}, {"guadeloupe", "Guadeloupe"}, {"guyane", "Guyane"},
	{"la-reunion", "La Réunion"}, {"martinique", "Martinique"}, {"mayotte", "Mayotte"}, {"nouvelle-caledonie", "Nouvelle-Calédonie"},
	{"polynesie-francaise", "Polynésie française"}, {"saint-barthelemy", "Saint-Barthélemy"}, {"saint-martin", "Saint-Martin"},
	{"saint-pierre-et-miquelon", "Saint-Pierre-et-Miquelon"}, {"wallis-et-futuna", "Wallis-et-Futuna"},
}

// abolition est le jour férié propre à chaque territoire (mois, jour).
var abolition = map[string][2]int{"guadeloupe": {5, 27}, "guyane": {6, 10}, "martinique": {5, 22}, "mayotte": {4, 27}, "la-reunion": {12, 20}, "saint-barthelemy": {10, 9}, "saint-martin": {5, 28}}

// Feries calcule les jours fériés entre deux dates.
func Feries(zone, du, au string) map[string]string {
	r := map[string]string{}
	if !metier.DateValide(du) || !metier.DateValide(au) {
		return r
	}
	for an := metier.Jour(du).Year(); an <= metier.Jour(au).Year(); an++ {
		poser := func(t time.Time, nom string) {
			if x := metier.Texte(t); x >= du && x <= au {
				r[x] = nom
			}
		}
		fixe := func(m, j int, nom string) { poser(time.Date(an, time.Month(m), j, 0, 0, 0, 0, time.UTC), nom) }
		p := paques(an)
		fixe(1, 1, "Jour de l'an")
		poser(p.AddDate(0, 0, 1), "Lundi de Pâques")
		fixe(5, 1, "1er mai")
		fixe(5, 8, "8 mai")
		poser(p.AddDate(0, 0, 39), "Ascension")
		poser(p.AddDate(0, 0, 50), "Lundi de Pentecôte")
		fixe(7, 14, "14 juillet")
		fixe(8, 15, "Assomption")
		fixe(11, 1, "Toussaint")
		fixe(11, 11, "11 novembre")
		fixe(12, 25, "Noël")
		if zone == "alsace-moselle" {
			poser(p.AddDate(0, 0, -2), "Vendredi saint")
			fixe(12, 26, "Saint-Étienne")
		}
		if a, ok := abolition[zone]; ok {
			fixe(a[0], a[1], "Abolition de l'esclavage")
		}
	}
	return r
}

// paques applique le calcul grégorien (Meeus, Jones et Butcher).
func paques(an int) time.Time {
	a, b, c := an%19, an/100, an%100
	d, e := b/4, b%4
	g := (8*b + 13) / 25
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 19*l) / 433
	mois := (h + l - 7*m + 90) / 25
	jour := (h + l - 7*m + 33*mois + 19) % 32
	return time.Date(an, time.Month(mois), jour, 0, 0, 0, 0, time.UTC)
}

// Resultat est ce qu'une synchronisation a trouvé.
type Resultat struct {
	Vacances  []metier.Vacances
	Feries    map[string]string
	Incomplet bool // la fin des vacances d'été n'est pas encore publiée
}

// Telecharger lit les vacances d'une académie et les fériés d'une zone.
func Telecharger(ctx context.Context, academie, zoneFeries, du, au string) (*Resultat, error) {
	r := &Resultat{Feries: Feries(zoneFeries, du, au)}
	q := url.Values{}
	q.Set("where", fmt.Sprintf("location=%q and end_date>=date'%s' and start_date<=date'%s'", academie, metier.Plus(du, -1), au))
	q.Set("limit", "100")
	var v struct {
		Results []struct {
			Description string `json:"description"`
			Population  string `json:"population"`
			Debut       string `json:"start_date"`
			Fin         string `json:"end_date"`
		} `json:"results"`
	}
	if err := lireJSON(ctx, sourceVacances+"?"+q.Encode(), &v); err != nil {
		return nil, err
	}
	profs := false // l'été a parfois deux lignes, élèves et enseignants
	for _, l := range v.Results {
		profs = profs || l.Population == "Enseignants"
	}
	for _, l := range v.Results {
		if profs && l.Population == "Élèves" && strings.Contains(l.Description, "Été") {
			continue
		}
		d, err1 := jourLocal(l.Debut)
		f, err2 := jourLocal(l.Fin)
		if err1 != nil || err2 != nil {
			continue
		}
		nom := nomVacances(l.Description)
		if nom == "Abolition de l'esclavage" {
			continue // déjà dans les jours fériés
		}
		if strings.HasPrefix(l.Description, "Début des") {
			// Seul le premier jour est publié : l'été est prolongé jusqu'au 31 août.
			// Dans l'hémisphère sud, où il commence en décembre, jusqu'à fin janvier.
			if f = d[:4] + "-08-31"; f < d {
				f = metier.Texte(time.Date(metier.Jour(d).Year()+1, 1, 31, 0, 0, 0, 0, time.UTC))
			}
			r.Incomplet = true
		} else if f > d {
			f = metier.Plus(f, -1) // la source donne le jour de la reprise
		}
		if f >= du && f >= d {
			r.Vacances = append(r.Vacances, metier.Vacances{Nom: nom, Debut: d, Fin: f})
		}
	}
	if len(r.Vacances) == 0 {
		return nil, fmt.Errorf("aucune date de vacances publiée pour %s sur cette période", academie)
	}
	sort.Slice(r.Vacances, func(i, j int) bool { return r.Vacances[i].Debut < r.Vacances[j].Debut })
	// Une même période peut être publiée une fois par public : on la réunit.
	unies := r.Vacances[:1]
	for _, v := range r.Vacances[1:] {
		if d := &unies[len(unies)-1]; v.Nom == d.Nom && v.Debut <= d.Fin {
			d.Fin = max(d.Fin, v.Fin)
			continue
		}
		unies = append(unies, v)
	}
	r.Vacances = unies

	// Confirmation des jours fériés ; en cas d'échec, le calcul suffit.
	for an := metier.Jour(du).Year(); an <= metier.Jour(au).Year(); an++ {
		m := map[string]string{}
		if lireJSON(ctx, fmt.Sprintf("%s/%s/%d.json", sourceFeries, url.PathEscape(zoneFeries), an), &m) != nil {
			continue
		}
		for x, nom := range m {
			if _, ok := r.Feries[x]; !ok && metier.DateValide(x) && x >= du && x <= au {
				r.Feries[x] = nom
			}
		}
	}
	return r, nil
}

// nomVacances raccourcit « Vacances de la Toussaint » en « Toussaint ».
func nomVacances(s string) string {
	s = strings.ReplaceAll(s, "’", "'")
	for _, p := range []string{"Début des Vacances d'", "Vacances de la ", "Vacances de ", "Vacances d'"} {
		if t, ok := strings.CutPrefix(s, p); ok {
			return metier.Capitale(t)
		}
	}
	return s
}

// jourLocal convertit une date universelle en jour français : « 2026-12-18
// 23:00 UTC » est le 19 décembre.
func jourLocal(s string) (string, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return "", err
	}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return "", err
	}
	return metier.Texte(t.In(paris)), nil
}

func lireJSON(ctx context.Context, adresse string, vers any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Agendagent")
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("pas de connexion au calendrier officiel")
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return fmt.Errorf("le calendrier officiel ne répond pas (code %d)", rep.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(rep.Body, 1<<20)).Decode(vers)
}
