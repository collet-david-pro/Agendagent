<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Annee from '../composants/Annee.svelte'
  import Badge from '../composants/Badge.svelte'
  import CalAgent from '../composants/CalAgent.svelte'
  import Choix from '../composants/Choix.svelte'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Icone from '../composants/Icone.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, agir, aller, api, apercevoir, duLieu, ouvrir, prenom, suivre } from '../lib/etat.svelte'
  import { court, long, nb } from '../lib/outils'

  if (!E.equipe.some((a) => a.id === E.agent)) E.agent = E.equipe[0]?.id ?? 0
  let c = $state.raw<app.CalendrierEtab | null>(null), choisi = $state(0), occupe = $state(false)
  const etab = $derived(E.etab || choisi || E.ctx.etabs[0].id)
  const e = $derived(E.ctx.etabs.find((x) => x.id === etab)!)
  suivre(() => api.CalendrierEtab(etab, E.ctx.an.debut), (v) => (c = v))
  const jours = $derived(new Map((c?.jours ?? []).map((j) => [j.x, j])))
  let plusieurs = $state(false), sel = $state<string[]>([])

  function cellule(x: string) {
    const j = jours.get(x)
    if (!j) return
    const n = j.viennent.length, m = j.info.corrige ? '\nCorrigé à la main' : '', k = j.info.corrige ? ' k-m' : ''
    if (j.info.type === 'ouvert') return { k: 'k-w' + k, t: '', tip: 'Journée classique' + (j.ferie ? `, férié forcé (${j.ferie})` : '') + m }
    if (j.info.type === 'permanence') return { k: 'k-p' + k, t: n + ' ag.', tip: `Permanence : ${nb(n, 'agent')}${n ? '\n' + j.viennent.map(prenom).join(', ') : ''}` }
    if (j.info.type === 'ferie') return { k: 'k-f', t: 'férié', tip: 'Férié : ' + j.info.nom }
    return { k: 'k-n' + k, t: '', tip: (j.info.nom || 'Fermé') + m }
  }
  function clic(x: string) {
    if (plusieurs) sel = sel.includes(x) ? sel.filter((y) => y !== x) : [...sel, x].sort()
    else ouvrir('jourEtab', { etab, jours: [jours.get(x)!] })
  }
  const modifier = () => ouvrir('jourEtab', { etab, jours: sel.map((x) => jours.get(x)!), apres: () => { sel = []; plusieurs = false } })
  async function synchroniser() {
    occupe = true
    await agir(() => api.Synchroniser(true), 'Calendrier à jour. Vos corrections sont conservées.')
    occupe = false
  }
</script>

<Tete titre="Calendrier annuel" sous={E.cal === 'agent' ? `Les jours où l'agent travaille ou non, du ${long(E.ctx.an.debut).split(' ').slice(1, 3).join(' ')} au ${long(E.ctx.an.fin).split(' ').slice(1, 3).join(' ')}` : c ? `${nb(c.ouverts, 'jour classique', 'jours classiques')}, ${nb(c.permanences, 'permanence')}, ${nb(c.feries, 'jour férié', 'jours fériés')}` : ''}>
  {#if E.cal === 'agent'}
    {#if E.agent}<ChoixAgent bind:valeur={E.agent} /><button class="btn b1" onclick={() => apercevoir({ genre: 'annuel', agents: [E.agent] })}><Icone n="printer" />Imprimer</button>{/if}
  {:else}
    {#if E.plusieurs && !E.etab}<select style="width:230px" aria-label="Établissement" value={etab} onchange={(x) => (choisi = +x.currentTarget.value)}>{#each E.ctx.etabs as x (x.id)}<option value={x.id}>{x.nom}</option>{/each}</select>{/if}
    {#if !E.lecture}<button class="btn b2" disabled={occupe} onclick={synchroniser}><Icone n="refresh-cw" />{occupe ? 'Téléchargement…' : 'Synchroniser'}</button>{/if}
  {/if}
</Tete>
<div class="mb"><Choix nom="Calendrier" options={[['agent', 'Par agent'], ['etab', E.plusieurs ? "Jours d'ouverture" : `Jours d'ouverture ${duLieu()}`]]} bind:valeur={E.cal} /></div>
{#if E.cal === 'agent'}
  {#if E.agent}<CalAgent agent={E.agent} />{:else}<section class="card vide"><Icone n="users" />Ajoutez d'abord un agent.</section>{/if}
{:else if c}
  <section class="card mb">
    <div class="ch" style="flex-wrap:wrap">
      {#if !c.vacances.length}<Badge t="Vacances à récupérer" k="warning" i="triangle-alert" />{:else if c.incomplet}<Badge t="Fin de l'été à vérifier" k="warning" i="triangle-alert" />{:else}<Badge t="Vacances et fériés à jour" k="success" i="check" />{/if}
      <span class="mu sm">{#if e.academie}Académie : {e.academie}{c.synchroLe ? `, lu le ${court(c.synchroLe)}` : ''}{:else}<button class="lien" onclick={() => aller('param:etab')}>Indiquer l'académie</button>{/if}</span>
      <span class="sp"></span>
      <div class="lg"><span><u class="k-w"></u>Classique</span><span><u class="k-p"></u>Permanence</span><span><u class="k-n" style="border:1px solid var(--bd)"></u>Fermé</span><span><u class="k-f"></u>Férié</span></div>
    </div>
    <div class="cb">
      {#if !E.lecture}
        <div class="row" style="margin-bottom:12px"><label class="ck"><input type="checkbox" bind:checked={plusieurs} onchange={() => (sel = [])} />Choisir plusieurs jours à la fois</label>
          {#if plusieurs}<span class="mu sm">{sel.length ? nb(sel.length, 'jour choisi', 'jours choisis') : 'Cliquez sur les jours à modifier'}</span><button class="btn b1 s" disabled={!sel.length} onclick={modifier}>Modifier ces jours</button>{/if}</div>
      {/if}
      <Annee {cellule} onjour={E.lecture ? undefined : clic} choisis={sel} />
      <p class="hint">{E.lecture ? '' : 'Cliquez sur un jour pour le passer en journée classique, en permanence ou en fermeture, et pour choisir qui vient. '}Vos corrections, marquées d'un coin de couleur, ne sont jamais écrasées par une synchronisation.</p>
    </div>
  </section>
  <section class="card">
    <div class="ch"><h2>Vacances</h2><span class="sp"></span><span class="mu sm">Sources : data.education.gouv.fr et calendrier.api.gouv.fr</span>{#if !E.lecture}<button class="btn b2 s" onclick={() => ouvrir('vacances', { etab })}><Icone n="plus" />Ajouter</button>{/if}</div>
    {#each c.vacances as v (v.id)}
      <div class="li"><div class="t"><b>{v.nom}</b><span>Du {court(v.debut)} au {court(v.fin)}</span></div>{#if v.manuel}<Badge t="Saisi à la main" />{/if}{#if !E.lecture}<button class="btn b3 s ic" aria-label="Modifier {v.nom}" onclick={() => ouvrir('vacances', { v, etab })}><Icone n="pencil" /></button>{/if}</div>
    {:else}<div class="cb mu">Aucune période. Synchronisez, ou ajoutez-les à la main. Les jours fériés, eux, sont calculés sur ce poste.</div>{/each}
  </section>
{/if}
