<script lang="ts">
  import { untrack } from 'svelte'
  import { metier } from '../../lib/wailsjs/go/models'
  import Badge from '../../composants/Badge.svelte'
  import Icone from '../../composants/Icone.svelte'
  import { E, agir, api, demander, dire, maj, ouvrir, rate } from '../../lib/etat.svelte'
  import { nb } from '../../lib/outils'
  let choisi = $state(E.etab || E.ctx.etabs[0].id)
  const source = $derived(E.ctx.etabs.find((e) => e.id === choisi) ?? E.ctx.etabs[0])
  // svelte-ignore state_referenced_locally
  let e = $state({ ...source }), v = $state(0)
  // Une synchronisation en arrière-plan ne doit pas effacer une saisie en cours.
  const cle = (x: typeof source) => JSON.stringify({ ...x, synchroLe: '' })
  const garde = $derived(cle(source))
  $effect(() => { void garde; e = untrack(() => ({ ...source })) })
  const change = $derived(cle(e as typeof source) !== garde)
  const agents = (id: number) => E.ctx.agents.filter((a) => a.etab === id && !a.archive).length
  async function sauver() {
    const autre = e.academie !== source.academie
    if ((await agir(() => api.SauverEtab(metier.Etablissement.createFrom(e)), 'Établissement enregistré')) && autre) api.Synchroniser(false).then((m) => { if (m) { dire(m); void maj() } }, rate)
  }
  async function logo(coll: boolean) {
    try { if (await api.ChoisirLogo(source.id, coll)) { v++; dire('Logo enregistré') } } catch (x) { rate(x) }
  }
  async function retirer(coll: boolean) {
    if (await agir(() => api.RetirerLogo(source.id, coll), 'Logo retiré')) v++
  }
  async function supprimer(id: number, nom: string) {
    if (await demander("Supprimer l'établissement", `« ${nom} », ses bâtiments, ses secteurs et son calendrier seront effacés.`, 'Supprimer') && (await agir(() => api.SupprimerEtab(id), 'Établissement supprimé'))) choisi = E.ctx.etabs[0].id
  }
</script>

{#snippet image(coll: boolean, t: string)}
  <div style="display:grid;gap:6px;justify-items:start">
    <span class="sm fw">{t}</span>
    {#key source.id + '-' + v}
      <div class="row"><img class="logoimg" src="/logo/{source.id}/{+coll}?v={v}" alt={t} onerror={(x) => { const i = x.currentTarget as HTMLElement; i.hidden = true; (i.nextElementSibling as HTMLElement).hidden = false; (i.parentElement!.querySelector('[data-retirer]') as HTMLElement).hidden = true }} /><span class="lgo" hidden>Logo provisoire</span>
      <button type="button" class="btn b2 s" onclick={() => logo(coll)}>Choisir</button><button type="button" class="btn b3 s ic" data-retirer aria-label="Retirer : {t}" onclick={() => retirer(coll)}><Icone n="trash" /></button></div>
    {/key}
  </div>
{/snippet}

<div class="g g2 ab">
  <form class="card" onsubmit={(x) => { x.preventDefault(); void sauver() }}>
    <div class="ch"><h2>{source.nom}</h2></div>
    <div class="cb g">
      <div class="deux"><label class="f"><span>Nom</span><input bind:value={e.nom} /></label>
        <label class="f"><span>Type</span><select bind:value={e.genre}><option value="collège">Collège</option><option value="lycée">Lycée</option><option value="cité scolaire">Cité scolaire</option><option value="autre lieu">Autre lieu</option></select></label></div>
      <label class="f"><span>Adresse complète</span><input bind:value={e.adresse} /></label>
      <div class="deux"><label class="f"><span>Ville</span><input bind:value={e.ville} /><p class="hint">Pour « Fait à… » sur les ordres de mission.</p></label>
        <label class="f"><span>Académie</span><select bind:value={e.academie}><option value="">Choisir…</option>{#each E.ctx.academies as a (a.nom)}<option value={a.nom}>{a.nom}{a.zone.startsWith('zone') ? ` (${a.zone})` : ''}</option>{/each}</select><p class="hint">Elle détermine les dates de vacances.</p></label>
        <label class="f"><span>Chef d'établissement</span><input bind:value={e.chef} placeholder="Mme Claire Fontaine, principale" /></label>
        <label class="f"><span>Secrétaire général</span><input bind:value={e.secretaire} placeholder="M. Alain Verdier, secrétaire général" /></label></div>
      <label class="f"><span>Collectivité</span><input bind:value={e.collectivite} placeholder="Conseil départemental" /></label>
      <div class="row" style="gap:28px">{@render image(false, "Logo de l'établissement")}{@render image(true, 'Logo de la collectivité')}</div>
      <div class="row"><button class="btn b1" disabled={!change || !e.nom.trim()}>Enregistrer</button>{#if change}<button type="button" class="btn b3" onclick={() => (e = { ...source })}>Annuler</button>{/if}</div>
    </div>
  </form>
  <div class="g">
    <section class="card">
      <div class="ch"><h2>{E.plusieurs ? 'Établissements' : 'Autres établissements'}</h2></div>
      {#if E.plusieurs}
        {#each E.ctx.etabs as x (x.id)}<div class="li"><span class="rd neutral"><Icone n="school" /></span><div class="t"><b>{x.nom}</b><span>{nb(agents(x.id), 'agent')}</span></div>{#if x.id === source.id}<Badge t="Affiché" k="primary" />{:else}<button class="btn b2 s" onclick={() => (choisi = x.id)}>Ouvrir</button>{/if}<button class="btn b3 s ic" aria-label="Supprimer {x.nom}" onclick={() => supprimer(x.id, x.nom)}><Icone n="trash" /></button></div>{/each}
      {:else}<div class="cb" style="padding-bottom:0"><p class="mu sm">Utile si vos agents se partagent entre plusieurs lieux. Avec un seul établissement, rien ne change à l'écran.</p></div>{/if}
      <div class="cb"><button class="btn b2" onclick={() => ouvrir('etab')}><Icone n="plus" />Ajouter un établissement</button></div>
    </section>
    {#if E.plusieurs}<section class="card"><div class="cb"><label class="ck"><input type="checkbox" checked={E.ctx.reglages.separes} onchange={(x) => agir(() => api.SauverReglage('separes', x.currentTarget.checked ? '1' : ''))} />Réglages séparés pour chaque établissement</label><p class="hint">Par défaut, les types d'agents, les heures et les activités sont communs à tous. Cochez pour en réserver certains à un établissement, depuis leur fenêtre de modification.</p></div></section>{/if}
  </div>
</div>
