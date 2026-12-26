<script lang="ts">
  import type { Component } from 'svelte'
  import Icone from './composants/Icone.svelte'
  import Recherche from './composants/Recherche.svelte'
  import Choix from './composants/Choix.svelte'
  import Absences from './pages/Absences.svelte'
  import Agents from './pages/Agents.svelte'
  import Aide from './pages/Aide.svelte'
  import Bord from './pages/Bord.svelte'
  import Calendrier from './pages/Calendrier.svelte'
  import Documents from './pages/Documents.svelte'
  import Edt from './pages/Edt.svelte'
  import Fiche from './pages/Fiche.svelte'
  import Impressions from './pages/Impressions.svelte'
  import Missions from './pages/Missions.svelte'
  import Parametres from './pages/Parametres.svelte'
  import Planning from './pages/Planning.svelte'
  import Preparer from './pages/Preparer.svelte'
  import Secteurs from './pages/Secteurs.svelte'
  import { E, aller, api, changerAnnee, maj, ouvrir, rate, theme, verrouiller } from './lib/etat.svelte'
  import { Cap, long } from './lib/outils'

  const PAGES: Record<string, Component> = { bord: Bord, planning: Planning, absences: Absences, missions: Missions, agents: Agents, fiche: Fiche, edt: Edt, cal: Calendrier, secteurs: Secteurs, docs: Documents, imp: Impressions, n1: Preparer, param: Parametres, aide: Aide }
  const Page = $derived(PAGES[E.page] ?? Bord)

  const retard = $derived(E.ctx.missions.filter((m) => m.retard).length)
  const suivante = $derived(E.ctx.annees.find((a) => a.etat === 'future'))
  const nav = $derived<[string, [string, string, string][]][]>([
    ['', [['bord', 'Tableau de bord', 'layout-dashboard'], ['planning', 'Planning du jour', 'clock'], ['absences', 'Absences et rattrapages', 'user-x'], ['missions', 'Missions', 'clipboard-list']]],
    ['Équipe', [['agents', 'Agents', 'users'], ['edt', 'Emplois du temps', 'calendar-days'], ['cal', 'Calendrier annuel', 'calendar-range'], ['secteurs', 'Secteurs et salles', 'map']]],
    ['Gestion', [['docs', 'Documents', 'folder'], ['imp', 'Impressions et bilans', 'printer'], ['n1', `Préparer ${suivante?.libelle ?? "l'an prochain"}`, 'calendar-plus']]],
    ['Outils', [['param', 'Paramètres', 'settings'], ['aide', 'Aide et à propos', 'info']]],
  ])
  let demo = $state('hiver')
  async function dateDemo(v: string) {
    try { await api.DateDemo(v); E.annee = ''; E.jour = ''; await maj(); aller(E.page) } catch (e) { rate(e) }
  }
  const recharger = () => maj().catch(rate)
</script>

<div class="app">
  <aside class="side">
    <div class="brand">
      <div class="logo"><Icone n="calendar-check" taille={20} /></div>
      <div>
        <b>Agend'agent</b>
        {#if E.plusieurs}
          <select class="et" bind:value={E.etab} onchange={recharger} aria-label="Établissement affiché">
            <option value={0}>Tous les établissements</option>
            {#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}
          </select>
        {:else}<span class="etn" title={E.ctx.etabs[0].nom}>{E.ctx.etabs[0].nom}</span>{/if}
      </div>
    </div>
    <button class="new" disabled={E.lecture} style={E.lecture ? 'opacity:.45' : ''} onclick={() => ouvrir('absence')}><Icone n="user-x" />Saisir une absence</button>
    <nav aria-label="Menu">
      {#each nav as [titre, liens] (titre)}
        {#if titre}<p>{titre}</p>{:else}<div style="height:8px"></div>{/if}
        {#each liens as [p, n, i] (p)}
          {@const on = E.page === p || (p === 'agents' && E.page === 'fiche')}
          <button class:on aria-current={on ? 'page' : undefined} onclick={() => aller(p)}><Icone n={i} />{n}{#if p === 'missions' && retard}<span class="nb" title="En retard">{retard}</span>{/if}</button>
        {/each}
      {/each}
    </nav>
    <footer><span class="xs" style="opacity:.55">{E.etat?.version}</span><button onclick={verrouiller}><Icone n="lock" />{E.etat?.demo ? 'Quitter la démo' : 'Verrouiller'}</button></footer>
  </aside>
  <div class="main">
    <header class="top">
      <Recherche />
      <span class="sp"></span>
      <span class="mu sm nw">{Cap(long(E.ctx.jour))}</span>
      <select style="width:132px" aria-label="Année affichée" value={E.ctx.an.debut} onchange={(e) => changerAnnee(e.currentTarget.value)}>
        {#each E.ctx.annees as a (a.debut)}<option value={a.debut}>{a.libelle}</option>{/each}
      </select>
      <button class="btn b3 ic" onclick={() => theme(!E.sombre)} aria-label={E.sombre ? 'Passer en clair' : 'Passer en sombre'} title="Clair ou sombre"><Icone n={E.sombre ? 'sun' : 'moon'} /></button>
    </header>
    {#if E.etat?.demo}
      <div class="bandeau info"><Icone n="play" /><span><b>Démonstration.</b> Données fictives, séparées des vraies. Tout s'efface en sortant.</span><span class="sp"></span><span class="mu sm">Voir à la date du</span><Choix nom="Date de la démonstration" options={[['hiver', '14 janvier'], ['juin', '3 juin']]} bind:valeur={demo} onchange={dateDemo} /></div>
    {/if}
    {#if E.version}
      <div class="bandeau info"><Icone n="bell" /><span><b>La version {E.version.version} est sortie.</b> <button class="lien" onclick={() => api.OuvrirVersion(E.version!.adresse)}>Voir la page de téléchargement</button></span><span class="sp"></span><button class="btn b3 ic s" aria-label="Masquer" onclick={() => (E.version = null)}><Icone n="x" /></button></div>
    {/if}
    {#if E.ctx.an.etat !== 'courante' && E.page !== 'bord'}
      <div class="bandeau {E.lecture ? 'warning' : 'info'}"><Icone n={E.lecture ? 'archive' : 'calendar-plus'} /><span>{#if E.lecture}<b>Année {E.ctx.an.libelle}, terminée.</b> Elle se consulte et s'imprime, sans se modifier.{:else}<b>Vous préparez {E.ctx.an.libelle}.</b> L'année en cours ne bouge pas.{/if}</span><span class="sp"></span><button class="btn b2 s" onclick={() => changerAnnee('')}>Revenir à l'année en cours</button></div>
    {/if}
    <main class="page"><div class="wrap">{#key E.page}<Page />{/key}</div></main>
  </div>
</div>
