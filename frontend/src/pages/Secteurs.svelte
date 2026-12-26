<script lang="ts">
  import type { app, base } from '../lib/wailsjs/go/models'
  import Badge from '../composants/Badge.svelte'
  import Icone from '../composants/Icone.svelte'
  import Point from '../composants/Point.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, api, fiche, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { CATEGORIES } from '../lib/lieux'
  import { nb } from '../lib/outils'
  let bilans = $state.raw<app.BilanAgent[]>([])
  suivre(() => api.Bilans(E.ctx.an.debut, 0), (v) => (bilans = v))
  const ici = (e: number) => !E.etab || e === E.etab
  const secteurs = $derived(E.ctx.secteurs.filter((s) => ici(s.etab)))
  const batiments = $derived(E.ctx.batiments.filter((b) => ici(b.etab)))
  const n = $derived(batiments.reduce((s, b) => s + b.salles.length, 0))
  const qui = (s: number) => bilans.filter((b) => b.secteurs.includes(s) && E.equipe.some((a) => a.id === b.agent)).map((b) => b.agent)
  const de = (salle: number) => secteurs.filter((s) => s.salles.includes(salle))
  const etab = (id: number) => (E.plusieurs && !E.etab ? E.ctx.etabs.find((e) => e.id === id)?.nom : '')
  const lignes = $derived(batiments.flatMap((b): { b: base.Batiment; s?: base.Salle; b1: boolean; e1: boolean }[] => (b.salles.length ? b.salles.map((s, i) => ({ b, s, b1: i === 0, e1: i === 0 || b.salles[i - 1].etage !== s.etage })) : [{ b, b1: true, e1: true }])))
</script>

<Tete titre="Secteurs et salles" sous="{nb(secteurs.length, 'secteur')}, {nb(n, 'salle ou espace', 'salles et espaces')}">
  <button class="btn b2" onclick={() => ouvrir('batiment')}><Icone n="building" />Ajouter un bâtiment</button>
  {#if batiments.length}<button class="btn b2" onclick={() => ouvrir('salle')}><Icone n="plus" />Ajouter des salles</button>{/if}
  {#if !E.lecture}<button class="btn b1" onclick={() => ouvrir('secteur')}><Icone n="plus" />Ajouter un secteur</button>{/if}
</Tete>
{#if secteurs.length}
  <div class="g g3 mb">
    {#each secteurs as s (s.id)}
      <section class="card">
        <div class="ch"><span class="chip">{s.code}</span><div class="sp"><h2>{s.nom}</h2>{#if etab(s.etab)}<span class="mu xs">{etab(s.etab)}</span>{/if}</div><span class="mu sm nw">{nb(s.salles.length, 'espace')}</span>{#if !E.lecture}<button class="btn b3 s ic" aria-label="Modifier le secteur {s.code}" onclick={() => ouvrir('secteur', { s })}><Icone n="pencil" /></button>{/if}</div>
        <div class="cb" style="display:grid;gap:12px">
          <div class="row" style="gap:6px 14px">{#each qui(s.id) as a (a)}<button class="row sm" style="gap:6px" onclick={() => fiche(a)}><Point id={a} />{nomAgent(a)}</button>{:else}<span class="mu sm">Aucun agent dans les semaines types</span>{/each}</div>
          {#if s.salles.length}<div class="row" style="gap:5px">{#each s.salles as x (x)}{#if E.salles.get(x)}<span class="chip">{E.salles.get(x)!.nom}</span>{/if}{/each}</div>{/if}
        </div>
      </section>
    {/each}
  </div>
{:else}<section class="card vide mb"><Icone n="map" />Aucun secteur. Un secteur regroupe des salles, et s'affecte aux agents dans leur emploi du temps.</section>{/if}
<section class="card" style="overflow:hidden">
  <div class="ch"><h2>Bâtiments, étages et salles</h2></div>
  {#if lignes.length}
    <table class="tb">
      <thead><tr><th>Bâtiment</th><th>Étage</th><th>Salle</th><th>Catégorie</th><th>Secteur</th><th></th></tr></thead>
      <tbody>
        {#each lignes as { b, s, b1, e1 } (s ? 's' + s.id : 'b' + b.id)}
          <tr>
            <td class="mu">{#if b1}<span class="row nowrap">{b.nom}<button class="btn b3 s ic" aria-label="Modifier {b.nom}" onclick={() => ouvrir('batiment', { b })}><Icone n="pencil" /></button></span>{/if}</td>
            <td class="mu">{e1 && s ? s.etage : ''}</td>
            {#if s}
              <td>{s.nom}</td><td><Badge t={s.categorie} k={CATEGORIES[s.categorie]} /></td>
              <td>{#each de(s.id) as z (z.id)}<span class="chip" style="margin-right:4px">{z.code}</span>{:else}<span class="mu">Aucun</span>{/each}</td>
              <td class="r"><button class="btn b3 s ic" aria-label="Modifier {s.nom}" onclick={() => ouvrir('salle', { salle: s })}><Icone n="pencil" /></button></td>
            {:else}<td colspan="4"><button class="btn b2 s" onclick={() => ouvrir('salle', { batiment: b.id })}><Icone n="plus" />Ajouter ses salles</button></td>{/if}
          </tr>
        {/each}
      </tbody>
    </table>
  {:else}<div class="vide"><Icone n="building" />Commencez par un bâtiment, puis ses salles.<button class="btn b1" onclick={() => ouvrir('batiment')}><Icone n="plus" />Ajouter un bâtiment</button></div>{/if}
</section>
