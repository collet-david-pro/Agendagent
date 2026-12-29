export namespace app {
	
	export class Mouvement {
	    genre: string;
	    absence: metier.Absence;
	    plus: metier.HeuresPlus;
	    agent: number;
	    date: string;
	    minutes: number;
	    total: number;
	    avenir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Mouvement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.genre = source["genre"];
	        this.absence = this.convertValues(source["absence"], metier.Absence);
	        this.plus = this.convertValues(source["plus"], metier.HeuresPlus);
	        this.agent = source["agent"];
	        this.date = source["date"];
	        this.minutes = source["minutes"];
	        this.total = source["total"];
	        this.avenir = source["avenir"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Compteur {
	    agent: number;
	    solde: number;
	    avenir: number;
	    restants: number;
	
	    static createFrom(source: any = {}) {
	        return new Compteur(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.solde = source["solde"];
	        this.avenir = source["avenir"];
	        this.restants = source["restants"];
	    }
	}
	export class Absences {
	    compteurs: Compteur[];
	    mouvements: Mouvement[];
	    fin: string;
	    jours: number;
	
	    static createFrom(source: any = {}) {
	        return new Absences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compteurs = this.convertValues(source["compteurs"], Compteur);
	        this.mouvements = this.convertValues(source["mouvements"], Mouvement);
	        this.fin = source["fin"];
	        this.jours = source["jours"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Agent {
	    id: number;
	    nom: string;
	    prenom: string;
	    mail: string;
	    tel: string;
	    fonction: string;
	    couleur: string;
	    etab: number;
	    arrivee: string;
	    depart: string;
	    archive: boolean;
	    type: number;
	    typeNom: string;
	    quotite: number;
	    manuel: number;
	    aManuel: boolean;
	    sousContrat: boolean;
	    dansAnnee: boolean;
	    enPoste: boolean;
	    remplace: number;
	    contratFin: string;
	
	    static createFrom(source: any = {}) {
	        return new Agent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.prenom = source["prenom"];
	        this.mail = source["mail"];
	        this.tel = source["tel"];
	        this.fonction = source["fonction"];
	        this.couleur = source["couleur"];
	        this.etab = source["etab"];
	        this.arrivee = source["arrivee"];
	        this.depart = source["depart"];
	        this.archive = source["archive"];
	        this.type = source["type"];
	        this.typeNom = source["typeNom"];
	        this.quotite = source["quotite"];
	        this.manuel = source["manuel"];
	        this.aManuel = source["aManuel"];
	        this.sousContrat = source["sousContrat"];
	        this.dansAnnee = source["dansAnnee"];
	        this.enPoste = source["enPoste"];
	        this.remplace = source["remplace"];
	        this.contratFin = source["contratFin"];
	    }
	}
	export class Alerte {
	    titre: string;
	    detail: string;
	    page: string;
	    ton: string;
	
	    static createFrom(source: any = {}) {
	        return new Alerte(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.titre = source["titre"];
	        this.detail = source["detail"];
	        this.page = source["page"];
	        this.ton = source["ton"];
	    }
	}
	export class Annee {
	    debut: string;
	    fin: string;
	    libelle: string;
	    etat: string;
	
	    static createFrom(source: any = {}) {
	        return new Annee(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.debut = source["debut"];
	        this.fin = source["fin"];
	        this.libelle = source["libelle"];
	        this.etat = source["etat"];
	    }
	}
	export class AnneeAgent {
	    annee: Annee;
	    bilan: metier.Bilan;
	
	    static createFrom(source: any = {}) {
	        return new AnneeAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.annee = this.convertValues(source["annee"], Annee);
	        this.bilan = this.convertValues(source["bilan"], metier.Bilan);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Apercu {
	    jeton: string;
	    nom: string;
	    url: string;
	    secret: boolean;
	    pages: number;
	
	    static createFrom(source: any = {}) {
	        return new Apercu(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jeton = source["jeton"];
	        this.nom = source["nom"];
	        this.url = source["url"];
	        this.secret = source["secret"];
	        this.pages = source["pages"];
	    }
	}
	export class BilanAgent {
	    agent: number;
	    bilan: metier.Bilan;
	    secteurs: number[];
	
	    static createFrom(source: any = {}) {
	        return new BilanAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.bilan = this.convertValues(source["bilan"], metier.Bilan);
	        this.secteurs = source["secteurs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Etape {
	    titre: string;
	    detail: string;
	    page: string;
	    etat: string;
	
	    static createFrom(source: any = {}) {
	        return new Etape(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.titre = source["titre"];
	        this.detail = source["detail"];
	        this.page = source["page"];
	        this.etat = source["etat"];
	    }
	}
	export class FinContrat {
	    agent: number;
	    fin: string;
	    jours: number;
	
	    static createFrom(source: any = {}) {
	        return new FinContrat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.fin = source["fin"];
	        this.jours = source["jours"];
	    }
	}
	export class Interruption {
	    d: number;
	    f: number;
	    type: string;
	    rattrapage: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Interruption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.d = source["d"];
	        this.f = source["f"];
	        this.type = source["type"];
	        this.rattrapage = source["rattrapage"];
	    }
	}
	export class Ligne {
	    agent: number;
	    plages: metier.Plage[];
	    absences: Interruption[];
	    remplacant: number;
	
	    static createFrom(source: any = {}) {
	        return new Ligne(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.plages = this.convertValues(source["plages"], metier.Plage);
	        this.absences = this.convertValues(source["absences"], Interruption);
	        this.remplacant = source["remplacant"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Journee {
	    jour: string;
	    info: metier.InfoJour;
	    lignes: Ligne[];
	    manques: metier.Manque[];
	    reunis: metier.Creneau[];
	
	    static createFrom(source: any = {}) {
	        return new Journee(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jour = source["jour"];
	        this.info = this.convertValues(source["info"], metier.InfoJour);
	        this.lignes = this.convertValues(source["lignes"], Ligne);
	        this.manques = this.convertValues(source["manques"], metier.Manque);
	        this.reunis = this.convertValues(source["reunis"], metier.Creneau);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Bord {
	    journee: Journee;
	    compteurs: Compteur[];
	    rappel: boolean;
	    fin: string;
	    jours: number;
	    contrats: FinContrat[];
	    missions: number[];
	    alertes: Alerte[];
	    etapes: Etape[];
	
	    static createFrom(source: any = {}) {
	        return new Bord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.journee = this.convertValues(source["journee"], Journee);
	        this.compteurs = this.convertValues(source["compteurs"], Compteur);
	        this.rappel = source["rappel"];
	        this.fin = source["fin"];
	        this.jours = source["jours"];
	        this.contrats = this.convertValues(source["contrats"], FinContrat);
	        this.missions = source["missions"];
	        this.alertes = this.convertValues(source["alertes"], Alerte);
	        this.etapes = this.convertValues(source["etapes"], Etape);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class JourAgent {
	    x: string;
	    info: metier.InfoJour;
	    minutes: number;
	    permanence: boolean;
	    absence: string;
	    perdues: number;
	    modifie: boolean;
	    enPoste: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JourAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.info = this.convertValues(source["info"], metier.InfoJour);
	        this.minutes = source["minutes"];
	        this.permanence = source["permanence"];
	        this.absence = source["absence"];
	        this.perdues = source["perdues"];
	        this.modifie = source["modifie"];
	        this.enPoste = source["enPoste"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CalendrierAgent {
	    jours: JourAgent[];
	    bilan: metier.Bilan;
	
	    static createFrom(source: any = {}) {
	        return new CalendrierAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jours = this.convertValues(source["jours"], JourAgent);
	        this.bilan = this.convertValues(source["bilan"], metier.Bilan);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class JourEtab {
	    x: string;
	    info: metier.InfoJour;
	    ferie: string;
	    viennent: number[];
	
	    static createFrom(source: any = {}) {
	        return new JourEtab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.info = this.convertValues(source["info"], metier.InfoJour);
	        this.ferie = source["ferie"];
	        this.viennent = source["viennent"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CalendrierEtab {
	    etab: number;
	    jours: JourEtab[];
	    ouverts: number;
	    permanences: number;
	    feries: number;
	    vacances: metier.Vacances[];
	    synchroLe: string;
	    incomplet: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CalendrierEtab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.etab = source["etab"];
	        this.jours = this.convertValues(source["jours"], JourEtab);
	        this.ouverts = source["ouverts"];
	        this.permanences = source["permanences"];
	        this.feries = source["feries"];
	        this.vacances = this.convertValues(source["vacances"], metier.Vacances);
	        this.synchroLe = source["synchroLe"];
	        this.incomplet = source["incomplet"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Reglages {
	    debutAnnee: string;
	    rappel: string;
	    verrou: number;
	    verifierVersion: boolean;
	    separes: boolean;
	    dossierDocuments: string;
	    dossierSauvegardes: string;
	    derniereSauvegarde: string;
	    erreurSauvegarde: string;
	
	    static createFrom(source: any = {}) {
	        return new Reglages(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.debutAnnee = source["debutAnnee"];
	        this.rappel = source["rappel"];
	        this.verrou = source["verrou"];
	        this.verifierVersion = source["verifierVersion"];
	        this.separes = source["separes"];
	        this.dossierDocuments = source["dossierDocuments"];
	        this.dossierSauvegardes = source["dossierSauvegardes"];
	        this.derniereSauvegarde = source["derniereSauvegarde"];
	        this.erreurSauvegarde = source["erreurSauvegarde"];
	    }
	}
	export class Gain {
	    agent: number;
	    minutes: number;
	    comptees: number;
	
	    static createFrom(source: any = {}) {
	        return new Gain(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.minutes = source["minutes"];
	        this.comptees = source["comptees"];
	    }
	}
	export class Mission {
	    id: number;
	    annee: string;
	    numero: number;
	    etab: number;
	    titre: string;
	    detail: string;
	    debut: string;
	    echeance: string;
	    frequence: string;
	    temps: string;
	    libre: string;
	    h1: number;
	    h2: number;
	    rattrapage: boolean;
	    coef: number;
	    etat: string;
	    signataire: number;
	    agents: number[];
	    notes: metier.Note[];
	    retard: boolean;
	    gains: Gain[];
	    original: number;
	    signe: number;
	
	    static createFrom(source: any = {}) {
	        return new Mission(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.etab = source["etab"];
	        this.titre = source["titre"];
	        this.detail = source["detail"];
	        this.debut = source["debut"];
	        this.echeance = source["echeance"];
	        this.frequence = source["frequence"];
	        this.temps = source["temps"];
	        this.libre = source["libre"];
	        this.h1 = source["h1"];
	        this.h2 = source["h2"];
	        this.rattrapage = source["rattrapage"];
	        this.coef = source["coef"];
	        this.etat = source["etat"];
	        this.signataire = source["signataire"];
	        this.agents = source["agents"];
	        this.notes = this.convertValues(source["notes"], metier.Note);
	        this.retard = source["retard"];
	        this.gains = this.convertValues(source["gains"], Gain);
	        this.original = source["original"];
	        this.signe = source["signe"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Contexte {
	    jour: string;
	    minute: number;
	    demo: boolean;
	    miseEnPlace: boolean;
	    lectureSeule: boolean;
	    annees: Annee[];
	    an: Annee;
	    ref: string;
	    etabs: metier.Etablissement[];
	    etab: number;
	    activites: metier.Activite[];
	    types: metier.TypeAgent[];
	    agents: Agent[];
	    secteurs: metier.Secteur[];
	    batiments: base.Batiment[];
	    missions: Mission[];
	    documents: base.Document[];
	    signataires: base.Signataire[];
	    pause: metier.Pause;
	    reglages: Reglages;
	    typesAbsence: string[];
	    academies: calendrier.Academie[];
	    mention: string;
	
	    static createFrom(source: any = {}) {
	        return new Contexte(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jour = source["jour"];
	        this.minute = source["minute"];
	        this.demo = source["demo"];
	        this.miseEnPlace = source["miseEnPlace"];
	        this.lectureSeule = source["lectureSeule"];
	        this.annees = this.convertValues(source["annees"], Annee);
	        this.an = this.convertValues(source["an"], Annee);
	        this.ref = source["ref"];
	        this.etabs = this.convertValues(source["etabs"], metier.Etablissement);
	        this.etab = source["etab"];
	        this.activites = this.convertValues(source["activites"], metier.Activite);
	        this.types = this.convertValues(source["types"], metier.TypeAgent);
	        this.agents = this.convertValues(source["agents"], Agent);
	        this.secteurs = this.convertValues(source["secteurs"], metier.Secteur);
	        this.batiments = this.convertValues(source["batiments"], base.Batiment);
	        this.missions = this.convertValues(source["missions"], Mission);
	        this.documents = this.convertValues(source["documents"], base.Document);
	        this.signataires = this.convertValues(source["signataires"], base.Signataire);
	        this.pause = this.convertValues(source["pause"], metier.Pause);
	        this.reglages = this.convertValues(source["reglages"], Reglages);
	        this.typesAbsence = source["typesAbsence"];
	        this.academies = this.convertValues(source["academies"], calendrier.Academie);
	        this.mention = source["mention"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Demande {
	    genre: string;
	    annee: string;
	    etab: number;
	    a3: boolean;
	    agents: number[];
	    lundi: string;
	    mission: number;
	    signataire: number;
	    rh: pdf.OptionsRH;
	    documents: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Demande(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.genre = source["genre"];
	        this.annee = source["annee"];
	        this.etab = source["etab"];
	        this.a3 = source["a3"];
	        this.agents = source["agents"];
	        this.lundi = source["lundi"];
	        this.mission = source["mission"];
	        this.signataire = source["signataire"];
	        this.rh = this.convertValues(source["rh"], pdf.OptionsRH);
	        this.documents = source["documents"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Etat {
	    phase: string;
	    demo: boolean;
	    version: string;
	    dossier: string;
	    portable: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Etat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phase = source["phase"];
	        this.demo = source["demo"];
	        this.version = source["version"];
	        this.dossier = source["dossier"];
	        this.portable = source["portable"];
	        this.message = source["message"];
	    }
	}
	export class Horaires {
	    effet: string;
	    version: string;
	    semaine: metier.Plage[][];
	    perm: metier.Plage[];
	    versions: string[];
	    depassements: metier.Depassement[];
	    bilan: metier.Bilan;
	    durees: number[];
	    pauses: boolean[];
	
	    static createFrom(source: any = {}) {
	        return new Horaires(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.effet = source["effet"];
	        this.version = source["version"];
	        this.semaine = this.convertValues(source["semaine"], metier.Plage);
	        this.perm = this.convertValues(source["perm"], metier.Plage);
	        this.versions = source["versions"];
	        this.depassements = this.convertValues(source["depassements"], metier.Depassement);
	        this.bilan = this.convertValues(source["bilan"], metier.Bilan);
	        this.durees = source["durees"];
	        this.pauses = source["pauses"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Fiche {
	    agent: Agent;
	    bilan: metier.Bilan;
	    compteur: Compteur;
	    contrats: metier.Contrat[];
	    horaires: Horaires;
	    mouvements: Mouvement[];
	    historique: AnneeAgent[];
	    missions: Mission[];
	
	    static createFrom(source: any = {}) {
	        return new Fiche(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.bilan = this.convertValues(source["bilan"], metier.Bilan);
	        this.compteur = this.convertValues(source["compteur"], Compteur);
	        this.contrats = this.convertValues(source["contrats"], metier.Contrat);
	        this.horaires = this.convertValues(source["horaires"], Horaires);
	        this.mouvements = this.convertValues(source["mouvements"], Mouvement);
	        this.historique = this.convertValues(source["historique"], AnneeAgent);
	        this.missions = this.convertValues(source["missions"], Mission);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FichierChoisi {
	    jeton: string;
	    nom: string;
	    taille: number;
	
	    static createFrom(source: any = {}) {
	        return new FichierChoisi(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jeton = source["jeton"];
	        this.nom = source["nom"];
	        this.taille = source["taille"];
	    }
	}
	
	
	
	
	
	
	
	
	
	
	export class NouvelleVersion {
	    version: string;
	    adresse: string;
	
	    static createFrom(source: any = {}) {
	        return new NouvelleVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.adresse = source["adresse"];
	    }
	}
	export class Preparation {
	    annee: Annee;
	    jours: number;
	    etapes: Etape[];
	
	    static createFrom(source: any = {}) {
	        return new Preparation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.annee = this.convertValues(source["annee"], Annee);
	        this.jours = source["jours"];
	        this.etapes = this.convertValues(source["etapes"], Etape);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SaisieAgent {
	    agent: metier.Agent;
	    type: number;
	    quotite: number;
	    aManuel: boolean;
	    manuel: number;
	    annee: string;
	    contrat?: metier.Contrat;
	
	    static createFrom(source: any = {}) {
	        return new SaisieAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = this.convertValues(source["agent"], metier.Agent);
	        this.type = source["type"];
	        this.quotite = source["quotite"];
	        this.aManuel = source["aManuel"];
	        this.manuel = source["manuel"];
	        this.annee = source["annee"];
	        this.contrat = this.convertValues(source["contrat"], metier.Contrat);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Sauvegarde {
	    jeton: string;
	    nom: string;
	    date: string;
	    documents: number;
	
	    static createFrom(source: any = {}) {
	        return new Sauvegarde(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jeton = source["jeton"];
	        this.nom = source["nom"];
	        this.date = source["date"];
	        this.documents = source["documents"];
	    }
	}
	export class Simulation {
	    erreur: string;
	    minutes: number;
	    avant: number;
	    apres: number;
	    manques: string[];
	    gains: Gain[];
	
	    static createFrom(source: any = {}) {
	        return new Simulation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.erreur = source["erreur"];
	        this.minutes = source["minutes"];
	        this.avant = source["avant"];
	        this.apres = source["apres"];
	        this.manques = source["manques"];
	        this.gains = this.convertValues(source["gains"], Gain);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace base {
	
	export class Salle {
	    id: number;
	    batiment: number;
	    etage: string;
	    nom: string;
	    categorie: string;
	
	    static createFrom(source: any = {}) {
	        return new Salle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.batiment = source["batiment"];
	        this.etage = source["etage"];
	        this.nom = source["nom"];
	        this.categorie = source["categorie"];
	    }
	}
	export class Batiment {
	    id: number;
	    etab: number;
	    nom: string;
	    salles: Salle[];
	
	    static createFrom(source: any = {}) {
	        return new Batiment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.etab = source["etab"];
	        this.nom = source["nom"];
	        this.salles = this.convertValues(source["salles"], Salle);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Document {
	    id: number;
	    genre: string;
	    nom: string;
	    taille: number;
	    ajouteLe: string;
	    signe: boolean;
	    agent: number;
	    mission: number;
	
	    static createFrom(source: any = {}) {
	        return new Document(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.genre = source["genre"];
	        this.nom = source["nom"];
	        this.taille = source["taille"];
	        this.ajouteLe = source["ajouteLe"];
	        this.signe = source["signe"];
	        this.agent = source["agent"];
	        this.mission = source["mission"];
	    }
	}
	
	export class Signataire {
	    id: number;
	    nom: string;
	    fonction: string;
	    rang: number;
	
	    static createFrom(source: any = {}) {
	        return new Signataire(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.fonction = source["fonction"];
	        this.rang = source["rang"];
	    }
	}

}

export namespace calendrier {
	
	export class Academie {
	    nom: string;
	    zone: string;
	    zoneFeries: string;
	
	    static createFrom(source: any = {}) {
	        return new Academie(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nom = source["nom"];
	        this.zone = source["zone"];
	        this.zoneFeries = source["zoneFeries"];
	    }
	}

}

export namespace metier {
	
	export class Absence {
	    id: number;
	    agent: number;
	    debut: string;
	    fin: string;
	    h1: number;
	    h2: number;
	    type: string;
	    rattrapage: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Absence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.agent = source["agent"];
	        this.debut = source["debut"];
	        this.fin = source["fin"];
	        this.h1 = source["h1"];
	        this.h2 = source["h2"];
	        this.type = source["type"];
	        this.rattrapage = source["rattrapage"];
	    }
	}
	export class Activite {
	    id: number;
	    nom: string;
	    court: string;
	    icone: string;
	    genre: string;
	    comptee: boolean;
	    etab: number;
	    archivee: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Activite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.court = source["court"];
	        this.icone = source["icone"];
	        this.genre = source["genre"];
	        this.comptee = source["comptee"];
	        this.etab = source["etab"];
	        this.archivee = source["archivee"];
	    }
	}
	export class Agent {
	    id: number;
	    nom: string;
	    prenom: string;
	    mail: string;
	    tel: string;
	    fonction: string;
	    couleur: string;
	    etab: number;
	    arrivee: string;
	    depart: string;
	    archive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Agent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.prenom = source["prenom"];
	        this.mail = source["mail"];
	        this.tel = source["tel"];
	        this.fonction = source["fonction"];
	        this.couleur = source["couleur"];
	        this.etab = source["etab"];
	        this.arrivee = source["arrivee"];
	        this.depart = source["depart"];
	        this.archive = source["archive"];
	    }
	}
	export class Bilan {
	    prevu: number;
	    fait: number;
	    jours: number;
	    permanences: number;
	    restants: number;
	    du: number;
	    aDu: boolean;
	    manuel: boolean;
	    sousContrat: boolean;
	    semaine: number;
	    permanence: number;
	    solde: number;
	    avenir: number;
	    contratHebdo: number;
	    contratVac: number;
	
	    static createFrom(source: any = {}) {
	        return new Bilan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prevu = source["prevu"];
	        this.fait = source["fait"];
	        this.jours = source["jours"];
	        this.permanences = source["permanences"];
	        this.restants = source["restants"];
	        this.du = source["du"];
	        this.aDu = source["aDu"];
	        this.manuel = source["manuel"];
	        this.sousContrat = source["sousContrat"];
	        this.semaine = source["semaine"];
	        this.permanence = source["permanence"];
	        this.solde = source["solde"];
	        this.avenir = source["avenir"];
	        this.contratHebdo = source["contratHebdo"];
	        this.contratVac = source["contratVac"];
	    }
	}
	export class Contrat {
	    id: number;
	    agent: number;
	    debut: string;
	    fin: string;
	    semaine: number;
	    vacances: number;
	    remplace: number;
	
	    static createFrom(source: any = {}) {
	        return new Contrat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.agent = source["agent"];
	        this.debut = source["debut"];
	        this.fin = source["fin"];
	        this.semaine = source["semaine"];
	        this.vacances = source["vacances"];
	        this.remplace = source["remplace"];
	    }
	}
	export class Creneau {
	    d: number;
	    f: number;
	
	    static createFrom(source: any = {}) {
	        return new Creneau(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.d = source["d"];
	        this.f = source["f"];
	    }
	}
	export class Depassement {
	    jour: number;
	    d: number;
	    f: number;
	
	    static createFrom(source: any = {}) {
	        return new Depassement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jour = source["jour"];
	        this.d = source["d"];
	        this.f = source["f"];
	    }
	}
	export class JourOuverture {
	    ouvert: boolean;
	    min: number;
	    max: number;
	
	    static createFrom(source: any = {}) {
	        return new JourOuverture(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ouvert = source["ouvert"];
	        this.min = source["min"];
	        this.max = source["max"];
	    }
	}
	export class Etablissement {
	    id: number;
	    nom: string;
	    genre: string;
	    adresse: string;
	    ville: string;
	    chef: string;
	    secretaire: string;
	    collectivite: string;
	    academie: string;
	    zoneFeries: string;
	    jours: JourOuverture[];
	    synchroLe: string;
	
	    static createFrom(source: any = {}) {
	        return new Etablissement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.genre = source["genre"];
	        this.adresse = source["adresse"];
	        this.ville = source["ville"];
	        this.chef = source["chef"];
	        this.secretaire = source["secretaire"];
	        this.collectivite = source["collectivite"];
	        this.academie = source["academie"];
	        this.zoneFeries = source["zoneFeries"];
	        this.jours = this.convertValues(source["jours"], JourOuverture);
	        this.synchroLe = source["synchroLe"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HeuresPlus {
	    id: number;
	    agent: number;
	    date: string;
	    minutes: number;
	    coef: number;
	    motif: string;
	    mission: number;
	
	    static createFrom(source: any = {}) {
	        return new HeuresPlus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.agent = source["agent"];
	        this.date = source["date"];
	        this.minutes = source["minutes"];
	        this.coef = source["coef"];
	        this.motif = source["motif"];
	        this.mission = source["mission"];
	    }
	}
	export class InfoJour {
	    type: string;
	    nom: string;
	    corrige: boolean;
	    hebdo: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InfoJour(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.nom = source["nom"];
	        this.corrige = source["corrige"];
	        this.hebdo = source["hebdo"];
	    }
	}
	
	export class Manque {
	    agent: number;
	    act: number;
	    etab: number;
	    sect: number[];
	    d: number;
	    f: number;
	    couvert: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Manque(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.act = source["act"];
	        this.etab = source["etab"];
	        this.sect = source["sect"];
	        this.d = source["d"];
	        this.f = source["f"];
	        this.couvert = source["couvert"];
	    }
	}
	export class Note {
	    id: number;
	    date: string;
	    texte: string;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.date = source["date"];
	        this.texte = source["texte"];
	    }
	}
	export class Mission {
	    id: number;
	    annee: string;
	    numero: number;
	    etab: number;
	    titre: string;
	    detail: string;
	    debut: string;
	    echeance: string;
	    frequence: string;
	    temps: string;
	    libre: string;
	    h1: number;
	    h2: number;
	    rattrapage: boolean;
	    coef: number;
	    etat: string;
	    signataire: number;
	    agents: number[];
	    notes: Note[];
	
	    static createFrom(source: any = {}) {
	        return new Mission(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.etab = source["etab"];
	        this.titre = source["titre"];
	        this.detail = source["detail"];
	        this.debut = source["debut"];
	        this.echeance = source["echeance"];
	        this.frequence = source["frequence"];
	        this.temps = source["temps"];
	        this.libre = source["libre"];
	        this.h1 = source["h1"];
	        this.h2 = source["h2"];
	        this.rattrapage = source["rattrapage"];
	        this.coef = source["coef"];
	        this.etat = source["etat"];
	        this.signataire = source["signataire"];
	        this.agents = source["agents"];
	        this.notes = this.convertValues(source["notes"], Note);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Pause {
	    minutes: number;
	    seuil: number;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Pause(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.minutes = source["minutes"];
	        this.seuil = source["seuil"];
	        this.active = source["active"];
	    }
	}
	export class Plage {
	    d: number;
	    f: number;
	    act: number;
	    etab: number;
	    sect: number[];
	    poste: string;
	
	    static createFrom(source: any = {}) {
	        return new Plage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.d = source["d"];
	        this.f = source["f"];
	        this.act = source["act"];
	        this.etab = source["etab"];
	        this.sect = source["sect"];
	        this.poste = source["poste"];
	    }
	}
	export class Secteur {
	    id: number;
	    etab: number;
	    code: string;
	    nom: string;
	    salles: number[];
	    actif: boolean;
	    annee: string;
	
	    static createFrom(source: any = {}) {
	        return new Secteur(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.etab = source["etab"];
	        this.code = source["code"];
	        this.nom = source["nom"];
	        this.salles = source["salles"];
	        this.actif = source["actif"];
	        this.annee = source["annee"];
	    }
	}
	export class TypeAgent {
	    id: number;
	    nom: string;
	    contrat: boolean;
	    etab: number;
	    archive: boolean;
	    minutes: number;
	    parSem: boolean;
	    nbAgents: number;
	
	    static createFrom(source: any = {}) {
	        return new TypeAgent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.contrat = source["contrat"];
	        this.etab = source["etab"];
	        this.archive = source["archive"];
	        this.minutes = source["minutes"];
	        this.parSem = source["parSem"];
	        this.nbAgents = source["nbAgents"];
	    }
	}
	export class Vacances {
	    id: number;
	    etab: number;
	    nom: string;
	    debut: string;
	    fin: string;
	    manuel: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Vacances(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.etab = source["etab"];
	        this.nom = source["nom"];
	        this.debut = source["debut"];
	        this.fin = source["fin"];
	        this.manuel = source["manuel"];
	    }
	}

}

export namespace pdf {
	
	export class OptionsRH {
	    du: string;
	    au: string;
	    agents: number[];
	    horaires: boolean;
	    absences: boolean;
	    missions: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OptionsRH(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.du = source["du"];
	        this.au = source["au"];
	        this.agents = source["agents"];
	        this.horaires = source["horaires"];
	        this.absences = source["absences"];
	        this.missions = source["missions"];
	    }
	}

}

