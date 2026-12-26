package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"agendagent/internal/base"
	"agendagent/internal/metier"
	"agendagent/internal/pdf"
)

const (
	mention     = pdf.Mention
	tailleMaxi  = 30 << 20
	pdfNature   = "Document PDF (*.pdf)"
	pdfMotif    = "*.pdf"
	limiteApers = 6
)

func jeton() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------- documents rangés ----------

// ranger chiffre un PDF et l'inscrit dans la base.
func (a *App) ranger(contenu []byte, d *base.Document) error {
	d.Fichier, d.Taille = jeton()+".agd", int64(len(contenu))
	c, err := a.cles.Chiffrer(d.Fichier, contenu)
	if err != nil {
		return err
	}
	dossier := a.dossierDocuments()
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return errors.New("impossible de créer le dossier des documents : " + dossier)
	}
	p := filepath.Join(dossier, d.Fichier)
	if err := os.WriteFile(p, c, 0o600); err != nil {
		return errors.New("impossible d'écrire dans le dossier des documents : " + dossier)
	}
	if err := a.base.AjouterDocument(d); err != nil {
		_ = os.Remove(p)
		return err
	}
	return nil
}

func (a *App) lireDocument(id int64) (base.Document, []byte, error) {
	if a.base == nil {
		return base.Document{}, nil, errFerme
	}
	d, err := a.base.Document(id)
	if err != nil {
		return d, nil, err
	}
	b, err := os.ReadFile(filepath.Join(a.dossierDocuments(), d.Fichier))
	if err != nil {
		return d, nil, errors.New("le fichier de « " + d.Nom + " » est introuvable dans le dossier des documents")
	}
	b, err = a.cles.Dechiffrer(d.Fichier, b)
	return d, b, err
}

// FichierChoisi est un PDF choisi, pas encore ajouté.
type FichierChoisi struct {
	Jeton  string `json:"jeton"`
	Nom    string `json:"nom"`
	Taille int64  `json:"taille"`
}

// ChoisirPDF ouvre la fenêtre de choix d'un document.
func (a *App) ChoisirPDF() (*FichierChoisi, error) {
	p, err := a.dial.Ouvrir("Choisir un PDF", pdfNature, pdfMotif)
	if err != nil || p == "" {
		return nil, err
	}
	i, err := os.Stat(p)
	if err != nil {
		return nil, errors.New("fichier illisible")
	}
	if i.Size() > tailleMaxi {
		return nil, errors.New("ce fichier dépasse 30 Mo : numérisez-le en qualité plus basse")
	}
	f := &FichierChoisi{jeton(), filepath.Base(p), i.Size()}
	a.mu.Lock()
	a.choix[f.Jeton] = p
	a.mu.Unlock()
	return f, nil
}

// AjouterDocument range un contrat ou un ordre de mission signé. Aucun autre
// type n'existe.
func (a *App) AjouterDocument(jeton, genre, nom string, agent, mission int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(a.choix[jeton])
	if err != nil {
		return errors.New("choisissez de nouveau le fichier")
	}
	if !pdf.Valide(b) {
		return errors.New("ce fichier n'est pas un PDF lisible, ou il est protégé par un mot de passe")
	}
	j, _ := a.jour()
	x := base.Document{Genre: genre, Nom: nomFichier(nom), AjouteLe: j}
	switch genre {
	case "contrat":
		if d.Agent(agent) == nil {
			return errors.New("choisissez l'agent")
		}
		x.Agent = agent
	case "mission":
		if trouverMission(d, mission) == nil {
			return errors.New("choisissez la mission")
		}
		x.Mission, x.Signe = mission, true
	default:
		return errors.New("seuls les contrats et les ordres de mission sont acceptés")
	}
	return a.ranger(b, &x)
}

// nomFichier nettoie un nom pour Windows et garantit l'extension.
func nomFichier(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`\/:*?"<>|`, r) {
			return ' '
		}
		return r
	}, s))
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, ".pdf"), ".PDF"))
	if s == "" {
		s = "Document"
	}
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120])
	}
	return s + ".pdf"
}

// RenommerDocument change le nom affiché.
func (a *App) RenommerDocument(id int64, nom string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	d, err := a.base.Document(id)
	if err != nil {
		return err
	}
	return a.base.ModifierDocument(id, nomFichier(nom), d.Signe)
}

// SupprimerDocument efface un document et son fichier.
func (a *App) SupprimerDocument(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	d, err := a.base.Document(id)
	if err != nil {
		return err
	}
	if err := a.base.SupprimerDocument(id); err != nil {
		return err
	}
	a.effacerFichiers([]string{d.Fichier})
	return nil
}

// VoirDocument prépare l'affichage d'un document rangé.
func (a *App) VoirDocument(id int64) (*Apercu, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, b, err := a.lireDocument(id)
	if err != nil {
		return nil, err
	}
	return a.montrer(d.Nom, b, false), nil
}

