<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Point from '../composants/Point.svelte'
  import TableMouvements from '../composants/TableMouvements.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, api, fiche, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { H, court, nb } from '../lib/outils'
  let a = $state.raw<app.Absences | null>(null)
  suivre(() => api.Absences(E.ctx.an.debut, E.etab), (v) => (a = v))
  const cs = $derived((a?.compteurs ?? []).filter((c) => E.equipe.some((x) => x.id === c.agent) || c.solde).sort((x, y) => y.solde - x.solde))
  const mx = $derived(Math.max(60, ...cs.map((c) => Math.abs(c.solde))))
</script>

<Tete titre="Absences et rattrapages" sous="Les absences ne figurent jamais sur les plannings remis aux agents">
  {#if !E.lecture}
    <button class="btn b2" onclick={() => ouvrir('plus')}><Icone n="plus" />Heures en plus</button>
    <button class="btn b1" onclick={() => ouvrir('absence')}><Icone n="user-x" />Saisir une absence</button>
  {/if}
</Tete>
{#if a}
  <div class="g gabs">
    <section class="card">
      <div class="ch"><h2>Compteurs</h2><span class="sp"></span><span class="mu xs">{a.jours >= 0 ? `Remise à zéro dans ${nb(a.jours, 'jour')}` : `Soldes au ${court(a.fin)}`}</span></div>
      {#each cs as c (c.agent)}
        <button class="li" style="padding:8px 20px" onclick={() => fiche(c.agent, 'heures')}>
          <Point id={c.agent} /><span style="width:122px;overflow:hidden;text-overflow:ellipsis" class="nw">{nomAgent(c.agent)}</span>
          <span style="flex:1;position:relative;height:14px"><span style="position:absolute;left:50%;top:-3px;bottom:-3px;width:1px;background:var(--bd)"></span>{#if c.solde}<span style="position:absolute;top:2px;height:10px;border-radius:3px;background:var(--{c.solde > 0 ? 'in' : 'wa'});{c.solde > 0 ? 'left' : 'right'}:calc(50% + 1px);width:{(Math.abs(c.solde) / mx) * 48}%"></span>{/if}</span>
          <span class="nw r sm" style="width:122px">{#if c.solde}{c.solde > 0 ? 'On lui doit' : 'Doit'} <b>{H(Math.abs(c.solde))}</b>{:else}<span class="mu">À jour</span>{/if}</span>
        </button>
      {:else}<div class="vide"><Icone n="users" />Aucun agent pour cette année.</div>{/each}
    </section>
    <section class="card" style="overflow:hidden"><div class="ch"><h2>Mouvements de l'année</h2><span class="sp"></span>{#if !E.lecture}<span class="mu xs">Cliquez sur une ligne pour la corriger</span>{/if}</div><TableMouvements l={a.mouvements} /></section>
  </div>
{/if}
