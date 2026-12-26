<script lang="ts">
  import Badge from './Badge.svelte'
  import { H } from '../lib/outils'
  let { m }: { m: number } = $props()
</script>

{#if m === 0}<Badge t="À jour" k="success" i="check" />{:else if m < 0}<Badge t={'Doit ' + H(-m)} />{:else}<Badge t={'On lui doit ' + H(m)} k="info" />{/if}