// ---------- ordres de mission ----------

func (a *App) contextePDF(d *metier.Donnees, an metier.Annee, etab int64, a3 bool) *pdf.Contexte {
	j, _ := a.jour()
	c := &pdf.Contexte{D: d, An: an, Jour: j, Etab: etab, A3: a3, Logo: a.base.Logo}
	if a.demo != nil {
		c.Marque = "Démonstration"
	}
	return c
}

func (a *App) ordre(d *metier.Donnees, m *metier.Mission, signataire int64, a3 bool) ([]byte, error) {
	l, err := a.base.Signataires()
	if err != nil {
		return nil, err
	}
	var s base.Signataire
	for i, x := range l {
		if x.ID == signataire || (i == 0 && signataire == 0) {
			s = x
		}
	}
	return pdf.OrdreMission(a.contextePDF(d, a.annee(d, m.Annee), m.Etab, a3), m, s)
}

func nomOrdre(m *metier.Mission, signe bool) string {
	n := fmt.Sprintf("Mission %02d, %s", m.Numero, m.Titre)
	if signe {
		n += " (signé)"
	}
	return nomFichier(n)
}

// rangerOrdre met à jour l'original de l'ordre de mission dans les documents.
func (a *App) rangerOrdre(d *metier.Donnees, m *metier.Mission) error {
	p, err := a.ordre(d, m, m.Signataire, false)
	if err != nil {
		return err
	}
	l, err := a.base.Documents()
	if err != nil {
		return err
	}
	j, _ := a.jour()
	if err := a.ranger(p, &base.Document{Genre: "mission", Nom: nomOrdre(m, false), Mission: m.ID, AjouteLe: j}); err != nil {
		return err
	}
	for _, x := range l { // l'ancien original, remplacé
		if x.Mission == m.ID && !x.Signe {
			if err := a.base.SupprimerDocument(x.ID); err != nil {
				return err
			}
			a.effacerFichiers([]string{x.Fichier})
		}
	}
	return nil
}

// ---------- aperçus ----------

type apercu struct {
	nom     string
	contenu []byte
	secret  bool // à enregistrer seulement avec un mot de passe
	rang    int
}

// Apercu est un PDF prêt à être montré dans l'application.
type Apercu struct {
	Jeton  string `json:"jeton"`
	Nom    string `json:"nom"`
	URL    string `json:"url"`
	Secret bool   `json:"secret"`
	Pages  int    `json:"pages"`
}

// Demande décrit le document à fabriquer.
type Demande struct {
	Genre      string        `json:"genre"` // edt, annuel, equipe, rh, mission, dossier
	Annee      string        `json:"annee"`
	Etab       int64         `json:"etab"`
	A3         bool          `json:"a3"`
	Agents     []int64       `json:"agents"`
	Lundi      string        `json:"lundi"` // equipe : vide pour la semaine type
	Mission    int64         `json:"mission"`
	Signataire int64         `json:"signataire"`
	RH         pdf.OptionsRH `json:"rh"`
	Documents  bool          `json:"documents"` // dossier : joindre contrats et ordres
}

// Preparer fabrique un PDF et le garde en mémoire pour l'aperçu.
func (a *App) Preparer(q Demande) (*Apercu, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return nil, err
	}
	an := a.annee(d, q.Annee)
	c := a.contextePDF(d, an, q.Etab, q.A3)
	nomAgent := func(id int64) string {
		if x := d.Agent(id); x != nil {
			return x.NomComplet()
		}
		return ""
	}
	if slices.Contains([]string{"edt", "annuel", "dossier"}, q.Genre) && (len(q.Agents) == 0 || nomAgent(q.Agents[0]) == "") {
		return nil, errors.New("choisissez un agent")
	}
	qui := ""
	if len(q.Agents) == 1 {
		qui = " " + nomAgent(q.Agents[0])
	}
	var b []byte
	var nom string
	secret := false
	switch q.Genre {
	case "edt":
		nom = "Emploi du temps" + qui + " " + an.Libelle()
		b, err = pdf.EmploiDuTemps(c, q.Agents)
	case "annuel":
		nom = "Calendrier annuel" + qui + " " + an.Libelle()
		b, err = pdf.Annuel(c, q.Agents)
	case "equipe":
		nom = "Planning de l'équipe " + an.Libelle()
		if q.Lundi != "" {
			if !metier.DateValide(q.Lundi) {
				return nil, errors.New("semaine incorrecte")
			}
			q.Lundi = metier.Plus(q.Lundi, -metier.JourSemaine(q.Lundi))
			nom = "Planning de l'équipe, semaine du " + q.Lundi
		}
		b, err = pdf.Equipe(c, q.Lundi)
	case "rh":
		secret = true
		nom = "Bilan des agents " + an.Libelle()
		if q.RH.Du = max(q.RH.Du, an.Debut); q.RH.Au == "" || q.RH.Au > an.Fin {
			q.RH.Au = an.Fin
		}
		if q.RH.Au < q.RH.Du || len(q.RH.Agents) == 0 {
			return nil, errors.New("choisissez une période de l'année et au moins un agent")
		}
		b, err = pdf.BilanRH(c, q.RH)
	case "mission":
		m := trouverMission(d, q.Mission)
		if m == nil {
			return nil, errors.New("mission introuvable")
		}
		nom = nomOrdre(m, false)
		b, err = a.ordre(d, m, q.Signataire, q.A3)
	case "dossier":
		nom = "Dossier" + qui
		b, err = a.dossierAgent(c, d.Agent(q.Agents[0]), q.Documents)
	default:
		return nil, errors.New("document inconnu")
	}
	if err != nil {
		return nil, err
	}
	return a.montrer(nomFichier(nom), b, secret), nil
}

