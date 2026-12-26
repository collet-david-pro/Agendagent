package app

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // logos acceptés
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"agendagent/internal/base"
	"agendagent/internal/calendrier"
	"agendagent/internal/metier"

	"golang.org/x/image/draw"
)

// SauverEtab crée ou modifie un établissement et rend son identifiant.
func (a *App) SauverEtab(e metier.Etablissement) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return 0, err
	}
	if e.Nom = strings.TrimSpace(e.Nom); e.Nom == "" {
		return 0, errors.New("il faut le nom de l'établissement")
	}
	if len(e.Jours) != 7 {
		e.Jours = nil
		for j := range 7 {
			e.Jours = append(e.Jours, metier.JourOuverture{Ouvert: j < 5, Min: 360, Max: 1080})
		}
	}
	for j, o := range e.Jours {
		if o.Ouvert && (o.Min < 0 || o.Max > 1440 || o.Max <= o.Min) {
			return 0, errors.New(metier.Capitale(metier.JoursSemaine[j]) + " : l'heure de fermeture doit être après l'ouverture")
		}
	}
	if e.ZoneFeries == "" {
		e.ZoneFeries = "metropole"
	}
	for _, x := range calendrier.Academies {
		if avant := d.Etab(e.ID); x.Nom == e.Academie && (avant == nil || avant.Academie != e.Academie) {
			e.ZoneFeries = x.ZoneFeries
		}
	}
	if err := a.base.SauverEtab(&e); err != nil {
		return 0, err
	}
	avant := d.Etab(e.ID)
	if avant == nil || avant.ZoneFeries != e.ZoneFeries || avant.Academie != e.Academie {
		if err := a.base.OublierSynchro(e.ID); err != nil {
			return e.ID, err
		}
		if d, err = a.donnees(); err == nil {
			err = a.poserFeries(d)
		}
	}
	return e.ID, err
}

// SupprimerEtab efface un établissement sans agent ni mission.
func (a *App) SupprimerEtab(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	if len(d.Etabs) < 2 {
		return errors.New("il faut garder au moins un établissement")
	}
	return a.base.SupprimerEtab(id)
}

// ChoisirLogo importe un logo PNG ou JPEG, réduit pour les documents.
func (a *App) ChoisirLogo(etab int64, collectivite bool) (bool, error) {
	p, err := a.dial.Ouvrir("Choisir un logo", "Image (*.png, *.jpg)", "*.png;*.jpg;*.jpeg")
	if err != nil || p == "" {
		return false, err
	}
	f, err := os.Open(p)
	if err != nil {
		return false, errors.New("fichier illisible")
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, 20<<20))
	if err != nil {
		return false, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width*cfg.Height > 80_000_000 {
		return false, errors.New("cette image n'est pas un PNG ou un JPEG utilisable")
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return false, errors.New("cette image est abîmée")
	}
	k := min(1, 700/float64(cfg.Width), 350/float64(cfg.Height))
	r := image.NewNRGBA(image.Rect(0, 0, max(1, int(float64(cfg.Width)*k)), max(1, int(float64(cfg.Height)*k))))
	draw.CatmullRom.Scale(r, r.Bounds(), img, img.Bounds(), draw.Src, nil)
	var o bytes.Buffer
	if err := png.Encode(&o, r); err != nil {
		return false, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return false, errFerme
	}
	return true, a.base.PoserLogo(etab, collectivite, o.Bytes())
}

// RetirerLogo enlève un logo.
func (a *App) RetirerLogo(etab int64, collectivite bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	return a.base.PoserLogo(etab, collectivite, nil)
}

// SauverActivite crée ou modifie une activité.
func (a *App) SauverActivite(x metier.Activite) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	x.Nom, x.Court = strings.TrimSpace(x.Nom), strings.TrimSpace(x.Court)
	if x.Nom == "" {
		return errors.New("il faut le nom de l'activité")
	}
	if x.Court == "" {
		x.Court = x.Nom
	}
	if x.Icone == "" {
		x.Icone = "briefcase"
	}
	if x.ID != 0 {
		avant := d.Activite(x.ID)
		if avant == nil {
			return errors.New("activité introuvable")
		}
		if x.Archivee && avant.Genre != "" {
			return errors.New("cette activité sert aux calculs : elle se renomme, mais ne se retire pas")
		}
		x.Genre = avant.Genre
		if x.Genre == "repas" || x.Genre == "exterieur" {
			x.Comptee = false
		}
	} else {
		x.Genre = ""
	}
	return a.base.SauverActivite(&x)
}

