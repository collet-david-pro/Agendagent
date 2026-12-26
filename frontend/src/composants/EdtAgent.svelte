<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from './Alerte.svelte'
  import Badge from './Badge.svelte'
  import Choix from './Choix.svelte'
  import Grille from './Grille.svelte'
  import Icone from './Icone.svelte'
  import { E, agir, api, demander, ouvrir, suivre } from '../lib/etat.svelte'
  import type { Plage } from '../lib/journee'
  import { Cap, H, JOURS, T, court, moyen, signe } from '../lib/outils'

  let { agent }: { agent: number } = $props()
  let h = $state.raw<app.Horaires | null>(null), mode = $state('std'), we = $state(false), effet = $state(''), pour = 0
  suivre(() => {
    // Un autre agent ou une autre année : la date d'effet est de nouveau proposée.
    // « effet » est lu en premier, pour que l'écran suive toujours la date choisie.
    const x = effet, e = x >= E.ctx.an.debut && x <= E.ctx.an.fin && pour === agent ? x : ''
    return api.Horaires(agent, E.ctx.an.debut, e)
  }, (v) => { h = v; pour = agent; if (effet !== v.effet) effet = v.effet })

  const perm = $derived(mode === 'perm')
  const jours = $derived<Plage[][]>(!h ? [] : perm ? [h.perm] : h.semaine)
  const b = $derived(h?.bilan)
  const pauses = $derived(h ? h.pauses.slice(0, 7).filter(Boolean).length : 0)
  const sauver = (l: Plage[][]) => api.SauverHoraires(agent, h!.effet, (perm ? h!.semaine : l) as any, (perm ? l[0] : h!.perm).map((p) => metier.Plage.createFrom(p)))
  const plage = (j: number, i: number, p: Partial<Plage>) => ouvrir('plage', { agent, jours, perm, j, i, plage: p, sauver })
  const depasse = $derived([...new Map((h?.depassements ?? []).map((x) => [x.jour, x])).values()])
  const nomJour = (j: number) => (j > 6 ? 'Permanence' : Cap(JOURS[j]))
  const contrat = $derived(E.agents.get(agent)?.sousContrat)

  async function retirer(d: string) {
    if (await demander('Supprimer cette version', `Les horaires saisis à partir du ${moyen(d)} seront effacés. Ceux d'avant s'appliqueront de nouveau.`, 'Supprimer') && (await agir(() => api.SupprimerVersion(agent, d), 'Version supprimée'))) effet = ''
  }
</script>

{#if h && b}
  <div class="row mb" style="gap:14px">
    <Choix nom="Type de journée" options={[['std', 'Journées classiques'], ['perm', 'Permanences']]} bind:valeur={mode} />
    {#if !perm}<label class="ck"><input type="checkbox" bind:checked={we} />Samedi et dimanche</label>{/if}
    <span class="sp"></span>
    {#if !E.lecture}
      <span class="mu sm">Cliquez sur une plage, ou tirez dans le vide pour en créer une</span>
      <button class="btn b2 s" onclick={() => plage(0, -1, { d: 480, f: 540 })}><Icone n="plus" />Ajouter une plage</button>
    {/if}
  </div>
  <div class="g ab" style="grid-template-columns:minmax(0,1fr) 290px">
    <section class="card" style="overflow:hidden"><Grille {agent} {jours} {perm} {we} lecture={E.lecture} onplage={(j, i) => plage(j, i, jours[j][i])} oncreer={(j, d, f) => plage(j, -1, { d, f })} /></section>
    <div class="g">
      {#if depasse.length}
        <Alerte k="warning"><b>Dépasse les horaires d'ouverture</b><br /><span class="mu">{#if depasse.length > 2}{depasse.length} jours concernés{:else}{#each depasse as x (x.jour)}{nomJour(x.jour)} : de {T(x.d)} à {T(x.f)}<br />{/each}{/if}</span></Alerte>
      {/if}
      <section class="card"><div class="ch"><h2>Heures</h2></div><div class="cb">
        <dl class="dl" style="grid-template-columns:1fr auto">
          <dt>Semaine classique</dt><dd><b>{H(b.semaine)}</b></dd>
          <dt>Journée de permanence</dt><dd><b>{H(b.permanence)}</b></dd>
          <dt>Prévues sur l'année</dt><dd><b>{H(b.prevu)}</b></dd>
          {#if b.aDu}<dt>À faire</dt><dd>{H(b.du)}</dd><dt>Écart</dt><dd style="font-weight:600;color:var(--{Math.abs(b.prevu - b.du) > 600 ? 'wa' : 'ok'})">{signe(b.prevu - b.du)}</dd>{/if}
          {#if b.contratHebdo}<dt>Au contrat</dt><dd>{H(b.contratHebdo)} par semaine</dd>{/if}
        </dl>
        {#if b.contratHebdo && b.semaine !== b.contratHebdo}<p style="margin-top:10px"><Badge t="Écart de {signe(b.semaine - b.contratHebdo)} avec le contrat" k="warning" /></p>{/if}
        {#if contrat && !b.contratHebdo}<p class="hint">Aucun contrat saisi pour cette année : aucune heure n'est comptée.</p>{/if}
      </div></section>
      <section class="card"><div class="cb" style="display:grid;gap:10px">
        {#if E.ctx.pause.active}<div class="row nowrap haut"><Icone n="coffee" /><p class="sm">{#if pauses}<b>{E.ctx.pause.minutes} minutes de pause incluses</b> les jours de {H(E.ctx.pause.seuil)} ou plus. Comptées dans les heures.{:else}Pas de pause obligatoire : aucune journée de {H(E.ctx.pause.seuil)} ou plus.{/if}</p></div>{/if}
        <div class="row mu nowrap haut"><Icone n="utensils" /><p class="sm">Les repas ne sont pas comptés.</p></div>
      </div></section>
      <section class="card"><div class="cb" style="display:grid;gap:12px">
        {#if !E.lecture}
          <label class="f"><span>Les changements s'appliquent à partir du</span><input type="date" bind:value={effet} min={E.ctx.an.debut} max={E.ctx.an.fin} /><p class="hint">{h.version === h.effet ? 'Vous corrigez les horaires en vigueur depuis ce jour.' : 'Ce qui précède cette date ne bouge pas.'}</p></label>
        {/if}
        {#if h.versions.length > 1 || (h.versions.length && h.version !== h.effet)}
          <div><p class="fw sm" style="margin-bottom:6px">Horaires de l'année</p>
            {#each h.versions as v, i (v)}
              <div class="row nowrap sm"><button class="sp" style={v === h.version ? 'font-weight:600' : ''} onclick={() => (effet = v < E.ctx.an.debut ? E.ctx.an.debut : v)}>Depuis le {court(v)}</button>{#if v === h.version}<Badge t="Affichés" k="primary" />{/if}{#if !E.lecture && i > 0}<button class="btn b3 s ic" aria-label="Supprimer la version du {court(v)}" onclick={() => retirer(v)}><Icone n="trash" /></button>{/if}</div>
            {/each}
          </div>
        {/if}
        {#if !E.lecture && E.equipe.length > 1}<button class="btn b2 s" onclick={() => ouvrir('copier', { agent, effet: h!.effet })}><Icone n="copy" />Copier celui d'un autre agent</button>{/if}
      </div></section>
    </div>
  </div>
{/if}
