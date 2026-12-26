<script lang="ts" generics="V extends string | number">
  let { options, valeur = $bindable(), onchange, nom }: { options: readonly (readonly [V, string])[]; valeur: V; onchange?: (v: V) => void; nom: string } = $props()
</script>

<div class="seg" role="group" aria-label={nom}>
  {#each options as [v, l] (v)}
    <button type="button" class:on={valeur === v} aria-pressed={valeur === v} onclick={() => { if (valeur !== v) { valeur = v; onchange?.(v) } }}>{l}</button>
  {/each}
</div>