// SauverType crée ou modifie un type d'agent ; ses heures valent à partir de
// l'année affichée, les années terminées gardent les leurs.
func (a *App) SauverType(t metier.TypeAgent, annee string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	an := a.annee(d, annee)
	if _, err := a.modifiable(an.Fin); err != nil {
		return err
	}
	if t.Nom = strings.TrimSpace(t.Nom); t.Nom == "" {
		return errors.New("il faut le nom du type d'agent")
	}
	if t.Minutes < 0 || t.Minutes > 4000*60 {
		return errors.New("le nombre d'heures n'est pas valide")
	}
	if t.Archive {
		for i := range d.Agents {
			if !d.Agents[i].Archive && d.Situation(d.Agents[i].ID, an).Type == t.ID {
				return errors.New("des agents ont encore ce statut")
			}
		}
	}
	return a.base.SauverType(&t, an.Debut)
}

// SauverSignataires remplace la liste, dans l'ordre.
func (a *App) SauverSignataires(l []base.Signataire) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	for i := range l {
		l[i].Nom, l[i].Fonction = strings.TrimSpace(l[i].Nom), strings.TrimSpace(l[i].Fonction)
		if l[i].Nom == "" {
			return errors.New("il faut le nom de chaque signataire")
		}
	}
	return a.base.SauverSignataires(l)
}

// SauverPause règle la pause obligatoire.
func (a *App) SauverPause(p metier.Pause) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	if p.Minutes < 0 || p.Minutes > 120 || p.Seuil < 0 || p.Seuil > 1440 {
		return errors.New("la durée de la pause n'est pas valide")
	}
	return a.base.PoserPause(p)
}

// SauverReglage change un réglage simple.
func (a *App) SauverReglage(cle, valeur string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	switch cle {
	case "verrou":
		if n, err := strconv.Atoi(valeur); err != nil || n < 0 || n > 240 {
			return errors.New("durée incorrecte")
		}
	case "rappel":
		if !metier.DateValide("2027-" + valeur) {
			return errors.New("date incorrecte")
		}
	case "verifier_version", "separes", "mise_en_place":
		if valeur != "" && valeur != "0" && valeur != "1" {
			return errors.New("valeur incorrecte")
		}
	case "debut_annee":
		return a.changerDebut(d, valeur)
	default:
		return errors.New("réglage inconnu")
	}
	return a.base.PoserParam(cle, valeur)
}

// changerDebut change le jour où commence l'année de référence. Sans année
// passée, l'année en cours est redessinée. Sinon elle est prolongée ou
// raccourcie jusqu'au nouveau départ, pour ne rien changer au passé.
func (a *App) changerDebut(d *metier.Donnees, mmjj string) error {
	if !metier.DateValide("2027-" + mmjj) {
		return errors.New("date incorrecte")
	}
	if mmjj == a.base.Param("debut_annee", "09-01") {
		return nil
	}
	j, _ := a.jour()
	i := slices.IndexFunc(d.Annees, func(x metier.Annee) bool { return x.Contient(j) })
	if i < 0 {
		return errors.New("année en cours introuvable")
	}
	nouvelle := anneeAutour(j, mmjj)
	if i > 0 {
		nouvelle = metier.Annee{Debut: d.Annees[i].Debut, Fin: nouvelle.Fin}
	}
	suites := d.Annees[i+1:]
	// Les années futures se décalent d'abord, pour ne pas se croiser.
	debut := metier.Plus(nouvelle.Fin, 1)
	plan := []metier.Annee{}
	for _, s := range suites {
		plan = append(plan, metier.Annee{ID: s.ID, Debut: debut, Fin: metier.Texte(metier.Jour(debut).AddDate(1, 0, -1))})
		debut = metier.Plus(plan[len(plan)-1].Fin, 1)
	}
	nouvelle.ID = d.Annees[i].ID
	if err := a.base.ModifierAnnees(append(plan, nouvelle)...); err != nil {
		return err
	}
	if err := a.base.PoserParam("debut_annee", mmjj); err != nil {
		return err
	}
	d, err := a.donnees()
	if err != nil {
		return err
	}
	return a.poserFeries(d)
}

// ---------- lieux ----------

// SauverBatiment crée ou renomme un bâtiment.
func (a *App) SauverBatiment(x base.Batiment) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return 0, err
	}
	if x.Nom = strings.TrimSpace(x.Nom); x.Nom == "" || d.Etab(x.Etab) == nil {
		return 0, errors.New("il faut le nom du bâtiment")
	}
	err = a.base.SauverBatiment(&x)
	return x.ID, err
}

