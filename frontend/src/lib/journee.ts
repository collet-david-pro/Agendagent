// Lecture d'une journée : qui est là, à quelle heure, et pour faire quoi.
import type { app, metier } from './wailsjs/go/models'
import { E, nomAgent } from './etat.svelte'
import { H, T } from './outils'

export type Plage = metier.Plage

export const activite = (p: Plage) => E.activites.get(p.act)
export const comptee = (p: Plage) => activite(p)?.comptee ?? true
/** L'établissement d'une plage : le sien, ou celui de l'agent. */
export const etabDe = (p: Plage, agent: number) => p.etab || E.agents.get(agent)?.etab || 0
/** Plage passée hors de l'établissement affiché. */
export const ailleurs = (p: Plage, agent: number) => activite(p)?.genre === 'exterieur' || (E.etab !== 0 && etabDe(p, agent) !== E.etab)
export const classe = (p: Plage, agent: number) => { const g = activite(p)?.genre; return g === 'repas' ? 'repas' : ailleurs(p, agent) ? 'ext' : g === 'restauration' ? 'restauration' : '' }
const codes = (p: Plage) => p.sect.map((s) => E.secteurs.get(s)?.code).filter(Boolean)
export const nomEtab = (id: number) => E.ctx.etabs.find((e) => e.id === id)?.nom ?? ''

/** « Entretien A + B » */
export function libelle(p: Plage, agent: number) {
  if (activite(p)?.genre !== 'exterieur' && ailleurs(p, agent)) return nomEtab(etabDe(p, agent))
  const c = codes(p)
  return (activite(p)?.court ?? '') + (c.length && !activite(p)?.genre ? ' ' + c.join(' + ') : '')
}
export function bulle(p: Plage, agent: number) {
  const l = [nomAgent(agent), `${T(p.d)} à ${T(p.f)} (${H(p.f - p.d)})`, activite(p)?.nom ?? '']
  if (p.poste) l.push('Poste : ' + p.poste)
  if (E.plusieurs && activite(p)?.genre !== 'exterieur') l.push(nomEtab(etabDe(p, agent)))
  for (const s of p.sect) { const x = E.secteurs.get(s); if (x) l.push(`${x.code} : ${x.nom}`) }
  return l.join('\n')
}

export const absenceA = (l: app.Ligne, d: number, f = d + 1) => l.absences.find((b) => b.d < f && b.f > d)
export type Presence = { l: app.Ligne; p?: Plage; absent: boolean }
/** Où en est chaque agent à une heure donnée. */
export const presences = (j: app.Journee, h: number): Presence[] => j.lignes.map((l) => {
  const p = l.plages.find((p) => h >= p.d && h < p.f)
  return { l, p, absent: !!p && !!absenceA(l, h) }
})
export const auTravail = (o: Presence) => !!o.p && !o.absent && comptee(o.p) && !ailleurs(o.p, o.l.agent)

export const nomJournee = (i: metier.InfoJour) =>
  ({ ouvert: 'journée classique', permanence: 'permanence', ferme: 'établissement fermé' + (i.nom ? ` (${i.nom})` : ''), ferie: 'jour férié' + (i.nom ? ` : ${i.nom}` : '') })[i.type] ?? ''
