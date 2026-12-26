<script lang="ts">
  import { metier } from '../../lib/wailsjs/go/models'
  import Alerte from '../../composants/Alerte.svelte'
  import Badge from '../../composants/Badge.svelte'
  import Duree from '../../composants/Duree.svelte'
  import Icone from '../../composants/Icone.svelte'
  import { E, agir, api, ouvrir } from '../../lib/etat.svelte'
  // svelte-ignore state_referenced_locally
  let p = $state({ ...E.ctx.pause }), vues = $state(false)
  const change = $derived(p.minutes !== E.ctx.pause.minutes || p.seuil !== E.ctx.pause.seuil || p.active !== E.ctx.pause.active)
  const retirees = $derived(E.ctx.activites.filter((a) => a.archivee))
</script>

<div class="g g2 ab">
  <section class="card"><div class="ch"><h2>Activités</h2><span class="sp"></span><button class="btn b2 s" onclick={() => ouvrir('activite')}><Icone n="plus" />Ajouter une activité</button></div>
    {#each E.ctx.activites.filter((a) => !a.archivee || vues) as a (a.id)}
      <div class="li" style={a.archivee ? 'opacity:.6' : ''}><span class="rd neutral"><Icone n={a.icone} /></span><div class="t"><b>{a.nom}</b>{#if !a.comptee}<span>Non comptée dans les heures</span>{/if}</div>{#if a.archivee}<Badge t="Retirée" /><button class="btn b2 s" onclick={() => agir(() => api.SauverActivite(metier.Activite.createFrom({ ...a, archivee: false })), 'Activité de nouveau proposée')}>Remettre</button>{:else}<button class="btn b3 s ic" aria-label="Modifier {a.nom}" onclick={() => ouvrir('activite', { a })}><Icone n="pencil" /></button>{/if}</div>
    {/each}
    {#if retirees.length && !vues}<div class="cb"><button class="btn b3 s" onclick={() => (vues = true)}>Voir les activités retirées ({retirees.length})</button></div>{/if}
  </section>
  <section class="card"><div class="ch"><h2>Pause obligatoire</h2></div><div class="cb g">
    <label class="ck"><input type="checkbox" bind:checked={p.active} />Pause payée, comptée dans les heures</label>
    {#if p.active}
      <div class="deux"><label class="f"><span>Durée (minutes)</span><input type="number" min="1" max="120" bind:value={p.minutes} /></label><Duree l="À partir de, dans la journée" bind:valeur={p.seuil} max={24} /></div>
      <Alerte>Mention sur l'emploi du temps : « {p.minutes} minutes de pause incluses ». Sans heure précise, et sans changer le total.</Alerte>
    {/if}
    <div><button class="btn b1" disabled={!change} onclick={() => agir(() => api.SauverPause(metier.Pause.createFrom(p)), 'Pause enregistrée')}>Enregistrer</button></div>
  </div></section>
</div>
