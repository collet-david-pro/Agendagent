<script lang="ts">
  import { couleur } from '../lib/etat.svelte'
  let { id }: { id: number } = $props()
</script>

<span class="dot" style="--c:{couleur(id)}"></span>