// SupprimerBatiment efface un bâtiment et ses salles.
func (a *App) SupprimerBatiment(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	return a.base.SupprimerBatiment(id)
}

// CategoriesSalles sont les seules possibles.
var CategoriesSalles = []string{"Salle de classe", "Bureau", "Couloir", "Sanitaire", "Extérieur", "Autre"}

// SauverSalles crée ou modifie des salles. Plusieurs noms séparés par des
// virgules créent plusieurs salles d'un coup.
func (a *App) SauverSalles(s base.Salle) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	if s.Batiment == 0 {
		return errors.New("choisissez le bâtiment")
	}
	if !slices.Contains(CategoriesSalles, s.Categorie) {
		s.Categorie = "Autre"
	}
	s.Etage = strings.TrimSpace(s.Etage)
	noms := []string{s.Nom}
	if s.ID == 0 {
		noms = strings.Split(s.Nom, ",")
	}
	n := 0
	for _, x := range noms {
		if s.Nom = strings.TrimSpace(x); s.Nom == "" {
			continue
		}
		n++
		y := s
		if err := a.base.SauverSalle(&y); err != nil {
			return err
		}
	}
	if n == 0 {
		return errors.New("il faut le nom de la salle")
	}
	return nil
}

// SupprimerSalle efface une salle.
func (a *App) SupprimerSalle(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return errFerme
	}
	return a.base.SupprimerSalle(id)
}

// SauverSecteur crée ou modifie un secteur pour l'année affichée et les
// suivantes. actif faux le retire.
func (a *App) SauverSecteur(s metier.Secteur, annee string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.donnees()
	if err != nil {
		return err
	}
	an := a.annee(d, annee)
	if _, err := a.modifiable(an.Fin); err != nil {
		return err
	}
	s.Annee, s.Code, s.Nom, s.Salles = an.Debut, strings.TrimSpace(s.Code), strings.TrimSpace(s.Nom), vide(s.Salles)
	if s.Code == "" || len([]rune(s.Code)) > 6 {
		return errors.New("il faut une lettre ou un code court, 6 caractères au plus")
	}
	if s.Nom == "" {
		return errors.New("il faut le nom du secteur")
	}
	if d.Etab(s.Etab) == nil {
		return errors.New("choisissez l'établissement")
	}
	for _, x := range d.SecteursAnnee(an) {
		if x.ID != s.ID && x.Etab == s.Etab && strings.EqualFold(x.Code, s.Code) && s.Actif {
			return errors.New("le code " + x.Code + " est déjà pris")
		}
	}
	return a.base.SauverSecteur(&s)
}

// ---------- dossiers ----------

// ChoisirDossierDocuments déplace les documents chiffrés vers un autre dossier.
func (a *App) ChoisirDossierDocuments() (string, error) {
	return a.changerDossier("Où garder les documents ?", "dossier_documents", func(avant, apres string) error {
		l, err := os.ReadDir(avant)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		// Copier d'abord, effacer seulement quand tout est arrivé.
		var faits []string
		for _, f := range l {
			if !nomDocument.MatchString(f.Name()) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(avant, f.Name()))
			if err == nil {
				err = os.WriteFile(filepath.Join(apres, f.Name()), b, 0o600)
			}
			if err != nil {
				return fmt.Errorf("copie de %s impossible, rien n'a été changé", f.Name())
			}
			faits = append(faits, f.Name())
		}
		if err := a.base.PoserParam("dossier_documents", apres); err != nil {
			return err
		}
		for _, n := range faits {
			_ = os.Remove(filepath.Join(avant, n))
		}
		return nil
	})
}

func (a *App) changerDossier(titre, cle string, deplacer func(avant, apres string) error) (string, error) {
	a.mu.Lock()
	if a.base == nil || a.demo != nil {
		a.mu.Unlock()
		return "", errors.New("indisponible dans la démonstration")
	}
	avant := a.dossierDocuments()
	if cle == "dossier_sauvegardes" {
		avant = a.dossierSauvegardes()
	}
	a.mu.Unlock()
	p, err := a.dial.Dossier(titre, avant)
	if err != nil || p == "" || p == avant {
		return "", err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.base == nil {
		return "", errFerme
	}
	f, err := os.CreateTemp(p, "essai-*")
	if err != nil {
		return "", errors.New("impossible d'écrire dans ce dossier")
	}
	_ = f.Close()
	_ = os.Remove(f.Name())
	if deplacer != nil {
		return p, deplacer(avant, p)
	}
	return p, a.base.PoserParam(cle, p)
}
