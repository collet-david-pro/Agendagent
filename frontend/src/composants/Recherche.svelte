<script lang="ts">
  import Icone from './Icone.svelte'
  import Point from './Point.svelte'
  import { E, aller, fiche, nom, ouvrir, voirDocument } from '../lib/etat.svelte'
  import { simple } from '../lib/outils'

  let q = $state(''), champ: HTMLInputElement, zone: HTMLElement
  type R = { cle: string; t: string; d: string; i: string; agent: number; faire: () => void }
  const trouves = $derived.by((): R[] => {
    const z = simple(q.trim())
    if (!z) return []
    const c = E.ctx
    return [
      ...c.agents.filter((a) => simple(nom(a) + ' ' + a.nom + ' ' + a.prenom + ' ' + a.fonction).includes(z)).map((a) => ({ cle: 'a' + a.id, t: nom(a), d: a.archive ? 'Archivé' : a.fonction, i: '', agent: a.id, faire: () => fiche(a.id) })),
      ...c.missions.filter((m) => simple(m.titre + ' ' + m.detail).includes(z)).map((m) => ({ cle: 'm' + m.id, t: m.titre, d: 'Mission', i: 'clipboard-list', agent: 0, faire: () => ouvrir('mission', { id: m.id }) })),
      ...c.batiments.flatMap((b) => b.salles.filter((s) => simple(s.nom).includes(z)).map((s) => ({ cle: 's' + s.id, t: s.nom, d: c.secteurs.filter((x) => x.salles.includes(s.id)).map((x) => 'Secteur ' + x.code).join(', ') || b.nom, i: 'map', agent: 0, faire: () => aller('secteurs') }))),
      ...c.secteurs.filter((s) => simple(`secteur ${s.code} ${s.nom}`).includes(z)).map((s) => ({ cle: 'z' + s.id, t: `${s.code}, ${s.nom}`, d: 'Secteur', i: 'map', agent: 0, faire: () => aller('secteurs') })),
      ...c.documents.filter((d) => simple(d.nom).includes(z)).map((d) => ({ cle: 'd' + d.id, t: d.nom, d: 'Document', i: 'file-text', agent: 0, faire: () => void voirDocument(d.id) })),
    ].slice(0, 8)
  })
  const choisir = (r: R) => { q = ''; r.faire() }
</script>

<svelte:window onkeydown={(e) => { if ((e.ctrlKey || e.metaKey) && e.key === 'k') { e.preventDefault(); champ.focus() } }} onclick={(e) => { if (!zone.contains(e.target as Node)) q = '' }} />
<div class="srch" bind:this={zone}>
  <Icone n="search" taille={15} />
  <input bind:this={champ} bind:value={q} placeholder="Rechercher un agent, une salle, une mission…" autocomplete="off" aria-label="Rechercher" onkeydown={(e) => { if (e.key === 'Escape') q = ''; if (e.key === 'Enter' && trouves[0]) choisir(trouves[0]) }} />
  {#if q.trim()}
    <div class="res">
      {#each trouves as r (r.cle)}
        <button onclick={() => choisir(r)}>{#if r.agent}<Point id={r.agent} />{:else}<Icone n={r.i} />{/if}{r.t}<span class="mu">{r.d}</span></button>
      {:else}<p class="mu sm" style="padding:8px 10px">Aucun résultat</p>{/each}
    </div>
  {/if}
</div>
