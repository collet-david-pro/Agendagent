<script lang="ts">
  import type { metier } from '../lib/wailsjs/go/models'
  import { H, signe } from '../lib/outils'
  let { b, grande = false }: { b: metier.Bilan; grande?: boolean } = $props()
  const p = (n: number) => (b.du ? Math.min(100, (n / b.du) * 100) : 0)
</script>

<div class="bar" style={grande ? 'height:12px;border-radius:6px' : ''} data-tip={`Déjà passé : ${H(b.fait)}\nPrévu sur l'année : ${H(b.prevu)}\nÀ faire : ${H(b.du)}`}><i class="p" style="width:{p(b.prevu)}%"></i><i style="width:{p(b.fait)}%"></i></div>
{#if !grande}<p class="xs mu" style="margin-top:4px">{H(b.prevu)} prévues, <span style={Math.abs(b.prevu - b.du) > 600 ? 'color:var(--wa);font-weight:500' : ''}>{signe(b.prevu - b.du)}</span></p>{/if}
