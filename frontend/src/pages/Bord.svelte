<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Badge from '../composants/Badge.svelte'
  import Etapes from '../composants/Etapes.svelte'
  import Frise from '../composants/Frise.svelte'
  import Icone from '../composants/Icone.svelte'
  import Point from '../composants/Point.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, agir, aller, api, auLieu, changerAnnee, demander, fiche, lieu, nomAgent, ouvrir, prenom, suivre } from '../lib/etat.svelte'
  import { auTravail, comptee, nomJournee, presences } from '../lib/journee'
  import { Cap, H, T, court, ecart, jourMois, long, moyen, nb } from '../lib/outils'

  // Le tableau de bord parle toujours d'aujourd'hui.
  if (E.ctx.an.etat !== 'courante') void changerAnnee('')

  let b = $state.raw<app.Bord | null>(null)
  suivre(() => api.Bord(E.etab), (v) => (b = v))

  const h = $derived(E.ctx.minute)
  const st = $derived(b ? presences(b.journee, h) : [])
  const la = $derived(st.filter(auTravail)), rest = $derived(la.filter((o) => E.activites.get(o.p!.act)?.genre === 'restauration'))
  const prevus = $derived(b?.journee.lignes.filter((l) => l.plages.some(comptee)).length ?? 0)
  const absents = $derived(b?.journee.lignes.filter((l) => l.absences.some((x) => x.f > h)) ?? [])
  const manques = $derived(b?.journee.manques.filter((m) => !m.couvert) ?? [])
  const eux = $derived((b?.compteurs ?? []).filter((c) => c.solde > 0).sort((x, y) => y.solde - x.solde))
  const nous = $derived((b?.compteurs ?? []).filter((c) => c.solde < 0).sort((x, y) => x.solde - y.solde))
  const somme = (l: app.Compteur[]) => l.reduce((s, c) => s + Math.abs(c.solde), 0)
  const missions = $derived((b?.missions ?? []).map((id) => E.ctx.missions.find((m) => m.id === id)).filter((m) => !!m))
  const secteurs = (ids: number[]) => ids.map((s) => E.secteurs.get(s)).filter((s) => !!s)

  async function fini() {
    if (await demander("Terminer la mise en place", "Ces étapes ne s'afficheront plus. À partir de maintenant, un changement dans un emploi du temps s'appliquera à partir du jour où vous le faites, et plus depuis le début de l'année.", "J'ai terminé", false)) await agir(() => api.SauverReglage('mise_en_place', ''), 'Mise en place terminée')
  }
</script>

