<script lang="ts">
  // Bulle d'information des éléments qui portent data-tip.
  let t = $state(''), x = $state(0), y = $state(0), l = $state(0), h = $state(0)
  function suivre(e: MouseEvent) {
    t = e.buttons ? '' : ((e.target as Element)?.closest?.<HTMLElement>('[data-tip]')?.dataset.tip ?? '')
    x = Math.min(e.clientX + 14, innerWidth - l - 8)
    y = Math.min(e.clientY + 16, innerHeight - h - 8)
  }
</script>

<svelte:document onmousemove={suivre} onmousedown={() => (t = '')} onmouseleave={() => (t = '')} onkeydown={() => (t = '')} />
{#if t}<div class="tip" role="tooltip" bind:offsetWidth={l} bind:offsetHeight={h} style="left:{x}px;top:{y}px">{t}</div>{/if}
