<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Avatar from '../composants/Avatar.svelte'
  import Badge from '../composants/Badge.svelte'
  import Compteur from '../composants/Compteur.svelte'
  import Icone from '../composants/Icone.svelte'
  import Jauge from '../composants/Jauge.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, api, fiche, nom, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { H, court, nb } from '../lib/outils'
  let bilans = $state.raw<Map<number, app.BilanAgent> | null>(null), archives = $state(false)
  suivre(() => api.Bilans(E.ctx.an.debut, E.etab), (v) => (bilans = new Map(v.map((b) => [b.agent, b]))))
  const l = $derived(E.equipe.filter((a) => bilans?.has(a.id)))
  const sans = $derived(E.ctx.agents.filter((a) => !a.archive && !a.dansAnnee && (!E.etab || a.etab === E.etab)))
  const partis = $derived(E.ctx.agents.filter((a) => a.archive))
  const contractuels = $derived(l.filter((a) => a.sousContrat).length)
</script>

{#if archives}
  <Tete titre="Agents archivés" sous="Leurs fiches et leurs documents restent consultables"><button class="btn b2" onclick={() => (archives = false)}><Icone n="arrow-left" />Retour aux agents</button></Tete>
  <section class="card">
    {#each partis as a (a.id)}<button class="li" onclick={() => fiche(a.id)}><Avatar {a} /><div class="t"><b>{nom(a)}</b><span>{a.fonction}{a.depart ? `${a.fonction ? ', ' : ''}parti le ${court(a.depart)}` : ''}</span></div><Icone n="chevron-right" /></button>
    {:else}<div class="vide"><Icone n="archive" />Aucun agent archivé.</div>{/each}
  </section>
{:else}
  <Tete titre="Agents" sous="{nb(l.length, 'agent')} en {E.ctx.an.libelle}{contractuels ? `, dont ${nb(contractuels, 'contractuel')}` : ''}">
    {#if partis.length}<button class="btn b3" onclick={() => (archives = true)}><Icone n="archive" />Agents archivés ({partis.length})</button>{/if}
    {#if !E.lecture}<button class="btn b1" onclick={() => ouvrir('agent')}><Icone n="plus" />Ajouter un agent</button>{/if}
  </Tete>
  <section class="card" style="overflow:hidden">
    {#if l.length}
      <table class="tb">
        <thead><tr><th>Agent</th><th>Fonction</th><th>Statut</th><th>Secteurs</th><th class="r">Par semaine</th><th style="width:210px">Heures de l'année</th><th>Compteur</th></tr></thead>
        <tbody>
          {#each l as a (a.id)}
            {@const b = bilans!.get(a.id)!}
            <tr class="lk" style={a.enPoste ? '' : 'opacity:.6'} onclick={() => fiche(a.id)}>
              <td><button class="row nowrap"><Avatar {a} /><span class="fw nw">{nom(a)}</span></button></td>
              <td class="mu">{a.fonction}</td>
              <td><Badge t={a.typeNom + (!a.sousContrat && a.quotite !== 100 && !a.aManuel ? ` ${a.quotite} %` : '')} k={a.sousContrat ? 'primary' : 'neutral'} />
                {#if a.sousContrat}<div class="mu xs" style="margin-top:3px">{!a.contratFin ? 'Contrat à saisir' : !a.enPoste ? 'Hors contrat' : a.remplace ? 'Remplace ' + nomAgent(a.remplace) : 'Poste vacant'}</div>{/if}</td>
              <td>{#each b.secteurs as s (s)}{@const x = E.secteurs.get(s)}{#if x}<span class="chip" title={x.nom} style="margin:1px 4px 1px 0">{x.code}</span>{/if}{:else}<span class="mu">Aucun</span>{/each}</td>
              <td class="r nw">{b.bilan.semaine ? H(b.bilan.semaine) : 'À saisir'}</td>
              <td>{#if b.bilan.aDu && b.bilan.du && !a.sousContrat}<Jauge b={b.bilan} />{:else if b.bilan.contratHebdo}<span class="mu sm">{H(b.bilan.contratHebdo)} par semaine au contrat</span>{/if}</td>
              <td><Compteur m={b.bilan.solde} /></td>
            </tr>
          {/each}
        </tbody>
      </table>
    {:else if bilans}<div class="vide"><Icone n="users" />Aucun agent en {E.ctx.an.libelle}.{#if !E.lecture}<button class="btn b1" onclick={() => ouvrir('agent')}><Icone n="plus" />Ajouter un agent</button>{/if}</div>{/if}
  </section>
  {#if sans.length}
    <section class="card" style="margin-top:18px">
      <div class="ch"><h2>Sans contrat en {E.ctx.an.libelle}</h2><span class="sp"></span><span class="mu sm">Ils ne sont pas prévus cette année-là</span></div>
      {#each sans as a (a.id)}<button class="li" onclick={() => fiche(a.id)}><Avatar {a} /><div class="t"><b>{nom(a)}</b><span>{a.fonction}</span></div><span class="mu sm">Saisir un nouveau contrat, ou archiver</span><Icone n="chevron-right" /></button>{/each}
    </section>
  {/if}
{/if}
