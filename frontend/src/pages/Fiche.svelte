<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Avatar from '../composants/Avatar.svelte'
  import Badge from '../composants/Badge.svelte'
  import CalAgent from '../composants/CalAgent.svelte'
  import Compteur from '../composants/Compteur.svelte'
  import EdtAgent from '../composants/EdtAgent.svelte'
  import Icone from '../composants/Icone.svelte'
  import Jauge from '../composants/Jauge.svelte'
  import TableDocuments from '../composants/TableDocuments.svelte'
  import TableMissions from '../composants/TableMissions.svelte'
  import TableMouvements from '../composants/TableMouvements.svelte'
  import { E, agir, aller, api, apercevoir, auLieu, lieu, nom, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { activite, ailleurs, comptee } from '../lib/journee'
  import { Cap, H, JOURS, T, court, liste, moyen, nb, signe } from '../lib/outils'

  let f = $state.raw<app.Fiche | null>(null)
  suivre(async () => (E.agent ? api.Fiche(E.agent, E.ctx.an.debut) : null), (v) => (f = v))
  const TABS = [['resume', 'Résumé'], ['edt', 'Emploi du temps'], ['cal', 'Calendrier annuel'], ['heures', 'Absences et heures'], ['missions', 'Missions'], ['docs', 'Documents']]
  const a = $derived(f?.agent), b = $derived(f?.bilan)
  const docs = $derived(E.ctx.documents.filter((d) => d.agent === E.agent || E.ctx.missions.some((m) => m.id === d.mission && m.agents.includes(E.agent))))
  const contrats = $derived([...(f?.contrats ?? [])].sort((x, y) => y.debut.localeCompare(x.debut)))
  const secteurs = $derived.by(() => {
    const m = new Map<number, number[]>()
    f?.horaires.semaine.forEach((l, j) => { for (const p of l) for (const s of p.sect) if (!m.get(s)?.includes(j)) m.set(s, [...(m.get(s) ?? []), j]) })
    return [...m].filter(([s]) => E.secteurs.has(s)).sort((x, y) => E.secteurs.get(x[0])!.code.localeCompare(E.secteurs.get(y[0])!.code))
  })
  const ecartVu = $derived(b ? b.prevu - b.du : 0)
</script>

{#if f && a && b}
  <button class="btn b3 s" style="margin:-8px 0 10px -10px" onclick={() => aller('agents')}><Icone n="arrow-left" />Tous les agents</button>
  <div class="ph">
    <div class="row" style="gap:16px"><Avatar {a} grand /><div><h1>{nom(a)}</h1><p class="sub row">{a.fonction} <Badge t={a.typeNom + (!a.sousContrat && a.quotite !== 100 && !a.aManuel ? ` ${a.quotite} %` : '')} k={a.sousContrat ? 'primary' : 'neutral'} /> {#if a.archive}<Badge t="Archivé" i="archive" />{:else}<Compteur m={f.compteur.solde} />{/if}</p></div></div>
    <div class="row">
      <button class="btn b2" onclick={() => apercevoir({ genre: E.onglet === 'cal' ? 'annuel' : 'edt', agents: [a.id] })}><Icone n="printer" />Imprimer</button>
      {#if a.archive}
        <button class="btn b2" onclick={() => apercevoir({ genre: 'dossier', agents: [a.id], documents: true })}><Icone n="file-text" />Son dossier en PDF</button>
        <button class="btn b2" onclick={() => agir(() => api.ReprendreAgent(a.id), `${nom(a)} est de retour dans l'équipe`)}><Icone n="archive-restore" />Reprendre</button>
        <button class="btn bd" onclick={() => ouvrir('supprimer', { agent: a.id })}><Icone n="trash" />Supprimer</button>
      {:else if !E.lecture}
        <button class="btn b3" onclick={() => ouvrir('depart', { agent: a.id })}><Icone n="archive" />Archiver</button>
        <button class="btn b2" onclick={() => ouvrir('agent', { id: a.id })}><Icone n="pencil" />Modifier</button>
      {/if}
    </div>
  </div>
  <div class="tabs" role="tablist">{#each TABS as [k, n] (k)}<button role="tab" aria-selected={E.onglet === k} class:on={E.onglet === k} onclick={() => (E.onglet = k)}>{n}</button>{/each}</div>

  {#if E.onglet === 'resume'}
    <div class="g ab" style="grid-template-columns:1fr 1.35fr">
      <div class="g">
        <section class="card"><div class="ch"><h2>Coordonnées</h2></div><div class="cb"><dl class="dl">
          <dt>Adresse mail</dt><dd style="overflow-wrap:anywhere">{a.mail || 'Non renseignée'}</dd><dt>Téléphone</dt><dd>{a.tel || 'Non renseigné'}</dd>
          <dt>Établissement</dt><dd>{E.ctx.etabs.find((e) => e.id === a.etab)?.nom}</dd>
          {#if a.arrivee}<dt>Arrivée</dt><dd>{court(a.arrivee)}</dd>{/if}{#if a.depart}<dt>Départ</dt><dd>{court(a.depart)}</dd>{/if}
          <dt>Couleur</dt><dd class="row nowrap"><span class="dot" style="--c:{a.couleur}"></span><span class="mu">utilisée sur tous les plannings</span></dd></dl></div></section>
        {#if a.sousContrat || contrats.length}
          <section class="card"><div class="ch"><h2>Contrats</h2><span class="sp"></span>{#if !a.archive && !E.lecture}<button class="btn b2 s" onclick={() => ouvrir('contrat', { agent: a.id, dernier: contrats[0] })}><Icone n="plus" />Nouveau contrat</button>{/if}</div>
            {#each contrats as c (c.id)}
              <div class="li"><div class="t"><b>Du {court(c.debut)} au {court(c.fin)}</b><span>{H(c.semaine)} par semaine{c.vacances !== c.semaine ? `, ${H(c.vacances)} pendant les vacances` : ''}<br />{c.remplace ? 'Remplace ' + nomAgent(c.remplace) : 'Poste vacant'}</span></div>{#if c.debut <= E.ctx.jour && c.fin >= E.ctx.jour}<Badge t="En cours" k="success" />{:else if c.debut > E.ctx.jour}<Badge t="À venir" k="info" />{:else}<Badge t="Terminé" />{/if}{#if !E.lecture && !a.archive}<button class="btn b3 s ic" aria-label="Modifier ce contrat" onclick={() => ouvrir('contrat', { agent: a.id, contrat: c })}><Icone n="pencil" /></button>{/if}</div>
            {:else}<div class="cb"><Alerte k="warning">Aucun contrat. Tant qu'il n'y en a pas, l'agent n'est pas prévu.</Alerte></div>{/each}</section>
        {/if}
        <section class="card"><div class="ch"><h2>Secteurs</h2></div>
          {#each secteurs as [s, js] (s)}{@const x = E.secteurs.get(s)!}<div class="li"><span class="chip">{x.code}</span><div class="t"><b>{x.nom}</b><span>{js.length === 5 && js.every((j) => j < 5) ? 'Tous les jours' : Cap(liste(js.map((j) => JOURS[j])))}</span></div></div>
          {:else}<div class="cb mu">Aucun secteur.</div>{/each}</section>
      </div>
      <div class="g">
        <section class="card"><div class="ch"><h2>Heures de l'année {E.ctx.an.libelle}</h2></div><div class="cb">
          {#if b.aDu && b.du && !b.sousContrat}
            <div class="trois mb"><div><p class="mu sm">À faire</p><p style="font-size:21px;font-weight:600">{H(b.du)}</p><p class="mu xs">{b.manuel ? 'Saisies à la main' : `${a.quotite} % du volume`}</p></div><div><p class="mu sm">Prévues</p><p style="font-size:21px;font-weight:600">{H(b.prevu)}</p><p class="mu xs">{nb(b.jours, 'jour')} et {nb(b.permanences, 'permanence')}</p></div><div><p class="mu sm">Écart</p><p style="font-size:21px;font-weight:600;color:var(--{Math.abs(ecartVu) > 600 ? 'wa' : 'tx'})">{signe(ecartVu)}</p><p class="mu xs">{ecartVu >= 0 ? 'au-dessus du volume' : "à placer dans l'année"}</p></div></div>
            <Jauge {b} grande />
            <p class="lg" style="margin-top:8px"><span><u style="background:var(--pr)"></u>Déjà passées : {H(b.fait)}</span><span><u style="background:color-mix(in srgb,var(--pr) 32%,var(--sf2))"></u>Encore prévues</span></p>
          {:else}
            <dl class="dl"><dt>Au contrat</dt><dd>{b.contratHebdo ? `${H(b.contratHebdo)} par semaine, ${H(b.contratVac)} pendant les vacances` : 'Aucun contrat cette année'}</dd><dt>Emploi du temps</dt><dd class="row">{H(b.semaine)} par semaine {#if b.contratHebdo}{#if b.semaine === b.contratHebdo}<Badge t="Conforme" k="success" i="check" />{:else}<Badge t={'Écart ' + signe(b.semaine - b.contratHebdo)} k="warning" />{/if}{/if}</dd><dt>Prévues</dt><dd>{H(b.prevu)}, soit {nb(b.jours, 'jour')} et {nb(b.permanences, 'permanence')}</dd><dt>Déjà passées</dt><dd>{H(b.fait)}</dd>{#if b.aDu && b.du}<dt>D'après ses contrats</dt><dd>{H(b.du)} à faire, écart {signe(ecartVu)}</dd>{/if}</dl>
          {/if}</div></section>
        <section class="card"><div class="ch"><h2>Sa semaine</h2><span class="sp"></span><button class="btn b3 s" onclick={() => (E.onglet = 'edt')}>Ouvrir <Icone n="arrow-right" /></button></div>
          <table class="tb"><tbody>
            {#each f.horaires.semaine as l, j (j)}{#if j < 5 || l.length}<tr><td style="width:110px">{Cap(JOURS[j])}</td><td>{#if l.length}{T(l[0].d)} à {T(l[l.length - 1].f)}{#if l.some((p) => activite(p)?.genre === 'exterieur' || ailleurs(p, a.id))} <span class="mu">(autre établissement)</span>{/if}{:else}<span class="mu">Ne travaille pas</span>{/if}</td><td class="r">{H(l.filter(comptee).reduce((s, p) => s + p.f - p.d, 0))}</td></tr>{/if}{/each}
            <tr><td><b>Total</b></td><td></td><td class="r"><b>{H(b.semaine)}</b></td></tr></tbody></table></section>
      </div>
    </div>
  {:else if E.onglet === 'edt'}<EdtAgent agent={a.id} />
  {:else if E.onglet === 'cal'}<CalAgent agent={a.id} />
  {:else if E.onglet === 'heures'}
    <div class="g ab" style="grid-template-columns:1fr 1.5fr">
      <div class="g">
        <section class="card"><div class="ch"><h2>Compteur</h2></div><div class="cb">
          {#if f.compteur.solde}<p class="mu">{f.compteur.solde < 0 ? `${a.prenom || a.nom} doit ${auLieu()}` : `${Cap(lieu())} doit à ${a.prenom || a.nom}`}</p><p style="font-size:34px;font-weight:600;letter-spacing:-.02em">{H(Math.abs(f.compteur.solde))}</p>{:else}<p style="font-size:26px;font-weight:600">À jour</p>{/if}
          {#if f.compteur.avenir}<p class="sm">Avec ce qui est déjà saisi pour la suite : <b>{f.compteur.solde + f.compteur.avenir ? (f.compteur.solde + f.compteur.avenir < 0 ? 'doit ' : 'on lui doit ') + H(Math.abs(f.compteur.solde + f.compteur.avenir)) : 'à jour'}</b></p>{/if}
          <p class="hint">Remis à zéro après le {moyen(E.ctx.an.fin)}. Le solde reste dans l'historique.</p>
          {#if !E.lecture && !a.archive}<div class="row" style="margin-top:14px"><button class="btn b1 s" onclick={() => ouvrir('absence', { agent: a.id })}><Icone n="user-x" />Absence</button><button class="btn b2 s" onclick={() => ouvrir('plus', { agent: a.id })}><Icone n="plus" />Heures en plus</button></div>{/if}</div></section>
        {#if f.historique.length}
          <section class="card"><div class="ch"><h2>Années précédentes</h2></div>{#each f.historique as x (x.annee.debut)}<div class="li"><div class="t"><b>{x.annee.libelle}</b><span>{H(x.bilan.prevu)} prévues{x.bilan.aDu ? ` pour ${H(x.bilan.du)}` : ''}</span></div><Compteur m={x.bilan.solde} /></div>{/each}</section>
        {/if}
      </div>
      <section class="card" style="overflow:hidden"><div class="ch"><h2>Mouvements de l'année</h2></div><TableMouvements l={f.mouvements} un /></section>
    </div>
  {:else if E.onglet === 'missions'}
    <section class="card" style="overflow:hidden">{#if !E.lecture && !a.archive}<div class="ch"><h2>Missions de {a.prenom || a.nom}</h2><span class="sp"></span><button class="btn b2 s" onclick={() => ouvrir('missionSaisie', { agent: a.id })}><Icone n="plus" />Nouvelle mission</button></div>{/if}
      {#if f.missions.length}<TableMissions l={f.missions} />{:else}<div class="cb mu">Aucune mission pour cet agent en {E.ctx.an.libelle}.</div>{/if}</section>
  {:else}
    <section class="card" style="overflow:hidden"><div class="ch"><h2>Documents de {a.prenom || a.nom}</h2><span class="sp"></span><button class="btn b2 s" onclick={() => ouvrir('document', { agent: a.id })}><Icone n="upload" />Ajouter</button></div>{#if docs.length}<TableDocuments l={docs} />{:else}<div class="cb mu">Aucun document.</div>{/if}</section>
  {/if}
{:else if !E.agent}<section class="card vide"><Icone n="users" />Choisissez un agent.<button class="btn b1" onclick={() => aller('agents')}>Voir les agents</button></section>{/if}
