// État partagé de l'interface : quel écran, quelle année, quelles données.
import * as api from './wailsjs/go/app/App'
import { app } from './wailsjs/go/models'

export { api }

export type Fenetre = { nom: string; p: Record<string, any> }
export type Question = { titre: string; texte: string; oui: string; danger: boolean; repondre: (r: boolean) => void }
type Toast = { id: number; texte: string; erreur: boolean }

class Etat {
  etat = $state.raw<app.Etat | null>(null)
  ctx = $state.raw<app.Contexte>(null!) // chargé dès que les données sont ouvertes
  page = $state('bord')
  agent = $state(0)
  onglet = $state('resume')
  param = $state('etab')
  cal = $state('agent')
  annee = $state('') // vide : année en cours
  etab = $state(0) // 0 : tous
  jour = $state('') // planning ; vide : aujourd'hui
  fen = $state.raw<Fenetre | null>(null)
  question = $state.raw<Question | null>(null)
  apercu = $state.raw<{ a: app.Apercu; q: app.Demande | null } | null>(null)
  toasts = $state<Toast[]>([])
  version = $state.raw<app.NouvelleVersion | null>(null)
  sombre = $state(false)

  agents = $derived(new Map((this.ctx?.agents ?? []).map((a) => [a.id, a])))
  activites = $derived(new Map((this.ctx?.activites ?? []).map((a) => [a.id, a])))
  secteurs = $derived(new Map((this.ctx?.secteurs ?? []).map((s) => [s.id, s])))
  salles = $derived(new Map((this.ctx?.batiments ?? []).flatMap((b) => b.salles.map((s) => [s.id, s] as const))))
  /** Les agents de l'année affichée ; les archivés n'y sont que pour le passé. */
  equipe = $derived((this.ctx?.agents ?? []).filter((a) => a.dansAnnee && (!a.archive || this.ctx.an.etat === 'passee')))
  plusieurs = $derived((this.ctx?.etabs.length ?? 0) > 1)
  lecture = $derived(this.ctx?.lectureSeule ?? false)
}
export const E = new Etat()

// ---------- noms ----------

export const nom = (a?: { nom: string; prenom: string } | null) => (a ? `${a.prenom} ${a.nom}`.trim() : '')
export const nomAgent = (id: number) => nom(E.agents.get(id))
export const prenom = (id: number) => { const a = E.agents.get(id); return a?.prenom || a?.nom || '' }
export const couleur = (id: number) => E.agents.get(id)?.couleur ?? '#667085'
/** « le collège », « le lycée » ou « l'établissement » */
export const lieu = () => {
  const g = E.ctx.etabs.length === 1 ? E.ctx.etabs[0].genre.toLowerCase() : ''
  return g === 'collège' ? 'le collège' : g === 'lycée' ? 'le lycée' : "l'établissement"
}
export const auLieu = () => (lieu().startsWith('le ') ? 'au ' + lieu().slice(3) : 'à ' + lieu())
export const duLieu = () => (lieu().startsWith('le ') ? 'du ' + lieu().slice(3) : 'de ' + lieu())

// ---------- messages ----------

let suivant = 0
export function dire(texte: string, erreur = false) {
  const id = ++suivant
  E.toasts = [...E.toasts.slice(-2), { id, texte, erreur }]
  setTimeout(() => (E.toasts = E.toasts.filter((t) => t.id !== id)), erreur ? 8000 : 4000)
}
export function rate(e: unknown) {
  const t = typeof e === 'string' ? e : e instanceof Error ? e.message : String(e)
  dire(t[0].toUpperCase() + t.slice(1) + (/[.!?]$/.test(t) ? '' : '.'), true)
}
export const demander = (titre: string, texte: string, oui: string, danger = true) =>
  new Promise<boolean>((r) => (E.question = { titre, texte, oui, danger, repondre: (v) => { E.question = null; r(v) } }))

// ---------- données ----------

/** Recharge les données communes ; les écrans suivent d'eux-mêmes. */
export async function maj() {
  E.ctx = await api.Contexte(E.annee, E.etab)
  E.etab = E.ctx.etab
}

/** Fait une action, recharge, et dit ce qui s'est passé. Rend faux si elle a échoué. */
export async function agir(action: () => Promise<unknown>, bien = ''): Promise<boolean> {
  try {
    await action()
    await maj()
    if (bien) dire(bien)
    return true
  } catch (e) {
    rate(e)
    return false
  }
}

/** Charge des données pour un écran, et de nouveau après chaque changement. */
export function suivre<T>(lire: () => Promise<T>, poser: (v: T) => void) {
  $effect(() => {
    void E.ctx
    let vivant = true
    lire().then((v) => { if (vivant) poser(v) }, (e) => { if (vivant) rate(e) })
    return () => { vivant = false }
  })
}

// ---------- navigation ----------

/** « bord », « param:heures », « cal:etab » */
export function aller(ou: string) {
  const [page, sous] = ou.split(':')
  if (page === 'param' && sous) E.param = sous
  if (page === 'cal') E.cal = sous || E.cal
  E.page = page
  document.querySelector('.page')?.scrollTo(0, 0)
}
export function fiche(id: number, onglet = 'resume') {
  E.agent = id
  E.onglet = onglet
  aller('fiche')
}
export async function changerAnnee(debut: string) {
  E.annee = E.ctx.annees.find((a) => a.debut === debut)?.etat === 'courante' ? '' : debut
  try { await maj() } catch (e) { rate(e) }
}
export const ouvrir = (nom: string, p: Record<string, any> = {}) => (E.fen = { nom, p })
export const fermer = () => (E.fen = null)

/** Fabrique un PDF et le montre. */
export async function apercevoir(q: Partial<app.Demande>) {
  const d = app.Demande.createFrom({ annee: E.ctx.an.debut, etab: E.etab, a3: false, agents: [], lundi: '', mission: 0, signataire: 0, documents: false, rh: { du: '', au: '', agents: [], horaires: true, absences: true, missions: true }, ...q })
  try { E.apercu = { a: await api.Preparer(d), q: d } } catch (e) { rate(e) }
}
export async function voirDocument(id: number) {
  try { E.apercu = { a: await api.VoirDocument(id), q: null } } catch (e) { rate(e) }
}

// ---------- ouverture ----------

/** Suit l'état rendu par le moteur : données ouvertes ou verrouillées. */
export async function entrer(e: app.Etat) {
  E.fen = E.question = E.apercu = E.version = null
  if (e.phase !== 'ouvert') { E.etat = e; E.ctx = null!; return }
  E.page = 'bord'; E.onglet = 'resume'; E.annee = ''; E.etab = 0; E.jour = ''; E.agent = 0; E.param = 'etab'
  try { await maj() } catch (x) { rate(x); return }
  E.etat = e
  if (e.message) dire(e.message)
  // En arrière-plan et sans bruit : sans réseau, rien ne s'affiche.
  api.Synchroniser(false).then((m) => { if (m && E.ctx) void maj() }, () => {})
  api.ChercherVersion().then((v) => (E.version = v), () => {})
}
export async function verrouiller() {
  try { await entrer(await api.Verrouiller()) } catch (e) { rate(e) }
}

// ---------- apparence ----------

export function theme(sombre?: boolean) {
  const garde = localStorage.getItem('theme')
  E.sombre = sombre ?? (garde ? garde === 'sombre' : matchMedia('(prefers-color-scheme: dark)').matches)
  if (sombre !== undefined) localStorage.setItem('theme', sombre ? 'sombre' : 'clair')
  document.documentElement.classList.toggle('dark', E.sombre)
}
