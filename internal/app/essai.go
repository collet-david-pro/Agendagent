package app

import "time"

// NewEssai crée un service pour les essais (cmd/essai) : fenêtres de choix de
// fichiers et horloge fournies par l'appelant.
func NewEssai(dossier, config string, d Dialogues, horloge func() time.Time) *App {
	a := New(dossier, config)
	a.dial, a.horloge = d, horloge
	return a
}
