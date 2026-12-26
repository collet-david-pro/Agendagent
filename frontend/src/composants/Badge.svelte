<script lang="ts">
  import Icone from './Icone.svelte'
  let { t, k = 'neutral', i = '' }: { t: string | number; k?: string; i?: string } = $props()
</script>

<span class="bdg {k}">{#if i}<Icone n={i} />{/if}{t}</span>
