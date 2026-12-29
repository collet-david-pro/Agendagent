# Makefile d'Agend'agent (Go + Wails, cible Windows x64)
#
# Prérequis (poste de développement uniquement) : Go, Node.js + npm.
# La CLI Wails est appelée dans la version du projet via `go run` : une CLI
# plus ancienne installée sur le poste réécrirait go.mod.
WAILS ?= go run github.com/wailsapp/wails/v2/cmd/wails@v2.16.0

.PHONY: help install-deps dev build installer bindings test check lint essai clean

help:
	@echo "Agend'agent : commandes disponibles"
	@echo "  make install-deps  Installer les dépendances Go et npm"
	@echo "  make dev           Lancer en développement (rechargement à chaud)"
	@echo "  make build         Compiler l'application (build/bin/)"
	@echo "  make installer     Exécutable Windows et installateur (makensis requis)"
	@echo "  make bindings      Régénérer les liaisons JavaScript des services Go"
	@echo "  make test          Lancer les tests Go"
	@echo "  make check         Vérifier les types de l'interface (svelte-check)"
	@echo "  make lint          gofmt + go vet"
	@echo "  make essai         Parcourir l'application dans Chrome (essais complets)"
	@echo "  make clean         Supprimer les fichiers compilés"

install-deps:
	go mod download
	cd frontend && npm install

dev:
	$(WAILS) dev

# -webview2 error : si WebView2 manque sur le poste, message clair, sans
# téléchargement.
build: bindings
	$(WAILS) build -skipbindings -trimpath -webview2 error

# Exécutable Windows et installateur sans droits administrateur
# (build/windows/installer/project.nsi), depuis n'importe quel système où
# makensis est installé.
VERSION ?= 1.1.0
installer: bindings
	$(WAILS) build -platform windows/amd64 -nsis -skipbindings -trimpath -webview2 error -ldflags "-X agendagent/internal/app.Version=$(VERSION)" -o agendagent.exe

# Génère frontend/src/lib/wailsjs via `go run` (voir main_bindings.go).
bindings:
	@mkdir -p frontend/dist && touch frontend/dist/.gitkeep
	go run -tags bindings . > /dev/null

test:
	go test ./internal/...

check:
	cd frontend && npx svelte-check --tsconfig ./tsconfig.json

lint:
	gofmt -l main.go main_bindings.go internal cmd
	go vet ./...

# Le vrai moteur derrière un serveur local, l'interface pilotée dans Chrome.
essai:
	cd frontend && npm run build
	go build -o build/bin/essai ./cmd/essai
	cd frontend && ESSAI_PRET=1 node essais/ecrans.mjs & a=$$!; \
	cd frontend && ESSAI_PRET=1 node essais/parcours.mjs && wait $$a

clean:
	rm -rf build/bin build/release frontend/dist
