<div align="center">

<img src="docs/images/logo.svg" alt="Logo d'Agend'agent : un calendrier coché" width="96">

# Agend'agent

<!-- hub:accroche -->Gérer les horaires, les absences et les missions des agents des collectivités dans un collège ou un lycée.<!-- /hub:accroche -->

![Version](https://img.shields.io/badge/version-1.1.0-4f46e5)
![Windows](https://img.shields.io/badge/Windows-x64-0078d4)
![Données chiffrées sur le poste](https://img.shields.io/badge/donn%C3%A9es-chiffr%C3%A9es%20sur%20le%20poste-0e8a5f)
![Licence MIT](https://img.shields.io/badge/licence-MIT-667085)

[Télécharger la dernière version](https://github.com/collet-david-pro/Agendagent/releases) ·
[Notice d'installation](LISEZMOI.txt)

![Tableau de bord d'Agend'agent : agents présents, secteurs non assurés, heures à rattraper et points à traiter](docs/images/couverture.png)

</div>

---

## Le problème

<!-- hub:probleme -->

Dans un collège ou un lycée, l'entretien, la restauration, l'accueil et la maintenance sont assurés par des agents du Département ou de la Région. C'est le secrétaire général qui organise leur travail : emplois du temps, permanences des vacances, absences, heures à rattraper, missions, contrats des remplaçants. Ces informations sont souvent dispersées entre des tableurs et du papier. Savoir si un agent fait bien ses heures sur l'année, ou ce qui ne sera pas fait quand quelqu'un est absent, demande alors de tout recompter.

<!-- /hub:probleme -->

## Fonctionnalités

<!-- hub:fonctionnalites -->

- **Tableau de bord** : qui est là, quels secteurs ne seront pas assurés aujourd'hui, qui doit des heures et à qui l'établissement en doit.
- **Semaine type par agent** : on trace les horaires à la souris, avec l'activité et les secteurs. Travail de nuit et week-end possibles. Un changement en cours d'année s'applique à partir de la date choisie.
- **Calendrier annuel** : vacances et jours fériés récupérés en ligne, permanences avec le choix des agents qui viennent, corrections à la main toujours conservées.
- **Heures de l'année** : le total prévu de chaque agent, comparé à ce qu'il doit faire. Les volumes se règlent dans les paramètres.
- **Absences et rattrapages** : avec ou sans rattrapage, un seul compteur par agent, dans les deux sens. Un coefficient (1,25, 1,5 ou libre) quand une heure faite compte pour plus, ou pour moins. Un rappel renforcé commence en juin, avant la remise à zéro.
- **Missions** : un ordre de mission en PDF, même pour plusieurs agents, son suivi et l'exemplaire signé.
- **Contractuels** : contrats, agent remplacé ou poste vacant, alerte avant la fin du contrat.
- **Impressions sur une page**, en A4 ou en A3 : emploi du temps, calendrier annuel, planning de l'équipe. Les absences n'y figurent jamais.
- **Bilan pour les RH et dossier d'un agent** en PDF, à la demande. Le bilan est protégé par un mot de passe.
- **Année suivante** : elle se prépare à l'avance sans toucher à l'année en cours, et prend le relais toute seule à la rentrée.

<!-- /hub:fonctionnalites -->

<table>
  <tr>
    <td align="center"><img src="docs/images/planning.png" alt="Planning du jour : une ligne par agent, avec les absences et l'heure actuelle"><br><sub>Planning du jour</sub></td>
    <td align="center"><img src="docs/images/emploi-du-temps.png" alt="Semaine type d'un agent, avec la fenêtre qui modifie une plage horaire"><br><sub>Semaine type</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/calendrier.png" alt="Calendrier annuel d'un agent : jours travaillés, permanences, jours fériés et absence"><br><sub>Calendrier annuel d'un agent</sub></td>
    <td align="center"><img src="docs/images/absences.png" alt="Compteurs d'heures de chaque agent et liste des absences de l'année"><br><sub>Absences et rattrapages</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/agents.png" alt="Liste des agents avec leur statut, leurs secteurs et leurs heures de l'année"><br><sub>L'équipe et ses heures</sub></td>
    <td align="center"><img src="docs/images/missions.png" alt="Liste des missions avec leur échéance, leur état et leur signature"><br><sub>Missions</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/impression.png" alt="Aperçu avant impression de l'emploi du temps d'un agent, sur une page"><br><sub>Document à imprimer</sub></td>
    <td align="center"><img src="docs/images/sombre.png" alt="Planning du jour en mode sombre"><br><sub>Mode sombre</sub></td>
  </tr>
</table>

> **Note :** les captures montrent un collège et des agents fictifs.

## Installation

<!-- hub:installation -->

1. Prérequis : un PC sous Windows 10 ou 11 (64 bits). L'affichage utilise Microsoft Edge WebView2, fourni avec Windows.
2. Téléchargez `agendagent-installation.exe` depuis la [page des versions](https://github.com/collet-david-pro/Agendagent/releases) et double-cliquez dessus. Aucun droit administrateur n'est nécessaire.
3. L'application n'est pas signée par un certificat payant : Windows peut afficher « Windows a protégé votre ordinateur ». Choisissez « Informations complémentaires », puis « Exécuter quand même », uniquement pour un fichier venant de la page des versions.
4. Au premier lancement, choisissez un mot de passe, puis **notez sur papier le code de secours** affiché en grand. Sans l'un ni l'autre, les données sont définitivement perdues.

**Version portable** : décompressez `agendagent-windows-amd64.zip` dans un dossier à vous. Les données seront rangées à côté du programme.

**Pour essayer sans risque** : « Essayer avec des données fictives », sur l'écran d'ouverture.

**Mettre à jour** : fermez Agend'agent et relancez le nouvel installateur. Les données sont conservées.

<!-- /hub:installation -->

## Premiers pas

Le tableau de bord affiche les étapes de la mise en place, dans l'ordre :

1. Compléter les paramètres : horaires d'ouverture, heures d'un 100 %, signataires.
2. Créer les bâtiments, les salles et les secteurs.
3. Ajouter les agents, avec leur contrat s'il y en a un.
4. Saisir les semaines types, en copiant celle d'un collègue si elle est proche.
5. Choisir les jours de permanence, et qui vient.

## Confidentialité

- L'application s'ouvre avec un mot de passe obligatoire. La base, les documents et les sauvegardes sont chiffrés sur le poste, et rien n'est envoyé en ligne.
- Deux usages d'internet seulement : lire le calendrier scolaire (data.education.gouv.fr et calendrier.api.gouv.fr) et vérifier s'il existe une nouvelle version, ce qui se désactive.
- **Aucun document médical** : seuls les contrats et les ordres de mission sont acceptés. Pour une absence, seul le type est noté.
- Un PDF enregistré ou imprimé n'est plus protégé par l'application.
- Avant un usage réel, parlez-en au délégué à la protection des données de votre établissement.

## Stack technique

<!-- hub:stack -->

- **Go** : le moteur, c'est-à-dire les règles, les calculs et les données.
- **Wails** : transforme l'application en un programme Windows avec sa fenêtre.
- **Svelte et TypeScript** : les écrans.
- **SQLite chiffré** (modernc.org/sqlite, AES-256) : la base de données, dans un simple fichier.
- **Argon2id** : protège la clé des données par le mot de passe et par le code de secours.
- **gofpdf et pdfcpu** : fabrication, assemblage et protection des PDF.
- **PDF.js** : affichage et impression des PDF.

<!-- /hub:stack -->

## Fait avec l'IA

<!-- hub:ia -->

Conçu et codé par Claude (Claude Code). David a défini le besoin du secrétariat général, tranché chaque règle de calcul et validé la maquette.

<!-- /hub:ia -->

<details>
<summary><strong>Développement</strong></summary>

Prérequis : Go 1.26 et Node.js 20 ou plus. Le Makefile appelle Wails dans la version du projet.

```sh
make install-deps   # dépendances Go et npm
make dev            # lancement avec rechargement à chaud
make test           # tests du moteur
make check          # vérification des types de l'interface
make essai          # parcours complets dans Chrome, avec le vrai moteur
make installer      # programme Windows et installateur (NSIS requis)
```

Un tag `v*` poussé sur GitHub compile et publie une version.

| Dossier | Rôle |
|---|---|
| `internal/metier` | règles de calcul : heures, absences, permanences, missions |
| `internal/coffre` | mot de passe, code de secours, chiffrement |
| `internal/base` | base de données et conversion d'une version à l'autre |
| `internal/calendrier` | vacances scolaires et jours fériés |
| `internal/pdf` | documents à imprimer |
| `internal/demo` | données fictives de la démonstration |
| `internal/app` | services utilisés par les écrans |
| `frontend` | les écrans (Svelte) et les essais de bout en bout |
| `cmd/essai` | serveur local des essais, absent de l'application livrée |

</details>

## Reprendre le projet

Ce dépôt n'accepte ni proposition de modification ni signalement. Vous pouvez en revanche le copier (bouton « Fork »), l'adapter et diffuser votre propre version, en conservant le texte de la licence.

## Licence

MIT, voir [LICENSE](LICENSE). Calendrier : ministère de l'Éducation nationale et API Calendrier, sous Licence Ouverte 2.0.
