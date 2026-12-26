<script lang="ts">
  import { E, nom } from '../lib/etat.svelte'
  let { valeur = $bindable(), l = '', id = undefined, tous = false, onchange }: { valeur: number; l?: string; id?: string; tous?: boolean; onchange?: () => void } = $props()
  // L'agent déjà choisi reste proposé même s'il n'est plus dans l'équipe.
  const agents = $derived(tous ? E.ctx.agents : E.ctx.agents.filter((a) => a.id === valeur || E.equipe.includes(a)))
</script>

{#snippet champ()}
  <select {id} bind:value={valeur} {onchange} aria-label={l ? undefined : 'Agent'} style={l ? '' : 'width:230px'}>
    {#if !valeur}<option value={0} disabled>Choisir…</option>{/if}
    {#each agents as a (a.id)}<option value={a.id}>{nom(a)}{a.archive ? ' (archivé)' : ''}</option>{/each}
  </select>
{/snippet}
{#if l}<label class="f"><span>{l}</span>{@render champ()}</label>{:else}{@render champ()}{/if}
