// Package metier contient les règles d'Agend'agent : types de journée, heures
// prévues, compteurs, absences, secteurs non assurés. Il ne connaît ni la base
// ni l'écran : il travaille sur un instantané des données (Donnees), ce qui le
// rend facile à tester.
//
// Les heures sont des minutes depuis minuit. Une plage de nuit dépasse 1440 :
// de 22:00 à 06:00 s'écrit 1320 à 1800, et compte pour le jour où elle commence.
package metier

import (
	"strconv"
	"strings"
)

// Types de journée d'un établissement.
const (
	Ouvert     = "ouvert"
	Permanence = "permanence"
	Ferme      = "ferme"
	Ferie      = "ferie"
)

// États d'une mission.
const (
	AFaire   = "faire"
	EnCours  = "cours"
	Realisee = "fait"
	Annulee  = "annul"
)

// Plage est une tranche horaire d'un emploi du temps.
type Plage struct {
	D     int     `json:"d"`
	F     int     `json:"f"`
	Act   int64   `json:"act"`
	Etab  int64   `json:"etab"`
	Sect  []int64 `json:"sect"`
	Poste string  `json:"poste"` // poste tenu en restauration, facultatif
}

// Annee est une année de référence (du 1er septembre au 31 août par défaut).
type Annee struct {
	ID    int64  `json:"id"`
	Debut string `json:"debut"`
	Fin   string `json:"fin"`
}

// Libelle écrit « 2026-2027 », ou « 2027 » pour une année civile.
func (a Annee) Libelle() string {
	if len(a.Debut) < 4 || len(a.Fin) < 4 {
		return ""
	}
	if a.Debut[:4] == a.Fin[:4] {
		return a.Debut[:4]
	}
	return a.Debut[:4] + "-" + a.Fin[:4]
}

// Contient dit si une date tombe dans l'année.
func (a Annee) Contient(x string) bool { return x >= a.Debut && x <= a.Fin }

// JourOuverture règle un jour de la semaine d'un établissement.
type JourOuverture struct {
	Ouvert bool `json:"ouvert"`
	Min    int  `json:"min"`
	Max    int  `json:"max"`
}

// Etablissement est un collège, un lycée ou un autre lieu.
type Etablissement struct {
	ID           int64           `json:"id"`
	Nom          string          `json:"nom"`
	Genre        string          `json:"genre"` // collège, lycée, cité scolaire, autre lieu
	Adresse      string          `json:"adresse"`
	Ville        string          `json:"ville"`
	Chef         string          `json:"chef"`
	Secretaire   string          `json:"secretaire"`
	Collectivite string          `json:"collectivite"`
	Academie     string          `json:"academie"`
	ZoneFeries   string          `json:"zoneFeries"`
	Jours        []JourOuverture `json:"jours"`
	SynchroLe    string          `json:"synchroLe"`
}

// Activite qualifie une plage : entretien, restauration, repas…
type Activite struct {
	ID       int64  `json:"id"`
	Nom      string `json:"nom"`
	Court    string `json:"court"`
	Icone    string `json:"icone"`
	Genre    string `json:"genre"`   // "", restauration, repas, exterieur
	Comptee  bool   `json:"comptee"` // compte dans les heures de l'agent
	Etab     int64  `json:"etab"`    // 0 : commune à tous
	Archivee bool   `json:"archivee"`
}

// TypeAgent est un statut : titulaire, contractuel, titulaire logé…
type TypeAgent struct {
	ID       int64  `json:"id"`
	Nom      string `json:"nom"`
	Contrat  bool   `json:"contrat"` // prévu seulement pendant ses contrats
	Etab     int64  `json:"etab"`
	Archive  bool   `json:"archive"`
	Minutes  int    `json:"minutes"`  // volume d'un 100 % pour l'année demandée
	ParSem   bool   `json:"parSem"`   // volume par semaine et non par an
	NbAgents int    `json:"nbAgents"` // rempli pour l'affichage
}

// Volume est ce que vaut un 100 % à partir d'une année.
type Volume struct {
	Type    int64
	Annee   string
	Minutes int
	ParSem  bool
}

// Agent est une personne.
type Agent struct {
	ID       int64  `json:"id"`
	Nom      string `json:"nom"`
	Prenom   string `json:"prenom"`
	Mail     string `json:"mail"`
	Tel      string `json:"tel"`
	Fonction string `json:"fonction"`
	Couleur  string `json:"couleur"`
	Etab     int64  `json:"etab"`
	Arrivee  string `json:"arrivee"` // vide : présent depuis toujours
	Depart   string `json:"depart"`  // dernier jour ; vide : toujours là
	Archive  bool   `json:"archive"`
}

// NomComplet écrit « Prénom Nom ».
func (a *Agent) NomComplet() string {
	if a.Prenom == "" {
		return a.Nom
	}
	if a.Nom == "" {
		return a.Prenom
	}
	return a.Prenom + " " + a.Nom
}

// Situation est le statut d'un agent à partir d'une année.
type Situation struct {
	Agent   int64  `json:"agent"`
	Annee   string `json:"annee"`
	Type    int64  `json:"type"`
	Quotite int    `json:"quotite"` // en pour cent
	Manuel  int    `json:"manuel"`  // minutes saisies à la main
	AManuel bool   `json:"aManuel"` // Manuel remplace le calcul
}

