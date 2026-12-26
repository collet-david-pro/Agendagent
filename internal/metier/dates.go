package metier

import (
	"fmt"
	"strings"
	"time"
)

// Les dates circulent sous la forme AAAA-MM-JJ : elles se comparent et se
// trient comme du texte, sans piège de fuseau horaire.
const formatDate = "2006-01-02"

// Noms affichés.
var (
	JoursSemaine = [7]string{"lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi", "dimanche"}
	NomsMois     = [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
)

// Jour convertit AAAA-MM-JJ ; une date invalide donne la date zéro.
func Jour(s string) time.Time {
	t, _ := time.Parse(formatDate, s)
	return t
}

// Texte écrit une date en AAAA-MM-JJ.
func Texte(t time.Time) string { return t.Format(formatDate) }

// DateValide dit si s est une date AAAA-MM-JJ qui existe.
func DateValide(s string) bool {
	_, err := time.Parse(formatDate, s)
	return err == nil
}

// Plus ajoute n jours.
func Plus(s string, n int) string { return Texte(Jour(s).AddDate(0, 0, n)) }

// Ecart compte les jours de a à b.
func Ecart(a, b string) int { return int(Jour(b).Sub(Jour(a)).Hours() / 24) }

// JourSemaine donne 0 pour lundi, 6 pour dimanche.
func JourSemaine(s string) int { return (int(Jour(s).Weekday()) + 6) % 7 }

// Jours liste les dates de d à f comprises.
func Jours(d, f string) []string {
	if !DateValide(d) || !DateValide(f) || d > f {
		return nil
	}
	l := make([]string, 0, Ecart(d, f)+1)
	for t, fin := Jour(d), Jour(f); !t.After(fin); t = t.AddDate(0, 0, 1) {
		l = append(l, Texte(t))
	}
	return l
}

// DateCourte écrit 14/01/2027.
func DateCourte(s string) string {
	if !DateValide(s) {
		return ""
	}
	return Jour(s).Format("02/01/2006")
}

// DateLongue écrit « jeudi 14 janvier 2027 ».
func DateLongue(s string) string {
	if !DateValide(s) {
		return ""
	}
	return JoursSemaine[JourSemaine(s)] + " " + DateMoyenne(s)
}

// DateMoyenne écrit « 1er septembre 2026 ».
func DateMoyenne(s string) string {
	if !DateValide(s) {
		return ""
	}
	t := Jour(s)
	j := fmt.Sprint(t.Day())
	if t.Day() == 1 {
		j = "1er"
	}
	return fmt.Sprintf("%s %s %d", j, NomsMois[t.Month()-1], t.Year())
}

// Heure écrit des minutes en 07:30 ; une heure du lendemain reste sur 24 h.
func Heure(m int) string {
	m = ((m % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

// Duree écrit des minutes en « 1 607 h », « 8 h 30 » ou « 45 min ».
func Duree(m int) string {
	signe := ""
	if m < 0 {
		signe, m = "−", -m
	}
	h, r := m/60, m%60
	t := fmt.Sprint(h)
	if h >= 1000 {
		t = fmt.Sprintf("%d\u00a0%03d", h/1000, h%1000)
	}
	switch {
	case r == 0:
		return signe + t + "\u00a0h"
	case h == 0:
		return fmt.Sprintf("%s%d\u00a0min", signe, r)
	default:
		return fmt.Sprintf("%s%s\u00a0h\u00a0%02d", signe, t, r)
	}
}

// Capitale met une majuscule au premier caractère.
func Capitale(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}
