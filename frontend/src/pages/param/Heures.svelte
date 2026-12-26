<script lang="ts">
  import Icone from '../../composants/Icone.svelte'
  import { E, ouvrir } from '../../lib/etat.svelte'
  import { H } from '../../lib/outils'
  const l = $derived(E.ctx.types.filter((t) => !t.archive && (!E.etab || !t.etab || t.etab === E.etab)))
</script>

<section class="card">
  <div class="ch"><h2>À quoi correspond un 100 % ?</h2><span class="sp"></span>{#if !E.lecture}<button class="btn b2 s" onclick={() => ouvrir('type')}><Icone n="plus" />Ajouter un type</button>{/if}</div>
  <table class="tb"><thead><tr><th>Type d'agent</th><th>Heures en {E.ctx.an.libelle}</th><th>Comptées</th><th>Agents</th><th></th></tr></thead><tbody>
    {#each l as t (t.id)}<tr class={E.lecture ? '' : 'lk'} onclick={() => { if (!E.lecture) ouvrir('type', { t }) }}><td><span class="fw">{t.nom}</span>{#if E.ctx.reglages.separes && t.etab}<br /><span class="mu xs">{E.ctx.etabs.find((e) => e.id === t.etab)?.nom}</span>{/if}</td><td><b>{H(t.minutes)}</b></td><td>{t.parSem ? 'par semaine' : 'par an'}{t.contrat ? ', sous contrat' : ''}</td><td class="mu">{t.nbAgents}</td><td class="r">{#if !E.lecture}<button class="btn b3 s ic" aria-label="Modifier {t.nom}"><Icone n="pencil" /></button>{/if}</td></tr>{/each}
  </tbody></table>
  <div class="cb"><p class="hint" style="margin:0">Changez ces heures : tous les écarts se recalculent. Sur la fiche d'un agent, la quotité (80 %) ou une valeur saisie à la main ajuste ce chiffre. Les heures d'un contractuel se règlent sur son contrat.</p></div>
</section>
