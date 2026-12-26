<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Heure from '../composants/Heure.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer, nomAgent, suivre } from '../lib/etat.svelte'
  import { Cap, H } from '../lib/outils'

  // absence : modification ; sinon nouvelle saisie, agent et jour facultatifs.
  let { absence, agent = 0, jour = '' }: { absence?: metier.Absence; agent?: number; jour?: string } = $props()
  // svelte-ignore state_referenced_locally
  const x0 = jour || E.ctx.ref
  // svelte-ignore state_referenced_locally
  let b = $state(absence ? { ...absence } : { id: 0, agent, debut: x0, fin: x0, h1: -1, h2: -1, type: 'Congé', rattrapage: false })
  // svelte-ignore state_referenced_locally
  let partielle = $state((absence?.h1 ?? -1) >= 0)
  // svelte-ignore state_referenced_locally
  let h1 = $state(absence && absence.h1 >= 0 ? absence.h1 : 780), h2 = $state(absence && absence.h1 >= 0 ? absence.h2 : 900)
  let s = $state.raw<app.Simulation | null>(null)

  const recup = $derived(b.type === 'Récupération')
  const saisie = $derived(metier.Absence.createFrom({ ...b, h1: partielle ? h1 : -1, h2: partielle ? h2 : -1, rattrapage: recup || b.rattrapage }))
  suivre(async () => (saisie.agent ? api.SimulerAbsence(saisie) : null), (v) => (s = v))

  const dit = (c: number) => (c ? (c < 0 ? 'doit ' : 'on lui doit ') + H(Math.abs(c)) : 'à jour')
  async function supprimer() {
    if (await demander("Supprimer l'absence", `L'absence de ${nomAgent(b.agent)} sera effacée, et son compteur recalculé.`, 'Supprimer') && (await agir(() => api.SupprimerAbsence(b.id), 'Absence supprimée'))) fermer()
  }
</script>

<Modale titre={absence ? "Modifier l'absence" : 'Saisir une absence'} ok="Enregistrer l'absence" bloque={!b.agent || !!s?.erreur} faire={() => api.SauverAbsence(saisie)} bien={`Absence de ${nomAgent(b.agent)} enregistrée`} gauche={absence ? retirer : undefined}>
  <div class="deux">
    <ChoixAgent l="Agent" bind:valeur={b.agent} />
    <label class="f"><span>Type</span><select bind:value={b.type}>{#each E.ctx.typesAbsence as t (t)}<option>{t}</option>{/each}</select></label>
  </div>
  <div class="deux">
    <label class="f"><span>Du</span><input type="date" bind:value={b.debut} onchange={() => { if (b.fin < b.debut) b.fin = b.debut }} /></label>
    <label class="f"><span>Au</span><input type="date" bind:value={b.fin} min={b.debut} /></label>
  </div>
  <div>
    <div class="row" style="gap:20px">
      <label class="ck"><input type="radio" name="fj" value={false} bind:group={partielle} />Journée complète</label>
      <label class="ck"><input type="radio" name="fj" value={true} bind:group={partielle} />De telle heure à telle heure</label>
    </div>
    {#if partielle}<div class="deux" style="margin-top:12px"><Heure l="De" bind:valeur={h1} /><Heure l="À" bind:valeur={h2} /></div>{/if}
  </div>
  {#if recup}
    <p class="mu sm">Une récupération utilise les heures dues à l'agent : elle est toujours retirée de son compteur.</p>
  {:else}
    <fieldset>
      <legend>Rattrapage des heures</legend>
      <div class="deux" style="gap:10px">
        <label class="card ck" style="padding:12px 14px;box-shadow:none"><input type="radio" name="fr" value={false} bind:group={b.rattrapage} /><span>Sans rattrapage<br /><span class="mu xs">Absence autorisée, rien à rendre</span></span></label>
        <label class="card ck" style="padding:12px 14px;box-shadow:none"><input type="radio" name="fr" value={true} bind:group={b.rattrapage} /><span>Avec rattrapage<br /><span class="mu xs">S'ajoute à son compteur</span></span></label>
      </div>
    </fieldset>
  {/if}
  {#if s?.erreur}<Alerte k="warning">{Cap(s.erreur)}.</Alerte>
  {:else if s}
    <Alerte k={s.minutes ? 'info' : 'warning'}>
      {#if s.minutes}<b>{H(s.minutes)}</b> prévues à son emploi du temps.{:else}Aucune heure prévue sur cette période : l'absence ne compte pas.{/if}
      {#if s.minutes && saisie.rattrapage}<br />Son compteur passera de « {dit(s.avant)} » à « {dit(s.apres)} ».{/if}
      {#if s.manques.length}<br />Ne sera pas assuré : {s.manques.join(', ')}.{/if}
    </Alerte>
  {/if}
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
