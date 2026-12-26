// Agend'agent : horaires, absences et missions des agents des collectivités en
// collège et en lycée.
//
// Point d'entrée : trouve le dossier des données, puis ouvre la fenêtre Wails.
// L'interface (frontend/, Svelte) est compilée dans frontend/dist et embarquée
// dans l'exécutable.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	"agendagent/internal/app"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// bindingsOnly vaut vrai pendant la génération des liaisons (main_bindings.go).
var bindingsOnly bool

func main() {
	if bindingsOnly {
		_ = wails.Run(&options.App{Bind: []any{app.New("", "")}})
		return
	}
	base := dossierProgramme()
	donnees, config := filepath.Join(base, app.NomDossier), ""
	webview := filepath.Join(donnees, "webview")
	if c, local, ok := installee(); ok {
		config, donnees, webview = c, app.LireConfiguration(c), filepath.Join(local, "webview")
	}
	service := app.New(donnees, config)

	err := wails.Run(&options.App{
		Title:            "Agend'agent",
		Width:            1440,
		Height:           900,
		MinWidth:         1100,
		MinHeight:        680,
		WindowStartState: options.Normal,
		AssetServer:      &assetserver.Options{Assets: assets, Middleware: app.Middleware(service)},
		BackgroundColour: &options.RGBA{R: 17, G: 24, B: 39, A: 1},
		OnStartup:        service.Startup,
		OnShutdown:       service.Shutdown,
		Bind:             []any{service},
		// Une seule fenêtre : deux copies ouvertes écriraient la même base.
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "agendagent.desktop"},
		Windows:            &windows.Options{Theme: windows.SystemDefault, WebviewUserDataPath: webview},
	})
	if err != nil {
		log.Fatalf("Erreur de l'interface : %v", err)
	}
}

// marqueInstallation est posé par l'installateur à côté de l'exécutable.
const marqueInstallation = "agendagent.installe"

// installee dit si l'application vient de l'installateur. Elle rend alors le
// fichier de réglage du poste et le dossier technique de WebView2.
func installee() (config, local string, ok bool) {
	if _, err := os.Stat(filepath.Join(dossierProgramme(), marqueInstallation)); err != nil {
		return "", "", false
	}
	profil, err1 := os.UserConfigDir()
	cache, err2 := os.UserCacheDir()
	if err1 != nil || err2 != nil {
		return "", "", false
	}
	return filepath.Join(profil, "Agend'agent", "configuration.json"), filepath.Join(cache, "Agend'agent"), true
}

// dossierProgramme est le dossier de l'exécutable. Avec « go run » et sous
// macOS (développement), on remonte à un dossier utilisable.
func dossierProgramme() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if strings.Contains(exe, "go-build") {
		if d, err := os.Getwd(); err == nil {
			return d
		}
	}
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
		return filepath.Dir(exe[:i+len(".app")])
	}
	return filepath.Dir(exe)
}
