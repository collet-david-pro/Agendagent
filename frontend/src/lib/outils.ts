// Écriture des dates et des heures. Une date est un texte AAAA-MM-JJ, une heure
// un nombre de minutes depuis minuit (plus de 1440 : le lendemain).

export const JOURS = ['lundi', 'mardi', 'mercredi', 'jeudi', 'vendredi', 'samedi', 'dimanche']
export const MOIS = ['janvier', 'février', 'mars', 'avril', 'mai', 'juin', 'juillet', 'août', 'septembre', 'octobre', 'novembre', 'décembre']

/** « 07:30 » */
export const T = (m: number) => {
  m = ((m % 1440) + 1440) % 1440
  return String(Math.floor(m / 60)).padStart(2, '0') + ':' + String(m % 60).padStart(2, '0')
}
/** « 07:30 » en minutes, ou null si le champ est vide. */
export const M = (s: string) => {
  const r = /^(\d\d?):(\d\d)/.exec(s)
  return r ? +r[1] * 60 + +r[2] : null
}
/** « 1 607 h », « 8 h 30 » ou « 45 min » */
export const H = (m: number) => {
  const n = Math.abs(Math.round(m)), h = Math.floor(n / 60), r = n % 60
  const g = String(h).replace(/\B(?=(\d{3})+$)/g, '\u00a0')
  return (m < 0 ? '−' : '') + (h || !r ? g + '\u00a0h' : '') + (r ? (h ? '\u00a0' + String(r).padStart(2, '0') : r + '\u00a0min') : '')
}
/** Durée courte pour une case de calendrier : « 7h30 » */
export const Hc = (m: number) => H(m).replace(/\u00a0/g, '').replace('min', "'")
// Coefficients de rattrapage, en centièmes. Mêmes bornes et même arrondi que le moteur.
export const coefTexte = (c: number) => String(c / 100).replace('.', ',')
export const lireCoef = (s: string) => { const t = s.trim().replace(',', '.'), c = /^\d+(\.\d{1,2})?$/.test(t) ? Math.round(+t * 100) : -1; return c >= 10 && c <= 500 ? c : -1 }
export const majorer = (m: number, coef: number) => Math.round((m * coef) / 100)
export const signe = (m: number) => (m > 0 ? '+' : '') + H(m)

const D = (s: string) => new Date(s + 'T00:00:00Z')
const iso = (d: Date) => d.toISOString().slice(0, 10)
export const plusJours = (s: string, n: number) => { const d = D(s); d.setUTCDate(d.getUTCDate() + n); return iso(d) }
/** Lundi : 0. */
export const jourSemaine = (s: string) => (D(s).getUTCDay() + 6) % 7
export const ecart = (a: string, b: string) => Math.round((+D(b) - +D(a)) / 864e5)
const quantieme = (d: Date) => (d.getUTCDate() === 1 ? '1er' : String(d.getUTCDate()))
/** « jeudi 14 janvier 2027 » */
export const long = (s: string) => JOURS[jourSemaine(s)] + ' ' + moyen(s)
/** « 14 janvier 2027 » */
export const moyen = (s: string) => { const d = D(s); return `${quantieme(d)} ${MOIS[d.getUTCMonth()]} ${d.getUTCFullYear()}` }
/** « 14/01/2027 » */
export const court = (s: string) => (s ? `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}` : '')
/** « 1er juin » à partir de « 06-01 » */
export const jourMois = (s: string) => moyen('2027-' + s).slice(0, -5)
export const Cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : '')

/** « 1 agent », « 3 agents » */
export const nb = (n: number, un: string, des = un + 's') => `${n} ${n < 2 ? un : des}`
/** Compare sans accents ni majuscules. */
export const simple = (s: string) => s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '')
export const liste = (l: string[]) => (l.length < 2 ? l.join('') : l.slice(0, -1).join(', ') + ' et ' + l[l.length - 1])
