<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Badge from '../composants/Badge.svelte'
  import Choix from '../composants/Choix.svelte'
  import Frise from '../composants/Frise.svelte'
  import Icone from '../composants/Icone.svelte'
  import Point from '../composants/Point.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, api, apercevoir, nomAgent, suivre } from '../lib/etat.svelte'
  import { ailleurs, auTravail, libelle, nomJournee, presences, type Presence } from '../lib/journee'
  import { Cap, T, long, plusJours } from '../lib/outils'

  const x = $derived(E.jour || E.ctx.ref)
  let j = $state.raw<app.Journee | null>(null), vue = $state('agent'), pub = $state(false), h = $state(E.ctx.minute)
  suivre(() => api.Journee(x, E.etab), (v) => (j = v))

  const plages = $derived(j?.lignes.flatMap((l) => l.plages) ?? [])
  const bas = $derived(Math.max(0, Math.min(360, ...plages.map((p) => p.d)))), haut = $derived(Math.min(1435, Math.max(1195, ...plages.map((p) => p.f))))
  const st = $derived(j ? presences(j, h) : [])
  const cuisine = (o: Presence) => E.activites.get(o.p!.act)?.genre === 'restauration'
  const groupes = $derived<[string, Presence[], string][]>([
    ['Au travail', st.filter((o) => auTravail(o) && !cuisine(o)), 'success'],
    ['En restauration', st.filter((o) => auTravail(o) && cuisine(o)), 'warning'],
    ['En repas ou ailleurs', st.filter((o) => o.p && !o.absent && !auTravail(o)), 'neutral'],
    ['Absents', st.filter((o) => o.absent), 'danger'],
    ['Pas encore là ou partis', st.filter((o) => !o.p), 'neutral'],
  ])
</script>

<Tete titre="Planning du jour" sous="{Cap(long(x))}{j ? ', ' + nomJournee(j.info) : ''}">
  {#if x !== E.ctx.jour && E.ctx.an.etat === 'courante'}<button class="btn b3" onclick={() => (E.jour = '')}>Aujourd'hui</button>{/if}
  <button class="btn b2 ic" aria-label="Jour précédent" onclick={() => (E.jour = plusJours(x, -1))}><Icone n="chevron-left" /></button>
  <input type="date" value={x} style="width:150px" aria-label="Date" onchange={(e) => { if (e.currentTarget.value) E.jour = e.currentTarget.value }} />
  <button class="btn b2 ic" aria-label="Jour suivant" onclick={() => (E.jour = plusJours(x, 1))}><Icone n="chevron-right" /></button>
  <button class="btn b1" onclick={() => apercevoir({ genre: 'equipe', lundi: x })}><Icone n="printer" />Imprimer la semaine</button>
</Tete>
<div class="row mb" style="gap:14px">
  <Choix nom="Vue" options={[['agent', 'Par agent'], ['secteur', 'Par secteur']]} bind:valeur={vue} />
  <label class="ck"><input type="checkbox" bind:checked={pub} />Comme le voient les agents (sans les absences)</label>
</div>
{#if j}
  <section class="card mb"><div class="cb"><Frise {j} {vue} {pub} {h} /></div></section>
  {#if !pub && j.lignes.length}
    <section class="card">
      <div class="ch" style="flex-wrap:wrap"><h2 style="min-width:225px">Qui est disponible à {T(h)} ?</h2><input type="range" min={bas} max={haut} step="5" bind:value={h} style="flex:1;min-width:220px" aria-label="Heure" /><span class="mu sm">Faites glisser pour changer l'heure</span></div>
      <div class="cb g" style="grid-template-columns:repeat(5,1fr);gap:16px">
        {#each groupes as [t, l, k] (t)}
          <div>
            <p class="row" style="margin-bottom:9px"><b style="font-size:13px">{t}</b><Badge t={l.length} {k} /></p>
            <div style="display:grid;gap:7px">
              {#each l as o (o.l.agent)}
                <span class="row sm nowrap haut"><span style="padding-top:4px;line-height:0"><Point id={o.l.agent} /></span><span>{nomAgent(o.l.agent)}{#if o.p && (auTravail(o) || ailleurs(o.p, o.l.agent))}<br /><span class="mu xs">{cuisine(o) ? o.p.poste || '' : libelle(o.p, o.l.agent)}{cuisine(o) && !o.p.poste ? 'Jusqu’à' : ', jusqu’à'} {T(o.p.f)}</span>{/if}</span></span>
              {:else}<span class="mu sm">Personne</span>{/each}
            </div>
          </div>
        {/each}
      </div>
      <div class="li" style="border-top:1px solid var(--bd)"><Icone n="users" /><span class="t">{#if j.reunis.length}Toute l'équipe présente ce jour est réunie : <b style="display:inline">{j.reunis.map((c) => `${T(c.d)} à ${T(c.f)}`).join(', ')}</b>{:else}Aucun moment où toute l'équipe est réunie ce jour-là.{/if}</span></div>
    </section>
  {/if}
{/if}
