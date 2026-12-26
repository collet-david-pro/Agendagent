<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icone from './Icone.svelte'
  let { k = 'info', i = '', children }: { k?: 'info' | 'warning' | 'danger' | 'success'; i?: string; children: Snippet } = $props()
</script>

<div class="al {k}"><Icone n={i || (k === 'info' ? 'info' : k === 'success' ? 'check' : 'triangle-alert')} /><div style="min-width:0">{@render children()}</div></div>
