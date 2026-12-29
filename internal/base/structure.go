package base

import "database/sql"

// VersionActuelle est le numéro de structure attendu par cette version.
//
// RÈGLE : une version publiée ne change jamais une étape existante. Toute
// évolution ajoute une étape à la fin de la liste, avec un essai de conversion
// à partir de chaque version publiée (voir base_test.go).
var VersionActuelle = len(etapes)

// etapes[n] fait passer la base de la structure n à la structure n+1.
var etapes = []func(*sql.Tx) error{
	func(tx *sql.Tx) error { _, err := tx.Exec(structure1); return err }, // 1.0.0
	func(tx *sql.Tx) error { _, err := tx.Exec(structure2); return err }, // 1.1.0
}

// Coefficient de rattrapage, en centièmes. Ce qui est déjà saisi garde 1.
const structure2 = `
ALTER TABLE heures_plus ADD COLUMN coef INTEGER NOT NULL DEFAULT 100;
ALTER TABLE missions ADD COLUMN coef INTEGER NOT NULL DEFAULT 100;
`

// Les plages d'un emploi du temps et les salles d'un secteur sont gardées en
// JSON : elles se lisent et s'écrivent toujours d'un bloc.
const structure1 = `
CREATE TABLE parametres (cle TEXT PRIMARY KEY, valeur TEXT NOT NULL) WITHOUT ROWID;

CREATE TABLE annees (
	id INTEGER PRIMARY KEY,
	debut TEXT NOT NULL UNIQUE,
	fin TEXT NOT NULL,
	CHECK (fin > debut)
);

CREATE TABLE etablissements (
	id INTEGER PRIMARY KEY,
	nom TEXT NOT NULL,
	genre TEXT NOT NULL DEFAULT 'collège',
	adresse TEXT NOT NULL DEFAULT '',
	ville TEXT NOT NULL DEFAULT '',
	chef TEXT NOT NULL DEFAULT '',
	secretaire TEXT NOT NULL DEFAULT '',
	collectivite TEXT NOT NULL DEFAULT '',
	academie TEXT NOT NULL DEFAULT '',
	zone_feries TEXT NOT NULL DEFAULT 'metropole',
	jours TEXT NOT NULL,
	synchro_le TEXT NOT NULL DEFAULT '',
	logo BLOB,
	logo_collectivite BLOB
);

CREATE TABLE activites (
	id INTEGER PRIMARY KEY,
	nom TEXT NOT NULL,
	court TEXT NOT NULL,
	icone TEXT NOT NULL DEFAULT 'briefcase',
	genre TEXT NOT NULL DEFAULT '',
	comptee INTEGER NOT NULL DEFAULT 1,
	etab INTEGER REFERENCES etablissements(id) ON DELETE CASCADE,
	archivee INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE types_agents (
	id INTEGER PRIMARY KEY,
	nom TEXT NOT NULL,
	contrat INTEGER NOT NULL DEFAULT 0,
	etab INTEGER REFERENCES etablissements(id) ON DELETE CASCADE,
	archive INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE volumes (
	type INTEGER NOT NULL REFERENCES types_agents(id) ON DELETE CASCADE,
	annee TEXT NOT NULL,
	minutes INTEGER NOT NULL,
	par_semaine INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (type, annee)
);

CREATE TABLE batiments (id INTEGER PRIMARY KEY, etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE, nom TEXT NOT NULL);
CREATE TABLE salles (
	id INTEGER PRIMARY KEY,
	batiment INTEGER NOT NULL REFERENCES batiments(id) ON DELETE CASCADE,
	etage TEXT NOT NULL DEFAULT '',
	nom TEXT NOT NULL,
	categorie TEXT NOT NULL DEFAULT 'Autre'
);
CREATE TABLE secteurs (id INTEGER PRIMARY KEY, etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE);
CREATE TABLE secteurs_annees (
	secteur INTEGER NOT NULL REFERENCES secteurs(id) ON DELETE CASCADE,
	annee TEXT NOT NULL,
	code TEXT NOT NULL,
	nom TEXT NOT NULL,
	salles TEXT NOT NULL DEFAULT '[]',
	actif INTEGER NOT NULL DEFAULT 1,
	PRIMARY KEY (secteur, annee)
);

CREATE TABLE agents (
	id INTEGER PRIMARY KEY,
	nom TEXT NOT NULL,
	prenom TEXT NOT NULL DEFAULT '',
	mail TEXT NOT NULL DEFAULT '',
	tel TEXT NOT NULL DEFAULT '',
	fonction TEXT NOT NULL DEFAULT '',
	couleur TEXT NOT NULL,
	etab INTEGER NOT NULL REFERENCES etablissements(id),
	arrivee TEXT NOT NULL DEFAULT '',
	depart TEXT NOT NULL DEFAULT '',
	archive INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE situations (
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	annee TEXT NOT NULL,
	type INTEGER NOT NULL REFERENCES types_agents(id),
	quotite INTEGER NOT NULL DEFAULT 100,
	manuel INTEGER,
	PRIMARY KEY (agent, annee)
);
CREATE TABLE contrats (
	id INTEGER PRIMARY KEY,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	debut TEXT NOT NULL,
	fin TEXT NOT NULL,
	semaine INTEGER NOT NULL,
	vacances INTEGER NOT NULL,
	remplace INTEGER REFERENCES agents(id) ON DELETE SET NULL,
	CHECK (fin >= debut)
);
CREATE TABLE horaires (
	id INTEGER PRIMARY KEY,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	debut TEXT NOT NULL,
	semaine TEXT NOT NULL,
	permanence TEXT NOT NULL DEFAULT '[]',
	UNIQUE (agent, debut)
);
CREATE TABLE jours_agents (
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	plages TEXT NOT NULL,
	PRIMARY KEY (agent, date)
);

CREATE TABLE vacances (
	id INTEGER PRIMARY KEY,
	etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE,
	nom TEXT NOT NULL,
	debut TEXT NOT NULL,
	fin TEXT NOT NULL,
	manuel INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE feries (
	etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	nom TEXT NOT NULL,
	PRIMARY KEY (etab, date)
);
CREATE TABLE jours_corriges (
	etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	type TEXT NOT NULL,
	PRIMARY KEY (etab, date)
);
CREATE TABLE permanences (
	etab INTEGER NOT NULL REFERENCES etablissements(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	PRIMARY KEY (etab, date, agent)
);

CREATE TABLE absences (
	id INTEGER PRIMARY KEY,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	debut TEXT NOT NULL,
	fin TEXT NOT NULL,
	h1 INTEGER NOT NULL DEFAULT -1,
	h2 INTEGER NOT NULL DEFAULT -1,
	type TEXT NOT NULL,
	rattrapage INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX absences_agent ON absences(agent, debut);

CREATE TABLE signataires (id INTEGER PRIMARY KEY, nom TEXT NOT NULL, fonction TEXT NOT NULL, rang INTEGER NOT NULL DEFAULT 0);
CREATE TABLE missions (
	id INTEGER PRIMARY KEY,
	annee TEXT NOT NULL,
	numero INTEGER NOT NULL,
	etab INTEGER NOT NULL REFERENCES etablissements(id),
	titre TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	debut TEXT NOT NULL,
	echeance TEXT NOT NULL,
	frequence TEXT NOT NULL DEFAULT '',
	temps TEXT NOT NULL DEFAULT '',
	libre TEXT NOT NULL DEFAULT '',
	h1 INTEGER NOT NULL DEFAULT -1,
	h2 INTEGER NOT NULL DEFAULT -1,
	rattrapage INTEGER NOT NULL DEFAULT 0,
	etat TEXT NOT NULL DEFAULT 'faire',
	signataire INTEGER REFERENCES signataires(id) ON DELETE SET NULL,
	UNIQUE (annee, numero)
);
CREATE TABLE missions_agents (
	mission INTEGER NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	rang INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (mission, agent)
);
CREATE TABLE missions_notes (
	id INTEGER PRIMARY KEY,
	mission INTEGER NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	texte TEXT NOT NULL
);
CREATE TABLE heures_plus (
	id INTEGER PRIMARY KEY,
	agent INTEGER NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	minutes INTEGER NOT NULL,
	motif TEXT NOT NULL DEFAULT '',
	mission INTEGER REFERENCES missions(id) ON DELETE CASCADE
);

CREATE TABLE documents (
	id INTEGER PRIMARY KEY,
	genre TEXT NOT NULL CHECK (genre IN ('contrat', 'mission')),
	nom TEXT NOT NULL,
	fichier TEXT NOT NULL UNIQUE,
	taille INTEGER NOT NULL,
	ajoute_le TEXT NOT NULL,
	signe INTEGER NOT NULL DEFAULT 0,
	agent INTEGER REFERENCES agents(id) ON DELETE SET NULL,
	mission INTEGER REFERENCES missions(id) ON DELETE SET NULL
);
`
