<script lang="ts">
  // Une année entière : un mois par colonne, un jour par ligne.
  import { E } from '../lib/etat.svelte'
  import { Cap, MOIS, jourSemaine, long, plusJours } from '../lib/outils'

  type Case = { k: string; t: string; tip: string }
  let { cellule, onjour, choisis = [] }: { cellule: (x: string) => Case | undefined; onjour?: (x: string) => void; choisis?: string[] } = $props()

  const an = $derived(E.ctx.an)
  const mois = $derived.by(() => {
    const r: string[] = []
    for (let x = an.debut.slice(0, 7); x <= an.fin.slice(0, 7); x = plusJours(x + '-28', 7).slice(0, 7)) r.push(x)
    return r
  })
  const cases = $derived(Array.from({ length: 31 }, (_, j) => mois.map((m) => {
    const x = `${m}-${String(j + 1).padStart(2, '0')}`
    if (j > 27 && plusJours(m + '-01', j).slice(0, 7) !== m) return null
    return x < an.debut || x > an.fin ? null : { x, c: cellule(x) }
  })))
  const L = 'LMMJVSD'
</script>

<table class="ca">
  <thead><tr>{#each mois as m (m)}<th>{MOIS[+m.slice(5) - 1]} {m.slice(2, 4)}</th>{/each}</tr></thead>
  <tbody>
    {#each cases as ligne, j (j)}
      <tr>
        {#each ligne as d, i (i)}
          {#if d?.c}
            <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
            <td class={d.c.k} class:today={d.x === E.ctx.jour} class:sel={choisis.includes(d.x)} style={onjour ? '' : 'cursor:default'} data-jour={d.x} data-tip={Cap(long(d.x)) + '\n' + d.c.tip} onclick={() => onjour?.(d.x)}><i>{L[jourSemaine(d.x)]} {j + 1}</i><em>{d.c.t}</em></td>
          {:else}<td class="v"></td>{/if}
        {/each}
      </tr>
    {/each}
  </tbody>
</table>
