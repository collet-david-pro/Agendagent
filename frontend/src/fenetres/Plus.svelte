<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Coef from '../composants/Coef.svelte'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Duree from '../composants/Duree.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer, nomAgent, suivre } from '../lib/etat.svelte'
  import { H, coefTexte, majorer } from '../lib/outils'

  let { plus, agent = 0 }: { plus?: metier.HeuresPlus; agent?: number } = $props()
  // svelte-ignore state_referenced_locally
  let p = $state(plus ? { ...plus } : { id: 0, agent, date: E.ctx.ref, minutes: 120, coef: 100, motif: 'Rattrapage', mission: 0 })
  // svelte-ignore state_referenced_locally
  const avant = plus ? majorer(plus.minutes, plus.coef) : 0
  const comptees = $derived(p.coef > 0 ? majorer(p.minutes, p.coef) : 0)
  let a = $state.raw<app.Absences | null>(null)
  suivre(() => api.Absences(E.ctx.an.debut, 0), (v) => (a = v))
  const solde = $derived.by(() => { const c = a?.compteurs.find((c) => c.agent === p.agent); return c ? c.solde + c.avenir : null })
  const dit = (c: number) => (c ? (c < 0 ? 'doit ' : 'on lui doit ') + H(Math.abs(c)) : 'à jour')
  async function supprimer() {
    if (await demander('Supprimer ces heures', `${H(avant)} seront retirées du compteur de ${nomAgent(p.agent)}.`, 'Supprimer') && (await agir(() => api.SupprimerPlus(p.id), 'Heures supprimées'))) fermer()
  }
</script>

<Modale titre="Heures en plus ou rattrapage" ok="Enregistrer" bloque={!p.agent || !p.minutes || p.coef < 0 || !p.date} faire={() => api.SauverPlus(metier.HeuresPlus.createFrom(p))} bien={`${H(comptees)} au compteur de ${nomAgent(p.agent)}`} gauche={plus ? retirer : undefined}>
  <ChoixAgent l="Agent" bind:valeur={p.agent} />
  <div class="deux">
    <label class="f"><span>Le</span><input type="date" bind:value={p.date} /></label>
    <Duree l="Durée" bind:valeur={p.minutes} max={24} />
  </div>
  <Coef bind:valeur={p.coef} />
  <label class="f"><span>Motif</span><input bind:value={p.motif} /></label>
  {#if solde !== null && p.coef > 0}<Alerte>{#if p.coef !== 100}{H(p.minutes)} × {coefTexte(p.coef)} = <b>{H(comptees)}</b> au compteur.<br />{/if}Son compteur passera de « {dit(solde)} » à « {dit(solde + comptees - (p.agent === plus?.agent ? avant : 0))} ».</Alerte>{/if}
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
