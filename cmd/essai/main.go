// Commande essai : sert l'interface compilée avec le vrai moteur, par HTTP,
// pour la parcourir dans un navigateur (make essai). Ne fait pas partie de
// l'application livrée et n'écoute que sur ce poste.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"agendagent/internal/app"
)

// faux remplace les fenêtres du système : les essais disent d'avance quel
// fichier est « choisi ».
type faux struct {
	mu     sync.Mutex
	chemin string
	visite string
}

func (f *faux) lire() (string, error) { f.mu.Lock(); defer f.mu.Unlock(); return f.chemin, nil }

func (f *faux) Ouvrir(_, _, _ string) (string, error)         { return f.lire() }
func (f *faux) Enregistrer(_, _, _, _ string) (string, error) { return f.lire() }
func (f *faux) Dossier(_, _ string) (string, error)           { return f.lire() }
func (f *faux) Naviguer(x string)                             { f.mu.Lock(); f.visite = x; f.mu.Unlock() }

// Le même appel que dans Wails : window.go.app.App.Methode(...).
const pont = `<script>window.go={app:{App:new Proxy({},{get:(_,m)=>async(...a)=>{const r=await fetch('/rpc/'+m,{method:'POST',body:JSON.stringify(a)});const j=await r.json();if('erreur' in j)throw j.erreur;return j.valeur}})}}</script>`

func main() {
	dossier := flag.String("dossier", "", "dossier des données (vide : temporaire)")
	web := flag.String("web", "frontend/dist", "interface compilée")
	adresse := flag.String("adresse", "127.0.0.1:0", "adresse d'écoute")
	flag.Parse()
	if *dossier == "" {
		d, err := os.MkdirTemp("", "agendagent-essai-")
		if err != nil {
			log.Fatal(err)
		}
		*dossier = d
	}

	var mu sync.Mutex
	var decalage time.Duration
	f := &faux{}
	a := app.NewEssai(filepath.Join(*dossier, "donnees"), filepath.Join(*dossier, "configuration.json"), f, func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return time.Now().Add(decalage)
	})
	service := reflect.ValueOf(a)

	mux := http.NewServeMux()
	repondre := func(w http.ResponseWriter, v map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("POST /rpc/{methode}", func(w http.ResponseWriter, r *http.Request) {
		m := service.MethodByName(r.PathValue("methode"))
		var brut []json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&brut); err != nil || !m.IsValid() || m.Type().NumIn() != len(brut) {
			repondre(w, map[string]any{"erreur": "appel incorrect : " + r.PathValue("methode")})
			return
		}
		args := make([]reflect.Value, len(brut))
		for i := range brut {
			x := reflect.New(m.Type().In(i))
			if err := json.Unmarshal(brut[i], x.Interface()); err != nil {
				repondre(w, map[string]any{"erreur": fmt.Sprintf("%s, argument %d : %v", r.PathValue("methode"), i+1, err)})
				return
			}
			args[i] = x.Elem()
		}
		rep := map[string]any{"valeur": nil}
		for _, x := range m.Call(args) {
			if err, ok := x.Interface().(error); ok {
				rep = map[string]any{"erreur": err.Error()}
			} else if x.Type() != reflect.TypeFor[error]() {
				rep["valeur"] = x.Interface()
			}
		}
		repondre(w, rep)
	})
	// Réglages des essais : fichier « choisi », date du jour.
	mux.HandleFunc("POST /essai/{quoi}", func(w http.ResponseWriter, r *http.Request) {
		v := r.FormValue("v")
		switch r.PathValue("quoi") {
		case "fichier":
			f.mu.Lock()
			f.chemin = v
			f.mu.Unlock()
		case "date":
			t, err := time.ParseInLocation("2006-01-02 15:04", v, time.Local)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			decalage = time.Until(t)
			mu.Unlock()
		}
		repondre(w, map[string]any{"visite": f.visite})
	})
	fichiers := http.FileServer(http.Dir(*web))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			fichiers.ServeHTTP(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join(*web, "index.html"))
		if err != nil {
			http.Error(w, "compilez d'abord l'interface : npm run build", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(strings.Replace(string(b), "<head>", "<head>"+pont, 1)))
	})

	l, err := net.Listen("tcp", *adresse)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s\n%s\n", l.Addr(), *dossier)
	log.Fatal(http.Serve(l, app.Middleware(a)(mux)))
}