// dossierAgent réunit la fiche, les horaires et, sur demande, les documents.
func (a *App) dossierAgent(c *pdf.Contexte, x *metier.Agent, documents bool) ([]byte, error) {
	b, err := pdf.Dossier(c, x)
	if err != nil || !documents {
		return b, err
	}
	l, err := a.base.Documents()
	if err != nil {
		return nil, err
	}
	tout := [][]byte{b}
	for _, doc := range l {
		sien := doc.Agent == x.ID
		if m := trouverMission(c.D, doc.Mission); m != nil && len(m.Agents) == 1 {
			sien = sien || m.Agents[0] == x.ID // une mission partagée cite des collègues
		}
		if !sien {
			continue
		}
		_, p, err := a.lireDocument(doc.ID)
		if err != nil {
			return nil, err
		}
		tout = append(tout, p)
	}
	return pdf.Reunir(tout)
}

func (a *App) montrer(nom string, b []byte, secret bool) *Apercu {
	rang := 0
	for _, x := range a.apercus {
		rang = max(rang, x.rang)
	}
	for k, x := range a.apercus { // seuls les derniers restent en mémoire
		if x.rang <= rang-limiteApers {
			delete(a.apercus, k)
		}
	}
	j := jeton()
	a.apercus[j] = apercu{nom, b, secret, rang + 1}
	return &Apercu{j, nom, PrefixeApercu + j + "/" + url.PathEscape(nom), secret, pdf.Pages(b)}
}

// EnregistrerApercu écrit le PDF affiché à l'endroit choisi. motDePasse protège
// le fichier ; il est obligatoire pour le bilan des RH. Rend le nom du fichier.
func (a *App) EnregistrerApercu(jeton, motDePasse string) (string, error) {
	a.mu.Lock()
	x, ok := a.apercus[jeton]
	a.mu.Unlock()
	if !ok {
		return "", errors.New("ce document n'est plus en mémoire : affichez-le de nouveau")
	}
	if x.secret && len([]rune(motDePasse)) < 6 {
		return "", errors.New("choisissez un mot de passe d'au moins 6 caractères pour ce fichier")
	}
	b := x.contenu
	if motDePasse != "" {
		var err error
		if b, err = pdf.Proteger(b, motDePasse); err != nil {
			return "", err
		}
	}
	p, err := a.dial.Enregistrer("Enregistrer le PDF", x.nom, pdfNature, pdfMotif)
	if err != nil || p == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(p), ".pdf") {
		p += ".pdf"
	}
	if err := os.WriteFile(p, b, 0o600); err != nil {
		return "", errors.New("impossible d'enregistrer à cet endroit : le fichier est peut-être ouvert")
	}
	return filepath.Base(p), nil
}

// ---------- fichiers servis à la fenêtre ----------

// Adresses internes : elles n'existent que dans la fenêtre de l'application.
const (
	PrefixeApercu = "/apercu/"
	PrefixeLogo   = "/logo/"
)

// Middleware sert les PDF affichés et les logos, depuis la mémoire.
func Middleware(a *App) func(http.Handler) http.Handler {
	return func(suite http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			switch {
			case strings.HasPrefix(r.URL.Path, PrefixeApercu):
				j, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, PrefixeApercu), "/")
				a.mu.Lock()
				x, ok := a.apercus[j]
				a.mu.Unlock()
				if !ok {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/pdf")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Length", strconv.Itoa(len(x.contenu)))
				_, _ = w.Write(x.contenu)
			case strings.HasPrefix(r.URL.Path, PrefixeLogo): // /logo/<établissement>/<0 ou 1>
				e, c, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, PrefixeLogo), "/")
				id, _ := strconv.ParseInt(e, 10, 64)
				a.mu.Lock()
				var b []byte
				if a.base != nil {
					b = a.base.Logo(id, c == "1")
				}
				a.mu.Unlock()
				if len(b) == 0 {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "no-store")
				_, _ = w.Write(b)
			default:
				suite.ServeHTTP(w, r)
			}
		})
	}
}
