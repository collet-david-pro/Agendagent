<script lang="ts">
  import type { Snippet } from 'svelte'
  let { titre, sous = '', children }: { titre: string; sous?: string; children?: Snippet } = $props()
</script>

<div class="ph">
  <div><h1>{titre}</h1>{#if sous}<p class="sub">{sous}</p>{/if}</div>
  <div class="row">{@render children?.()}</div>
</div>
