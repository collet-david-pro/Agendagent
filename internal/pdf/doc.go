// Package pdf fabrique les documents à imprimer. Les plannings remis aux
// agents ne montrent JAMAIS les absences.
//
// Chaque page est dessinée en millimètres sur une feuille A4 ; en A3, le même
// dessin est agrandi. Un document qui déborde est redessiné plus petit jusqu'à
// tenir sur sa page.
package pdf

import (
	"bytes"
	"context"
	_ "embed" // police
	"fmt"
	"image"
	_ "image/jpeg" // logos
	_ "image/png"
	"io"
	"math"
	"strconv"
	"strings"

	"agendagent/internal/metier"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/phpdave11/gofpdf"
)

// Police Inter, licence SIL Open Font License (voir fonts/OFL.txt).
var (
	//go:embed fonts/Inter-Regular.ttf
	normale []byte
	//go:embed fonts/Inter-SemiBold.ttf
	grasse []byte
)

type rvb struct{ r, v, b int }

var (
	encre  = rvb{20, 26, 38}
	gris   = rvb{91, 100, 117}
	trait  = rvb{217, 221, 230}
	fond   = rvb{240, 242, 247}
	blanc  = rvb{255, 255, 255}
	accent = rvb{79, 70, 229}
)

// Contexte réunit ce qu'il faut pour dessiner un document.
type Contexte struct {
	D      *metier.Donnees
	An     metier.Annee
	Jour   string // date du jour, réelle ou simulée
	Etab   int64  // 0 : tous les établissements
	A3     bool
	Logo   func(etab int64, collectivite bool) []byte
	Marque string // « Démonstration », imprimé en pied de page
}

func (c *Contexte) etab(id int64) *metier.Etablissement {
	if e := c.D.Etab(id); e != nil {
		return e
	}
	if len(c.D.Etabs) > 0 {
		return &c.D.Etabs[0]
	}
	return &metier.Etablissement{}
}

const marge = 10.0

type doc struct {
	*gofpdf.Fpdf
	c    *Contexte
	l, h float64 // feuille A4, en mm
	k    float64 // réduction du contenu, 1 au départ
	e    *metier.Etablissement
	a3   bool
}

// nouveau prépare un document ; sens vaut « L » (paysage) ou « P » (portrait).
func nouveau(c *Contexte, sens, titre string) *doc {
	format := "A4"
	if c.A3 {
		format = "A3"
	}
	p := gofpdf.New(sens, "mm", format, "")
	p.SetMargins(0, 0, 0)
	p.SetAutoPageBreak(false, 0)
	p.AddUTF8FontFromBytes("Inter", "", normale)
	p.AddUTF8FontFromBytes("Inter", "B", grasse)
	p.SetTitle(titre, true)
	p.SetCreator("Agend'agent", true)
	p.SetLineCapStyle("butt")
	d := &doc{Fpdf: p, c: c, l: 210, h: 297, k: 1, a3: c.A3, e: c.etab(c.Etab)}
	if sens == "L" {
		d.l, d.h = 297, 210
	}
	return d
}

// ajuster dessine une page ; si elle déborde, recommence en plus petit.
// dessin rend le bas du contenu.
func (d *doc) ajuster(dessin func(*doc) float64) {
	d.k = d.reduction(dessin)
	d.page()
	dessin(d)
	d.fermerPage()
}

// reduction cherche la plus grande taille qui tient sur une page.
func (d *doc) reduction(dessin func(*doc) float64) float64 {
	k := 1.0
	for ; k > 0.3; k -= 0.04 {
		essai := nouveau(d.c, d.sens(), "")
		essai.k, essai.e = k, d.e
		essai.AddPage()
		if dessin(essai) <= d.h-marge-7 {
			break
		}
	}
	return k
}

func (d *doc) sens() string {
	if d.l > d.h {
		return "L"
	}
	return "P"
}

func (d *doc) page() {
	d.AddPage()
	if d.a3 {
		d.TransformBegin()
		d.TransformScale(100*math.Sqrt2, 100*math.Sqrt2, 0, 0)
	}
}

