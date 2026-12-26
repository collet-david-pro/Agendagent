<script lang="ts">
  // Saisie d'une durée en heures et minutes ; valeur est en minutes.
  let { l = '', valeur = $bindable(), max = 9999, onchange, aide = '' }: { l?: string; valeur: number; max?: number; onchange?: () => void; aide?: string } = $props()
  const h = $derived(Math.floor(valeur / 60)), m = $derived(valeur % 60)
  const lire = (s: string, haut: number) => Math.min(haut, Math.max(0, Math.round(+s || 0)))
</script>

<div>
  {#if l}<p class="fw sm" style="margin-bottom:5px">{l}</p>{/if}
  <div class="row nowrap" style="gap:6px">
    <input type="number" min="0" {max} style="width:86px" value={h} aria-label={(l || 'Durée') + ', heures'} {onchange} oninput={(e) => (valeur = lire(e.currentTarget.value, max) * 60 + m)} /><span class="mu">h</span>
    <input type="number" min="0" max="59" step="5" style="width:66px" value={m} aria-label={(l || 'Durée') + ', minutes'} {onchange} oninput={(e) => (valeur = h * 60 + lire(e.currentTarget.value, 59))} /><span class="mu">min</span>
  </div>
  {#if aide}<p class="hint">{aide}</p>{/if}
</div>
