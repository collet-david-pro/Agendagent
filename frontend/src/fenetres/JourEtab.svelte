<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Modale from '../composants/Modale.svelte'
  import Point from '../composants/Point.svelte'
  import { E, api, nom } from '../lib/etat.svelte'
  import { Cap, long, nb } from '../lib/outils'

  let { etab, jours, apres }: { etab: number; jours: app.JourEtab[]; apres?: () => void } = $props()
  // svelte-ignore state_referenced_locally
  const un = jours[0]
  // svelte-ignore state_referenced_locally
  const seul = jours.length === 1
  const feries = $derived(jours.filter((j) => j.ferie))
  const corrige = $derived(jours.some((j) => j.info.corrige))
  // Une série de jours sert presque toujours à poser des permanences.
  let genre = $state(seul ? (un.info.type === 'ferie' ? 'ferme' : un.info.type) : 'permanence')
  let qui = $state([...un.viennent])
</script>

<Modale titre={seul ? Cap(long(un.x)) : nb(jours.length, 'jour choisi', 'jours choisis')} ok="Enregistrer" faire={() => api.SauverJours(etab, jours.map((j) => j.x), genre, genre === 'permanence' ? qui : [])} bien={seul ? `${Cap(long(un.x))} : modifié` : `${jours.length} jours modifiés`} {apres}>
  {#if feries.length}<Alerte>{seul ? `Jour férié : ${un.ferie}. Il` : `${nb(feries.length, 'jour férié', 'jours fériés')} dans la sélection. Un jour férié`} ne compte pas, sauf si vous le forcez en journée classique ou en permanence.</Alerte>{/if}
  <fieldset>
    <legend>Type de journée</legend>
    <div class="row" style="gap:20px">
      <label class="ck"><input type="radio" name="tj" value="ouvert" bind:group={genre} />Journée classique</label>
      <label class="ck"><input type="radio" name="tj" value="permanence" bind:group={genre} />Permanence</label>
      <label class="ck"><input type="radio" name="tj" value="ferme" bind:group={genre} />{seul && un.ferie ? 'Férié, non travaillé' : 'Fermé'}</label>
      {#if corrige}<label class="ck"><input type="radio" name="tj" value="" bind:group={genre} />Comme le calendrier</label>{/if}
    </div>
  </fieldset>
  {#if genre === 'permanence'}
    <fieldset>
      <legend>Qui vient {seul ? 'ce jour-là' : 'ces jours-là'} ?</legend>
      <div class="coches d">{#each E.equipe as a (a.id)}<label class="ck"><input type="checkbox" value={a.id} bind:group={qui} /><Point id={a.id} />{nom(a)}</label>{/each}</div>
      <div class="row" style="margin-top:10px"><button type="button" class="btn b2 s" onclick={() => (qui = E.equipe.map((a) => a.id))}>Tous</button><button type="button" class="btn b2 s" onclick={() => (qui = [])}>Personne</button></div>
      {#if !seul}<p class="hint">Les mêmes agents viendront chacun de ces jours.</p>{/if}
    </fieldset>
  {/if}
</Modale>
