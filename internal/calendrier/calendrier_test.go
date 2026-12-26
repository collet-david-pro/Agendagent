package calendrier

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFeries(t *testing.T) {
	f := Feries("metropole", "2026-09-01", "2028-08-31")
	for x, nom := range map[string]string{"2026-11-11": "11 novembre", "2027-03-29": "Lundi de Pâques", "2027-05-06": "Ascension", "2027-05-17": "Lundi de Pentecôte", "2028-04-17": "Lundi de Pâques", "2028-05-25": "Ascension"} {
		if f[x] != nom {
			t.Errorf("%s : %q", x, f[x])
		}
	}
	if len(f) != 22 {
		t.Errorf("%d fériés sur deux ans", len(f))
	}
	if a := Feries("alsace-moselle", "2027-01-01", "2027-12-31"); len(a) != 13 || a["2027-03-26"] == "" {
		t.Errorf("Alsace-Moselle : %v", a)
	}
	if a := Feries("la-reunion", "2027-01-01", "2027-12-31"); a["2027-12-20"] == "" {
		t.Error("La Réunion")
	}
}

const reponse = `{"results":[
{"description":"Vacances de Noël","population":"-","start_date":"2026-12-18T23:00:00+00:00","end_date":"2027-01-03T23:00:00+00:00"},
{"description":"Pont de l'Ascension","population":"-","start_date":"2027-05-06T22:00:00+00:00","end_date":"2027-05-06T22:00:00+00:00"},
{"description":"Vacances d'Été","population":"Élèves","start_date":"2027-07-02T22:00:00+00:00","end_date":"2027-09-01T22:00:00+00:00"},
{"description":"Vacances d'Été","population":"Enseignants","start_date":"2027-07-02T22:00:00+00:00","end_date":"2027-08-31T22:00:00+00:00"},
{"description":"Début des Vacances d'Été","population":"-","start_date":"2028-07-03T22:00:00+00:00","end_date":"2028-07-03T22:00:00+00:00"}]}`

func TestTelecharger(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "2027.json") {
			_, _ = w.Write([]byte(`{"2027-06-01":"Fête locale"}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, ".json") {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte(reponse))
	}))
	defer s.Close()
	v, f := sourceVacances, sourceFeries
	sourceVacances, sourceFeries = s.URL, s.URL
	defer func() { sourceVacances, sourceFeries = v, f }()

	r, err := Telecharger(context.Background(), "Amiens", "metropole", "2026-09-01", "2028-08-31")
	if err != nil {
		t.Fatal(err)
	}
	attendu := [][3]string{{"Noël", "2026-12-19", "2027-01-03"}, {"Pont de l'Ascension", "2027-05-07", "2027-05-07"}, {"Été", "2027-07-03", "2027-08-31"}, {"Été", "2028-07-04", "2028-08-31"}}
	if len(r.Vacances) != len(attendu) || !r.Incomplet {
		t.Fatalf("%+v", r.Vacances)
	}
	for i, a := range attendu {
		if g := r.Vacances[i]; g.Nom != a[0] || g.Debut != a[1] || g.Fin != a[2] {
			t.Errorf("%+v au lieu de %v", g, a)
		}
	}
	if r.Feries["2027-06-01"] == "" || r.Feries["2028-04-17"] == "" {
		t.Error("fériés non fusionnés")
	}
}

// TestEnLigne interroge les vraies sources : AGENDAGENT_EN_LIGNE=1.
func TestEnLigne(t *testing.T) {
	if os.Getenv("AGENDAGENT_EN_LIGNE") == "" {
		t.Skip("essai en ligne non demandé")
	}
	ctx, fin := context.WithTimeout(context.Background(), 20*time.Second)
	defer fin()
	for _, a := range Academies {
		r, err := Telecharger(ctx, a.Nom, a.ZoneFeries, "2026-09-01", "2027-08-31")
		if err != nil {
			t.Errorf("%s : %v", a.Nom, err)
			continue
		}
		t.Log(a.Nom, r.Vacances, len(r.Feries))
	}
}