func (d *doc) fermerPage() {
	y := d.h - marge - 3
	gauche := d.e.Nom + ", année " + d.c.An.Libelle()
	if d.c.Marque != "" {
		gauche += " · " + d.c.Marque
	}
	d.txt(marge, y, d.l/2, gauche, 7.5, false, gris, "L")
	d.txt(d.l/2, y, d.l/2-marge, "Édité le "+metier.DateCourte(d.c.Jour)+" avec Agend'agent", 7.5, false, gris, "R")
	if d.a3 {
		d.TransformEnd()
	}
}

func (d *doc) police(taille float64, gras bool, c rvb) {
	s := ""
	if gras {
		s = "B"
	}
	d.SetFont("Inter", s, taille)
	d.SetTextColor(c.r, c.v, c.b)
}

// ligne donne la hauteur d'une ligne de texte, en mm.
func ligne(taille float64) float64 { return taille * 0.46 }

// txt écrit une ligne, raccourcie si elle ne tient pas.
func (d *doc) txt(x, y, l float64, s string, taille float64, gras bool, c rvb, cote string) {
	d.police(taille, gras, c)
	d.SetXY(x, y)
	d.CellFormat(l, ligne(taille), d.couper(s, l), "", 0, cote, false, 0, "")
}

// couper raccourcit un texte à une largeur, avec « … ».
func (d *doc) couper(s string, l float64) string {
	if d.GetStringWidth(s) <= l+0.1 {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && d.GetStringWidth(string(r)+"…") > l {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ,") + "…"
}

// para écrit un texte sur plusieurs lignes et rend le bas.
func (d *doc) para(x, y, l float64, s string, taille float64, gras bool, c rvb) float64 {
	d.police(taille, gras, c)
	for _, t := range d.lignes(s, l) {
		d.SetXY(x, y)
		d.CellFormat(l, ligne(taille)*1.12, t, "", 0, "L", false, 0, "")
		y += ligne(taille) * 1.12
	}
	return y
}

// lignes coupe un texte aux espaces, avec la police en cours.
func (d *doc) lignes(s string, l float64) []string {
	var r []string
	for _, p := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		t := ""
		for _, m := range strings.Split(p, " ") {
			for d.GetStringWidth(m) > l { // mot plus long que la ligne
				u := []rune(m)
				n := len(u) - 1
				for n > 1 && d.GetStringWidth(string(u[:n])) > l {
					n--
				}
				if t != "" {
					r, t = append(r, t), ""
				}
				r, m = append(r, string(u[:n])), string(u[n:])
			}
			if t == "" {
				t = m
			} else if d.GetStringWidth(t+" "+m) <= l {
				t += " " + m
			} else {
				r, t = append(r, t), m
			}
		}
		r = append(r, t)
	}
	return r
}

func (d *doc) boite(x, y, l, h float64, c rvb) {
	d.SetFillColor(c.r, c.v, c.b)
	d.Rect(x, y, l, h, "F")
}

func (d *doc) cadre(x, y, l, h, rayon float64, c rvb, remplir *rvb) {
	d.SetDrawColor(c.r, c.v, c.b)
	d.SetLineWidth(0.25)
	style := "D"
	if remplir != nil {
		d.SetFillColor(remplir.r, remplir.v, remplir.b)
		style = "FD"
	}
	d.RoundedRect(x, y, l, h, rayon, "1234", style)
}

func (d *doc) filet(x1, y1, x2, y2, ep float64, c rvb) {
	d.SetDrawColor(c.r, c.v, c.b)
	d.SetLineWidth(ep)
	d.Line(x1, y1, x2, y2)
}

// hachures remplit un rectangle de traits obliques.
func (d *doc) hachures(x, y, l, h, pas, ep float64, c rvb) {
	d.ClipRect(x, y, l, h, false)
	for t := x - h; t < x+l; t += pas {
		d.filet(t, y+h, t+h, y, ep, c)
	}
	d.ClipEnd()
}

// tete dessine l'en-tête et rend le haut du contenu.
func (d *doc) tete(titre, sous string) float64 {
	y, hl := marge, 13.0
	x := marge
	if l := d.logo("logo", d.c.Logo, false, x, y, 26, hl, "L"); l > 0 {
		x += l + 4
	}
	fin := d.l - marge
	if l := d.logo("coll", d.c.Logo, true, fin-26, y, 26, hl, "R"); l > 0 {
		fin -= l + 4
	}
	lt := (fin - x) * 0.68
	d.txt(x, y+0.6, lt, titre, 14.5, true, encre, "L")
	d.txt(x, y+7.6, lt, sous, 9, false, gris, "L")
	d.txt(x+lt, y+1.4, fin-x-lt, d.e.Nom, 9, true, encre, "R")
	d.txt(x+lt, y+6.2, fin-x-lt, d.e.Ville, 8.5, false, gris, "R")
	d.filet(marge, y+hl+2, d.l-marge, y+hl+2, 0.5, encre)
	return y + hl + 6
}

// logo place une image dans un cadre et rend la largeur prise. Sans logo, rien
// n'est dessiné : pas de cadre vide sur un document officiel.
func (d *doc) logo(nom string, lire func(int64, bool) []byte, coll bool, x, y, lmax, hmax float64, cote string) float64 {
	if lire == nil {
		return 0
	}
	img := lire(d.e.ID, coll)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(img))
	if err != nil || cfg.Width == 0 || cfg.Height == 0 {
		return 0
	}
	o := gofpdf.ImageOptions{ImageType: format}
	nom += strconv.FormatInt(d.e.ID, 10)
	d.RegisterImageOptionsReader(nom, o, bytes.NewReader(img))
	if !d.Ok() {
		d.ClearError()
		return 0
	}
	k := min(lmax/float64(cfg.Width), hmax/float64(cfg.Height))
	l, h := float64(cfg.Width)*k, float64(cfg.Height)*k
	if cote == "R" {
		x += lmax - l
	}
	d.ImageOptions(nom, x, y+(hmax-h)/2, l, h, false, o, 0, "")
	return l
}