// Contrat est une période de travail d'un contractuel. Remplace vaut 0 pour un
// poste vacant.
type Contrat struct {
	ID       int64  `json:"id"`
	Agent    int64  `json:"agent"`
	Debut    string `json:"debut"`
	Fin      string `json:"fin"`
	Semaine  int    `json:"semaine"`  // minutes par semaine de cours
	Vacances int    `json:"vacances"` // minutes par semaine de vacances
	Remplace int64  `json:"remplace"`
}

// Horaires est la semaine type d'un agent à partir d'une date.
type Horaires struct {
	ID      int64     `json:"id"`
	Agent   int64     `json:"agent"`
	Debut   string    `json:"debut"`
	Semaine [][]Plage `json:"semaine"` // sept jours, lundi en premier
	Perm    []Plage   `json:"perm"`    // une journée de permanence
}

// Secteur regroupe des salles, tel que défini pour une année.
type Secteur struct {
	ID     int64   `json:"id"`
	Etab   int64   `json:"etab"`
	Code   string  `json:"code"`
	Nom    string  `json:"nom"`
	Salles []int64 `json:"salles"`
	Actif  bool    `json:"actif"`
	Annee  string  `json:"annee"`
}

// Vacances est une période sans élèves.
type Vacances struct {
	ID     int64  `json:"id"`
	Etab   int64  `json:"etab"`
	Nom    string `json:"nom"`
	Debut  string `json:"debut"`
	Fin    string `json:"fin"`
	Manuel bool   `json:"manuel"`
}

// Absence d'un agent. H1 et H2 valent -1 pour des journées complètes.
type Absence struct {
	ID         int64  `json:"id"`
	Agent      int64  `json:"agent"`
	Debut      string `json:"debut"`
	Fin        string `json:"fin"`
	H1         int    `json:"h1"`
	H2         int    `json:"h2"`
	Type       string `json:"type"`
	Rattrapage bool   `json:"rattrapage"`
}

// Partielle dit si l'absence ne prend qu'une partie de la journée.
func (b *Absence) Partielle() bool { return b.H1 >= 0 }

// Recuperation est le type d'absence qui consomme l'avance de l'agent.
const Recuperation = "Récupération"

// TypesAbsence sont les seuls motifs possibles : aucun détail médical.
var TypesAbsence = []string{"Congé", "Maladie", "Rendez-vous médical", "Formation", Recuperation, "Autre"}

// HeuresPlus sont des heures faites en plus de l'emploi du temps.
type HeuresPlus struct {
	ID      int64  `json:"id"`
	Agent   int64  `json:"agent"`
	Date    string `json:"date"`
	Minutes int    `json:"minutes"` // heures réellement faites
	Coef    int    `json:"coef"`    // en centièmes : 150 pour 1,5
	Motif   string `json:"motif"`
	Mission int64  `json:"mission"` // 0 : saisie à la main
}

// Comptees donne les minutes portées au compteur, coefficient appliqué.
func (p *HeuresPlus) Comptees() int { return Majorer(p.Minutes, p.Coef) }

// Coefficients de rattrapage, en centièmes : une heure faite compte pour une
// heure par défaut.
const (
	CoefNormal = 100
	CoefMin    = 10
	CoefMax    = 500
)

// Majorer applique un coefficient à une durée. Sans coefficient : 1.
func Majorer(minutes, coef int) int {
	if coef == 0 {
		coef = CoefNormal
	}
	return arrondi(minutes*coef, 100)
}

// CoefTexte écrit un coefficient à la française : 1, 1,25, 1,5.
func CoefTexte(coef int) string {
	return strings.Replace(strconv.FormatFloat(float64(coef)/100, 'f', -1, 64), ".", ",", 1)
}

// Note est une ligne de suivi d'une mission.
type Note struct {
	ID    int64  `json:"id"`
	Date  string `json:"date"`
	Texte string `json:"texte"`
}

// Mission est une tâche confiée à un ou plusieurs agents.
type Mission struct {
	ID         int64   `json:"id"`
	Annee      string  `json:"annee"`
	Numero     int     `json:"numero"`
	Etab       int64   `json:"etab"`
	Titre      string  `json:"titre"`
	Detail     string  `json:"detail"`
	Debut      string  `json:"debut"`
	Echeance   string  `json:"echeance"`
	Frequence  string  `json:"frequence"`
	Temps      string  `json:"temps"`
	Libre      string  `json:"libre"`
	H1         int     `json:"h1"` // -1 : sans horaires
	H2         int     `json:"h2"`
	Rattrapage bool    `json:"rattrapage"`
	Coef       int     `json:"coef"` // du rattrapage, en centièmes
	Etat       string  `json:"etat"`
	Signataire int64   `json:"signataire"`
	Agents     []int64 `json:"agents"`
	Notes      []Note  `json:"notes"`
}

// Pause est la pause obligatoire : une simple mention, comptée dans les heures.
type Pause struct {
	Minutes int  `json:"minutes"`
	Seuil   int  `json:"seuil"` // minutes de travail dans la journée
	Active  bool `json:"active"`
}
