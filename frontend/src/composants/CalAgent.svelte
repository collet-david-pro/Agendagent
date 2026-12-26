<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Annee from './Annee.svelte'
  import Badge from './Badge.svelte'
  import { E, api, couleur, ouvrir, suivre } from '../lib/etat.svelte'
  import { H, Hc, nb } from '../lib/outils'
  let { agent }: { agent: number } = $props()
  let c = $state.raw<app.CalendrierAgent | null>(null)
  suivre(() => api.CalendrierAgent(agent, E.ctx.an.debut), (v) => (c = v))
  const jours = $derived(new Map((c?.jours ?? []).map((j) => [j.x, j])))
  function etat(j: app.JourAgent): [string, string, string] {
    if (j.absence) return ['k-a', j.perdues >= j.minutes ? 'abs.' : Hc(j.minutes - j.perdues), `Absence : ${j.absence}${j.perdues < j.minutes ? `, ${H(j.perdues)}` : ''}`]
    if (j.minutes) return [j.permanence ? 'k-p' : 'k-w', Hc(j.minutes), (j.permanence ? 'Permanence, ' : 'Travaille, ') + H(j.minutes)]
    if (!j.enPoste) return ['k-n hp', '', 'Pas en poste']
    if (j.info.type === 'ferie') return ['k-f', 'férié', 'Férié : ' + j.info.nom]
    return ['k-n', '', j.info.type === 'permanence' ? 'Permanence, ne vient pas' : j.info.nom ? j.info.nom : 'Ne travaille pas']
  }
  function cellule(x: string) {
    const j = jours.get(x)
    if (!j) return
    const [k, t, tip] = etat(j)
    return { k: k + (j.modifie ? ' k-m' : ''), t, tip: tip + (j.modifie ? '\nHoraires modifiés ce jour-là' : '') }
  }
  function clic(x: string) {
    const j = jours.get(x)!
    if (j.enPoste) ouvrir('jourAgent', { agent, x, modifie: j.modifie, info: etat(j)[2] })
  }
</script>

{#if c}
  <section class="card" style="--k:{couleur(agent)}">
    <div class="ch" style="flex-wrap:wrap"><h2>{nb(c.bilan.jours + c.bilan.permanences, 'jour travaillé', 'jours travaillés')}, dont {nb(c.bilan.permanences, 'permanence')}</h2><Badge t={H(c.bilan.prevu)} k="primary" /><span class="sp"></span>
      <div class="lg"><span><u class="k-w"></u>Travaille</span><span><u class="k-p"></u>Permanence</span><span><u class="k-n" style="border:1px solid var(--bd)"></u>Ne travaille pas</span><span><u class="k-f"></u>Férié</span><span><u class="k-a"></u>Absence</span></div></div>
    <div class="cb"><Annee {cellule} onjour={clic} /><p class="hint">{E.lecture ? '' : "Cliquez sur un jour pour en changer les horaires, sans toucher à la semaine type. "}Un coin de couleur signale un jour modifié.</p></div>
  </section>
{/if}
