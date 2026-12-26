<script lang="ts">
  // La semaine type, ou une journée de permanence. On clique sur une plage pour
  // la modifier, on tire dans le vide pour en créer une.
  import Icone from './Icone.svelte'
  import { E, couleur } from '../lib/etat.svelte'
  import { activite, bulle, classe, comptee, libelle, type Plage } from '../lib/journee'
  import { Cap, H, JOURS, T } from '../lib/outils'

  type P = { agent: number; jours: Plage[][]; perm?: boolean; we?: boolean; lecture?: boolean; onplage: (j: number, i: number) => void; oncreer: (j: number, d: number, f: number) => void }
  let { agent, jours, perm = false, we = false, lecture = false, onplage, oncreer }: P = $props()

  const etab = $derived(E.ctx.etabs.find((e) => e.id === E.agents.get(agent)?.etab))
  const ouverts = $derived((etab?.jours ?? []).filter((o) => o.ouvert))
  const bas = $derived(Math.min(...ouverts.map((o) => o.min), 720)), haut = $derived(Math.max(...ouverts.map((o) => o.max), 720))
  const horaire = (j: number) => (perm ? { ouvert: true, min: bas, max: haut } : (etab?.jours[j] ?? { ouvert: true, min: bas, max: haut }))
  const montres = $derived(perm ? [0] : [0, 1, 2, 3, 4, 5, 6].filter((j) => j < 5 || we || jours[j].length || etab?.jours[j]?.ouvert || jours[j - 1]?.some((p) => p.f > 1440)))
  const toutes = $derived(montres.flatMap((j) => jours[j]))
  const nuit = $derived(toutes.some((p) => p.f > 1440))
  const d0 = $derived(nuit ? 0 : Math.max(0, Math.floor(Math.min(bas, ...toutes.map((p) => p.d)) / 60) * 60))
  const d1 = $derived(nuit ? 1440 : Math.min(1440, Math.ceil(Math.max(haut, ...toutes.map((p) => p.f)) / 60) * 60))
  const h = $derived(d1 - d0 > 1000 ? 34 : 46)
  const y = (m: number) => ((m - d0) / 60) * h
  const total = (l: Plage[]) => l.filter(comptee).reduce((s, p) => s + p.f - p.d, 0)
  const secteurs = (p: Plage) => p.sect.map((s) => E.secteurs.get(s)).filter((s) => !!s).map((s) => (s.code.length > 2 ? s.nom : 'Secteur ' + s.code)).join(' + ')

  let trait = $state<{ j: number; a: number; b: number } | null>(null)
  const heure = (e: PointerEvent, c: HTMLElement) => Math.min(d1, Math.max(d0, d0 + Math.round((((e.clientY - c.getBoundingClientRect().top) / h) * 60) / 5) * 5))
  function debut(e: PointerEvent, j: number) {
    const c = e.currentTarget as HTMLElement
    if (lecture || e.button || e.target !== c) return
    const m = heure(e, c)
    trait = { j, a: m, b: m }
    c.setPointerCapture(e.pointerId)
  }
  function fin() {
    if (!trait) return
    const { j, a, b } = trait
    trait = null
    let d = Math.min(a, b), f = Math.max(a, b)
    if (f - d < 10) { d = Math.floor(d / 15) * 15; f = d + 60 }
    // Ne pas déborder sur les plages voisines.
    d = Math.max(d, ...jours[j].filter((p) => p.d <= d).map((p) => p.f))
    f = Math.min(f, 1440, ...jours[j].filter((p) => p.d >= d).map((p) => p.d))
    if (f - d >= 5) oncreer(j, d, f)
  }
</script>

<div class="wk" style="--n:{montres.length};--h:{h}px">
  <div class="dh"></div>
  {#each montres as j (j)}<div class="dh">{perm ? 'Une journée de permanence' : Cap(JOURS[j])}<span>{H(total(jours[j]))}</span></div>{/each}
  <div class="hh" style="height:{y(d1)}px">{#each { length: (d1 - d0) / 60 - 1 } as _, i (i)}<span style="top:{y(d0 + (i + 1) * 60)}px">{d0 / 60 + i + 1} h</span>{/each}</div>
  {#each montres as j (j)}
    {@const o = horaire(j)}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="col" data-col={j} style="height:{y(d1)}px;{lecture ? 'cursor:default' : ''};background-position:0 {-((d0 % 60) / 60) * h}px" onpointerdown={(e) => debut(e, j)} onpointermove={(e) => { if (trait) trait.b = heure(e, e.currentTarget) }} onpointerup={fin} onpointercancel={() => (trait = null)}>
      {#if !o.ouvert}<div class="hors" style="top:0;bottom:0"></div>
      {:else}
        {#if o.min > d0}<div class="hors" style="top:0;height:{y(o.min)}px"></div>{/if}
        {#if o.max < d1}<div class="hors" style="top:{y(o.max)}px;bottom:0"></div>{/if}
      {/if}
      {#if !perm}
        {#each (jours[(j + 6) % 7] ?? []).filter((p) => p.f > 1440) as p, i (i)}
          <div class="bk suite mini {classe(p, agent)}" style="--c:{couleur(agent)};top:0;height:{y(p.f - 1440) - 2}px" data-tip={bulle(p, agent)}><span>Fin de la nuit, {T(p.f)}</span></div>
        {/each}
      {/if}
      {#each jours[j] as p, i (i)}
        {@const t = y(Math.min(p.f, 1440)) - y(p.d)}
        <button type="button" class="bk {classe(p, agent)}" class:mini={t < 34} style="--c:{couleur(agent)};top:{y(p.d)}px;height:{t - 2}px" data-tip={bulle(p, agent)} onclick={() => { if (!lecture) onplage(j, i) }}>
          {#if t < 34}<b>{libelle(p, agent)}</b><span>{H(p.f - p.d)}</span>
          {:else}<b><Icone n={activite(p)?.icone ?? ''} />{activite(p)?.genre || !p.sect.length ? libelle(p, agent) : activite(p)?.court}</b><span>{T(p.d)} à {T(p.f)}{#if t > 62 && secteurs(p)}<br />{secteurs(p)}{/if}{#if t > 80 && p.poste}<br />{p.poste}{/if}</span>{/if}
        </button>
      {/each}
      {#if trait?.j === j}
        {@const a = Math.min(trait.a, trait.b)}{@const b = Math.max(trait.a, trait.b)}
        <div class="bk gh" style="top:{y(a)}px;height:{y(b) - y(a)}px"><b>{T(a)} à {T(b)}</b></div>
      {/if}
    </div>
  {/each}
</div>
