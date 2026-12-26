<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Icone from './Icone.svelte'
  import Point from './Point.svelte'
  import { E, couleur, fiche, nomAgent, prenom } from '../lib/etat.svelte'
  import { absenceA, activite, ailleurs, bulle, classe, libelle, type Plage } from '../lib/journee'
  import { T } from '../lib/outils'

  let { j, vue = 'agent', pub = false, h }: { j: app.Journee; vue?: string; pub?: boolean; h?: number } = $props()

  const lignes = $derived(j.lignes.filter((l) => l.plages.length))
  const toutes = $derived(lignes.flatMap((l) => l.plages))
  // De 6 h à 20 h, élargi si quelqu'un travaille en dehors.
  const f0 = $derived(Math.max(0, Math.min(360, ...toutes.map((p) => Math.floor(p.d / 120) * 120))))
  const f1 = $derived(Math.min(1440, Math.max(1200, ...toutes.map((p) => Math.ceil(p.f / 120) * 120))))
  const pc = (m: number) => ((Math.min(f1, Math.max(f0, m)) - f0) / (f1 - f0)) * 100
  const place = (d: number, f: number) => `left:${pc(d)}%;width:calc(${pc(f) - pc(d)}% - 2px)`
  const reperes = $derived(Array.from({ length: (f1 - f0) / 120 + 1 }, (_, i) => f0 + i * 120))

  type Barre = { agent: number; p: Plage; absent: boolean }
  const rangees = $derived.by(() => {
    if (vue === 'agent') return []
    const s = E.ctx.secteurs.filter((s) => !E.etab || s.etab === E.etab).map((s) => ({ cle: 's' + s.id, n: s.code.length > 2 ? s.nom : 'Secteur ' + s.code, d: s.code.length > 2 ? '' : s.nom, f: (p: Plage) => p.sect.includes(s.id) }))
    const a = E.ctx.activites.filter((a) => a.comptee && toutes.some((p) => p.act === a.id && !p.sect.length)).map((a) => ({ cle: 'a' + a.id, n: a.nom, d: '', f: (p: Plage) => p.act === a.id && !p.sect.length }))
    return [...s, ...a].map((z) => {
      const l: Barre[] = lignes.flatMap((g) => g.plages.filter((p) => z.f(p) && !ailleurs(p, g.agent)).map((p) => ({ agent: g.agent, p, absent: !pub && !!absenceA(g, p.d, p.f) }))).sort((u, v) => u.p.d - v.p.d)
      const voies: Barre[][] = []
      for (const o of l) {
        const v = voies.find((v) => v[v.length - 1].p.f <= o.p.d)
        if (v) v.push(o); else voies.push([o])
      }
      return { ...z, voies }
    })
  })
</script>

{#if !lignes.length}
  <p class="mu">Aucun agent prévu ce jour-là.</p>
{:else}
  <div class="fr" style="--w:{100 / ((f1 - f0) / 120)}%">
    <div class="hd"><span></span><div class="hx">{#each reperes as m (m)}<span style="left:{pc(m)}%">{m / 60} h</span>{/each}</div></div>
    <div style="position:relative">
      {#if vue === 'agent'}
        {#each lignes as l (l.agent)}
          <div class="ln">
            <button onclick={() => fiche(l.agent)}><Point id={l.agent} />{nomAgent(l.agent)}</button>
            <div class="tr">
              {#each l.plages as p, i (i)}
                <div class="pl {classe(p, l.agent)}" style="--c:{couleur(l.agent)};{place(p.d, p.f)}" data-tip={bulle(p, l.agent)}>
                  {#if p.f - p.d > 60}<Icone n={activite(p)?.icone ?? ''} />{libelle(p, l.agent)}{/if}
                </div>
              {/each}
              {#if !pub}
                {#each l.absences as b, i (i)}
                  <div class="pl abs" style={place(b.d, b.f)} data-tip={`${nomAgent(l.agent)}\nAbsence : ${b.type}\n${b.rattrapage ? 'Avec rattrapage' : 'Sans rattrapage'}${l.remplacant ? '\nRemplacé par ' + nomAgent(l.remplacant) : ''}`}><Icone n="user-x" />Absent{b.f - b.d > 150 ? ' · ' + b.type : ''}</div>
                {/each}
              {/if}
            </div>
          </div>
        {/each}
      {:else}
        {#each rangees as z (z.cle)}
          <div class="ln" style="height:{Math.max(42, Math.max(1, z.voies.length) * 25 + 10)}px">
            <div class="nm"><span>{z.n}{#if z.d}<br /><span class="mu xs" style="font-weight:400">{z.d}</span>{/if}</span></div>
            <div class="tr">
              {#each z.voies as v, i (i)}{#each v as o, k (k)}
                <div class="pl {o.absent ? 'abs' : classe(o.p, o.agent)}" style="--c:{couleur(o.agent)};{place(o.p.d, o.p.f)};top:{5 + i * 25}px;bottom:auto;height:22px" data-tip={bulle(o.p, o.agent) + (o.absent ? '\nAbsent' : '')}>
                  {o.p.f - o.p.d < 60 ? prenom(o.agent)[0] : prenom(o.agent) + (o.absent && o.p.f - o.p.d >= 90 ? ' (absent)' : '')}
                </div>
              {/each}{/each}
            </div>
          </div>
        {/each}
      {/if}
      {#if h !== undefined && h >= f0 && h <= f1}
        <div style="position:absolute;left:190px;right:0;top:0;bottom:0;pointer-events:none"><div class="now" data-h={T(h)} style="left:{pc(h)}%"></div></div>
      {/if}
    </div>
  </div>
  <div class="lg" style="margin-top:14px">
    <span><u style="background:var(--prs);border-left:3px solid var(--pr)"></u>Travail (couleur de l'agent)</span>
    <span><u class="restauration" style="--c:var(--pr);background-color:var(--prs);border-left:3px solid var(--pr)"></u>En restauration</span>
    <span><u style="border:1px dashed var(--mu)"></u>Repas ou autre établissement, non compté</span>
    {#if !pub}<span><u style="background:var(--was);border:1px solid var(--wa)"></u>Absence</span>{/if}
  </div>
{/if}
