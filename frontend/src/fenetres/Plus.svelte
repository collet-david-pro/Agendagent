<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Duree from '../composants/Duree.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer, nomAgent, suivre } from '../lib/etat.svelte'
  import { H } from '../lib/outils'

  let { plus, agent = 0 }: { plus?: metier.HeuresPlus; agent?: number } = $props()
  // svelte-ignore state_referenced_locally
  let p = $state(plus ? { ...plus } : { id: 0, agent, date: E.ctx.ref, minutes: 120, motif: 'Rattrapage', mission: 0 })
  // svelte-ignore state_referenced_locally
  const avant = plus?.minutes ?? 0
  let a = $state.raw<app.Absences | null>(null)
  suivre(() => api.Absences(E.ctx.an.debut, 0), (v) => (a = v))
  const solde = $derived.by(() => { const c = a?.compteurs.find((c) => c.agent === p.agent); return c ? c.solde + c.avenir : null })
  const dit = (c: number) => (c ? (c < 0 ? 'doit ' : 'on lui doit ') + H(Math.abs(c)) : 'à jour')
  async function supprimer() {
    if (await demander('Supprimer ces heures', `${H(avant)} seront retirées du compteur de ${nomAgent(p.agent)}.`, 'Supprimer') && (await agir(() => api.SupprimerPlus(p.id), 'Heures supprimées'))) fermer()
  }
</script>

<Modale titre="Heures en plus ou rattrapage" ok="Enregistrer" bloque={!p.agent || !p.minutes || !p.date} faire={() => api.SauverPlus(metier.HeuresPlus.createFrom(p))} bien={`${H(p.minutes)} au compteur de ${nomAgent(p.agent)}`} gauche={plus ? retirer : undefined}>
  <ChoixAgent l="Agent" bind:valeur={p.agent} />
  <div class="deux">
    <label class="f"><span>Le</span><input type="date" bind:value={p.date} /></label>
    <Duree l="Durée" bind:valeur={p.minutes} max={24} />
  </div>
  <label class="f"><span>Motif</span><input bind:value={p.motif} /></label>
  {#if solde !== null}<Alerte>Son compteur passera de « {dit(solde)} » à « {dit(solde + p.minutes - avant)} ».</Alerte>{/if}
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
