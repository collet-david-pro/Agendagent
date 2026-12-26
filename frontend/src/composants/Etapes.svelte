<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Badge from './Badge.svelte'
  import Icone from './Icone.svelte'
  let { l, vers }: { l: app.Etape[]; vers: (page: string) => void } = $props()
  const ETAT: Record<string, [string, string]> = { fait: ['Prêt', 'success'], partiel: ['En cours', 'primary'], afaire: ['À faire', 'neutral'] }
</script>

{#each l as e, i (e.titre)}
  <button class="li" onclick={() => vers(e.page)}><span class="rd {ETAT[e.etat][1]}">{#if e.etat === 'fait'}<Icone n="check" />{:else}{i + 1}{/if}</span><div class="t"><b>{e.titre}</b><span>{e.detail}</span></div><Badge t={ETAT[e.etat][0]} k={ETAT[e.etat][1]} /><Icone n="chevron-right" /></button>
{/each}