{#if b}
  <Tete titre="Tableau de bord" sous="{Cap(long(b.journee.jour))}, {nomJournee(b.journee.info)}">
    <button class="btn b2" onclick={() => ouvrir('plus')}><Icone n="plus" />Heures en plus</button>
    <button class="btn b1" onclick={() => ouvrir('absence')}><Icone n="user-x" />Saisir une absence</button>
  </Tete>

  {#if b.etapes.length}
    <section class="card mb">
      <div class="ch"><h2>Mise en place</h2><span class="mu sm">{b.etapes.filter((e) => e.etat === 'fait').length} sur {b.etapes.length}</span><span class="sp"></span><button class="btn b2 s" onclick={fini}><Icone n="check" />J'ai terminé</button></div>
      <Etapes l={b.etapes} vers={aller} />
    </section>
  {/if}

  {#if b.rappel && eux.length}
    <div class="card mb" style="border:2px solid var(--da)"><div class="cb" style="display:grid;gap:14px">
      <div class="row nowrap haut"><span class="rd danger"><Icone n="bell" /></span><div><p style="font-size:18px;font-weight:600">{Cap(lieu())} doit encore {H(somme(eux))} à {nb(eux.length, 'agent')}</p><p class="mu">Remise à zéro après le {moyen(b.fin)}, dans {nb(b.jours, 'jour')}. Pensez à leur faire récupérer ces heures.</p></div></div>
      <div class="g g4" style="gap:12px">
        {#each eux as o (o.agent)}<button class="card stat" style="padding:13px 15px" onclick={() => fiche(o.agent, 'heures')}><span class="row"><Point id={o.agent} /><span class="fw">{nomAgent(o.agent)}</span></span><span class="v" style="display:block;font-size:22px">{H(o.solde)}</span><span class="mu sm">{nb(o.restants, 'jour travaillé restant', 'jours travaillés restants')}</span></button>{/each}
      </div>
    </div></div>
  {/if}

  <div class="g g4 mb">
    <button class="card stat" onclick={() => aller('planning')}><span class="l">Présents à {T(h)} <Icone n="users" /></span><p class="v">{la.length}<small>{' / '}{nb(prevus, 'prévu')}</small></p><span class="mu sm">dont {rest.length} en restauration</span></button>
    <button class="card stat" onclick={() => aller('absences')}><span class="l">Absents aujourd'hui <Icone n="user-x" /></span><p class="v">{absents.length}</p><span class="mu sm">{absents.map((l) => prenom(l.agent)).join(', ') || (prevus ? 'Tout le monde est là' : 'Personne de prévu')}</span></button>
    <button class="card stat" onclick={() => aller('absences')}><span class="l">Heures dues aux agents <Icone n="hourglass" /></span><p class="v" style="color:var(--{b.rappel && eux.length ? 'da' : eux.length ? 'in' : 'tx'})">{H(somme(eux))}</p><span class="mu sm">{nb(eux.length, 'agent')}</span></button>
    <button class="card stat" onclick={() => aller('absences')}><span class="l">Heures dues par les agents <Icone n="scale" /></span><p class="v">{H(somme(nous))}</p><span class="mu sm">{nb(nous.length, 'agent')}</span></button>
  </div>

  <div class="g mb ab" style="grid-template-columns:1.25fr 1fr">
    <div class="g">
      <section class="card">
        <div class="ch"><h2>Il va manquer du monde</h2><span class="sp"></span>{#if manques.length}<Badge t={manques.length} k="danger" />{:else}<Badge t="Rien à signaler" k="success" i="check" />{/if}</div>
        {#each manques as m, i (i)}
          {@const a = E.activites.get(m.act)}{@const s = secteurs(m.sect)}
          <div class="li"><span class="rd danger"><Icone n={a?.icone ?? ''} /></span><div class="t"><b>{#if s.length && !a?.genre}{s.map((x) => `${x.code.length > 2 ? '' : 'Secteur '}${x.code} (${x.nom})`).join(' et ')} : ne sera pas fait{:else}{a?.nom} : une personne en moins{/if}</b><span>{T(m.d)} à {T(m.f)}, absence de {nomAgent(m.agent)}</span></div><span class="mu sm nw">{H(m.f - m.d)}</span></div>
        {:else}<div class="cb mu">{prevus ? "Tous les secteurs et activités prévus sont assurés aujourd'hui." : "Aucun agent n'est prévu aujourd'hui."}</div>{/each}
      </section>
      <section class="card">
        <div class="ch"><h2>Heures à rattraper</h2><span class="sp"></span><button class="btn b3 s" onclick={() => aller('absences')}>Tout voir</button></div>
        <div style="display:grid;grid-template-columns:1fr 1fr">
          {#each [[`${Cap(lieu())} leur doit`, eux], [`Ils doivent ${auLieu()}`, nous]] as const as [t, l], i (i)}
            <div style="padding-bottom:10px;{i ? '' : 'border-right:1px solid var(--bd)'}"><p class="mu sm" style="padding:12px 20px 4px">{t}</p>
              {#each l as o (o.agent)}<button class="li" style="border:0;padding:6px 20px" onclick={() => fiche(o.agent, 'heures')}><Point id={o.agent} /><span class="t">{nomAgent(o.agent)}</span><span class:fw={!i}>{H(Math.abs(o.solde))}</span></button>{:else}<p class="mu sm" style="padding:6px 20px">Rien.</p>{/each}
            </div>
          {/each}
        </div>
      </section>
    </div>
    <section class="card">
      <div class="ch"><h2>À traiter</h2></div>
      {#each b.alertes as a, i (i)}<button class="li" onclick={() => aller(a.page)}><span class="rd {a.ton}"><Icone n="bell" /></span><div class="t"><b>{a.titre}</b><span>{a.detail}</span></div><Icone n="arrow-right" /></button>{/each}
      {#each b.contrats as c (c.agent)}<button class="li" onclick={() => fiche(c.agent)}><span class="rd warning"><Icone n="file-text" /></span><div class="t"><b>Contrat de {nomAgent(c.agent)}</b><span>Se termine le {court(c.fin)}, {c.jours ? `dans ${nb(c.jours, 'jour')}` : "aujourd'hui"}. Renouvellement à demander.</span></div><Icone n="arrow-right" /></button>{/each}
      {#each missions as m (m.id)}
        {@const n = ecart(E.ctx.jour, m.echeance)}
        <button class="li" onclick={() => ouvrir('mission', { id: m.id })}><span class="rd {n < 0 ? 'danger' : 'info'}"><Icone n="clipboard-list" /></span><div class="t"><b>{m.titre}</b><span>{m.agents.map(prenom).join(', ')}, {n < 0 ? `en retard de ${nb(-n, 'jour')}` : n ? `échéance dans ${nb(n, 'jour')}` : "échéance aujourd'hui"}</span></div><Icone n="arrow-right" /></button>
      {/each}
      {#if !b.alertes.length && !b.contrats.length && !missions.length}<div class="cb mu">Rien en attente.{#if !b.rappel}<br /><span class="sm">Le rappel renforcé des heures dues commence le {jourMois(E.ctx.reglages.rappel)}.</span>{/if}</div>{/if}
    </section>
  </div>
  <section class="card"><div class="ch"><h2>La journée</h2><span class="sp"></span><button class="btn b3 s" onclick={() => aller('planning')}>Ouvrir le planning <Icone n="arrow-right" /></button></div><div class="cb"><Frise j={b.journee} {h} /></div></section>
{/if}
