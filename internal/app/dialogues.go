package app

import (
	"context"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type wailsDialogues struct{ ctx context.Context }

func (w wailsDialogues) Ouvrir(titre, nature, motif string) (string, error) {
	return wruntime.OpenFileDialog(w.ctx, wruntime.OpenDialogOptions{Title: titre, Filters: []wruntime.FileFilter{{DisplayName: nature, Pattern: motif}}})
}

func (w wailsDialogues) Enregistrer(titre, nom, nature, motif string) (string, error) {
	return wruntime.SaveFileDialog(w.ctx, wruntime.SaveDialogOptions{Title: titre, DefaultFilename: nom, Filters: []wruntime.FileFilter{{DisplayName: nature, Pattern: motif}}})
}

func (w wailsDialogues) Dossier(titre, depart string) (string, error) {
	return wruntime.OpenDirectoryDialog(w.ctx, wruntime.OpenDialogOptions{Title: titre, DefaultDirectory: depart, CanCreateDirectories: true})
}

func (w wailsDialogues) Naviguer(adresse string) { wruntime.BrowserOpenURL(w.ctx, adresse) }