// octets termine le document.
func (d *doc) octets() ([]byte, error) {
	var b bytes.Buffer
	if err := d.Output(&b); err != nil {
		return nil, fmt.Errorf("fabrication du PDF : %w", err)
	}
	return b.Bytes(), nil
}

// ---------- couleurs ----------

func lireCouleur(s string) rvb {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil || len(s) != 7 {
		return accent
	}
	return rvb{int(n >> 16), int(n >> 8 & 255), int(n & 255)}
}

// teinte mélange une couleur avec du blanc ; p va de 0 (blanc) à 1.
func teinte(c rvb, p float64) rvb {
	f := func(v int) int { return int(math.Round(float64(v)*p + 255*(1-p))) }
	return rvb{f(c.r), f(c.v), f(c.b)}
}

// ---------- finitions ----------

// Proteger chiffre un PDF (AES-256) : il ne s'ouvre qu'avec le mot de passe.
func Proteger(pdf []byte, mdp string) ([]byte, error) {
	var b bytes.Buffer
	cfg := model.NewAESConfiguration(mdp, mdp, 256)
	if err := api.Encrypt(context.Background(), bytes.NewReader(pdf), &b, cfg); err != nil {
		return nil, fmt.Errorf("protection du PDF : %w", err)
	}
	return b.Bytes(), nil
}

// Valide dit si un fichier est un PDF lisible et sans mot de passe.
func Valide(pdf []byte) bool {
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return false
	}
	n, err := api.PageCount(context.Background(), bytes.NewReader(pdf), config())
	return err == nil && n > 0
}

// Pages compte les pages.
func Pages(pdf []byte) int {
	n, _ := api.PageCount(context.Background(), bytes.NewReader(pdf), config())
	return n
}

// Reunir assemble plusieurs PDF en un seul.
func Reunir(l [][]byte) ([]byte, error) {
	if len(l) == 1 {
		return l[0], nil
	}
	r := make([]io.ReadSeeker, len(l))
	for i := range l {
		r[i] = bytes.NewReader(l[i])
	}
	var b bytes.Buffer
	if err := api.MergeRaw(context.Background(), r, &b, false, config()); err != nil {
		return nil, fmt.Errorf("assemblage du PDF : %w", err)
	}
	return b.Bytes(), nil
}

func init() {
	// pdfcpu ne doit ni créer de dossier de réglages, ni lire celui du poste.
	model.ConfigPath = "disable"
}

func config() *model.Configuration {
	c := model.NewDefaultConfiguration()
	c.ValidationMode = model.ValidationRelaxed
	return c
}
