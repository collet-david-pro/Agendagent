import type { app } from './wailsjs/go/models'
export const ETATS = [['faire', 'À faire'], ['cours', 'En cours'], ['fait', 'Réalisée'], ['annul', 'Annulée']] as const
const TONS: Record<string, string> = { faire: 'neutral', cours: 'info', fait: 'success', annul: 'neutral' }
/** Texte et couleur de l'état d'une mission. */
export const etatMission = (m: app.Mission) => (m.retard ? { t: 'En retard', k: 'danger', i: 'triangle-alert' } : { t: ETATS.find((e) => e[0] === m.etat)?.[1] ?? '', k: TONS[m.etat], i: '' })
