<script lang="ts">
  import { M, T } from '../lib/outils'
  let { l = '', valeur = $bindable(), nom = '', onchange }: { l?: string; valeur: number; nom?: string; onchange?: () => void } = $props()
</script>

{#snippet champ()}
  <input type="time" step="300" value={T(valeur)} aria-label={l ? undefined : nom} {onchange}
    oninput={(e) => { const m = M(e.currentTarget.value); if (m !== null) valeur = m }} />
{/snippet}
{#if l}<label class="f"><span>{l}</span>{@render champ()}</label>{:else}{@render champ()}{/if}
