<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Coef from '../composants/Coef.svelte'
  import Heure from '../composants/Heure.svelte'
  import Modale from '../composants/Modale.svelte'
  import Point from '../composants/Point.svelte'
  import { E, api, apercevoir, fermer, nom, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { H, coefTexte, court, plusJours } from '../lib/outils'

  let { id = 0, agent = 0 }: { id?: number; agent?: number } = $props()
  // svelte-ignore state_referenced_locally
  const avant = E.ctx.missions.find((m) => m.id === id)
  const fin = (a: string, b: string) => (a < b ? a : b)
  // svelte-ignore state_referenced_locally
  let m = $state(avant ? { ...avant, agents: [...avant.agents] } : { id: 0, titre: '', detail: '', debut: E.ctx.ref, echeance: fin(plusJours(E.ctx.ref, 14), E.ctx.an.fin), frequence: '', temps: '', libre: '', rattrapage: false, coef: 100, signataire: E.ctx.signataires[0]?.id ?? 0, etab: E.etab, agents: agent ? [agent] : ([] as number[]) })
  let precis = $state((avant?.h1 ?? -1) >= 0), h1 = $state(avant && avant.h1 >= 0 ? avant.h1 : 1020), h2 = $state(avant && avant.h1 >= 0 ? avant.h2 : 1200)
  const agents = $derived(E.ctx.agents.filter((a) => E.equipe.includes(a) || avant?.agents.includes(a.id)))
  const saisie = $derived(metier.Mission.createFrom({ ...m, agents: [...m.agents], notes: [], h1: precis ? h1 : -1, h2: precis ? h2 : -1 }))
  let s = $state.raw<app.Simulation | null>(null), cree = 0
  suivre(() => api.SimulerMission(saisie), (v) => (s = v))
  const erreur = $derived(precis && h2 <= h1 ? "L'heure de fin doit être après l'heure de début." : m.echeance < m.debut ? "L'échéance est avant le début." : '')
</script>

<Modale titre={id ? 'Modifier la mission' : 'Nouvelle mission'} large ok={id ? 'Enregistrer' : "Enregistrer et voir l'ordre de mission"} bloque={!m.titre.trim() || !m.agents.length || !!erreur || (m.rattrapage && m.coef < 0)}
  faire={async () => { cree = await api.SauverMission(saisie) }} bien="Mission enregistrée, ordre de mission rangé dans les documents"
  apres={() => { if (id) ouvrir('mission', { id }); else void apercevoir({ genre: 'mission', mission: cree }) }} onfermer={fermer}>
  <label class="f"><span>Intitulé</span><input bind:value={m.titre} placeholder="Fixer les bancs dans la cour" /></label>
  <label class="f"><span>Détail</span><textarea rows="3" bind:value={m.detail} placeholder="Ce qu'il faut faire, où, comment"></textarea></label>
  <fieldset>
    <legend>Agents <span class="mu" style="font-weight:400">(un seul ordre de mission pour tous)</span></legend>
    <div class="coches">{#each agents as a (a.id)}<label class="ck"><input type="checkbox" value={a.id} bind:group={m.agents} /><Point id={a.id} />{nom(a)}</label>{/each}</div>
  </fieldset>
  <div class="deux">
    <label class="f"><span>Début</span><input type="date" bind:value={m.debut} /></label>
    <label class="f"><span>Échéance</span><input type="date" bind:value={m.echeance} min={m.debut} /></label>
    <label class="f"><span>Fréquence</span><input bind:value={m.frequence} placeholder="2 fois par semaine" /></label>
    <label class="f"><span>Temps prévu</span><input bind:value={m.temps} placeholder="30 min par trajet" /></label>
  </div>
  <label class="f"><span>Champ libre</span><input bind:value={m.libre} placeholder="Véhicule, matériel, consignes" /></label>
  {#if E.ctx.signataires.length}
    <label class="f"><span>Signataire</span><select bind:value={m.signataire}>{#each E.ctx.signataires as x (x.id)}<option value={x.id}>{x.nom}, {x.fonction.toLowerCase()}</option>{/each}</select></label>
  {:else}<p class="mu sm">Aucun signataire enregistré. La liste se remplit dans les paramètres.</p>{/if}
  <div>
    <label class="ck"><input type="checkbox" bind:checked={precis} />Horaires précis</label>
    {#if precis}<div class="deux" style="margin-top:12px"><Heure l="De" bind:valeur={h1} /><Heure l="À" bind:valeur={h2} /></div>{/if}
  </div>
  <label class="ck"><input type="checkbox" bind:checked={m.rattrapage} />Donne droit à un rattrapage d'heures</label>
  {#if m.rattrapage}<Coef bind:valeur={m.coef} />{/if}
  {#if erreur}<Alerte k="danger">{erreur}</Alerte>
  {:else if precis && s?.gains.length}
    <Alerte k="warning"><b>En dehors des horaires de travail le {court(m.debut)}</b><br />{#each s.gains as g (g.agent)}{nomAgent(g.agent)} : {H(g.minutes)} de plus{#if m.rattrapage && m.coef > 0 && m.coef !== 100}, comptées {H(g.comptees)} (× {coefTexte(m.coef)}){/if}<br />{/each}{m.rattrapage ? "Ces heures s'ajouteront au compteur quand la mission sera réalisée." : 'Cochez « Donne droit à un rattrapage » pour les compter.'}</Alerte>
  {/if}
  {#if m.rattrapage && !precis}<Alerte k="warning">Sans horaires précis, aucune heure ne peut être comptée.</Alerte>{/if}
  {#if !m.rattrapage}<p class="mu sm">Mention sur l'ordre de mission : « {E.ctx.mention} »</p>{/if}
</Modale>
