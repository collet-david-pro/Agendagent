<script lang="ts">
  import Badge from '../composants/Badge.svelte'
  import Choix from '../composants/Choix.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import Point from '../composants/Point.svelte'
  import { E, agir, api, apercevoir, demander, dire, fermer, nomAgent, ouvrir, prenom, voirDocument } from '../lib/etat.svelte'
  import { ETATS, etatMission } from '../lib/missions'
  import { H, T, coefTexte, court } from '../lib/outils'

  let { id }: { id: number } = $props()
  const m = $derived(E.ctx.missions.find((m) => m.id === id))
  const et = $derived(m && etatMission(m))
  let note = $state('')

  async function etat(v: string) {
    let n = 0
    if ((await agir(async () => { n = await api.EtatMission(id, v) })) && n) dire(`Mission réalisée : ${H(n)} ajoutées aux compteurs`)
  }
  async function noter() {
    if (note.trim() && (await agir(() => api.AjouterNote(id, note)))) note = ''
  }
  async function supprimer() {
    if (await demander('Supprimer la mission', `« ${m!.titre} », son suivi et ses ordres de mission seront effacés. Pour garder une trace, choisissez plutôt « Annulée ».`, 'Supprimer') && (await agir(() => api.SupprimerMission(id), 'Mission supprimée'))) fermer()
  }
</script>

{#if m}
  <Modale titre="Mission n° {m.numero}" gauche={E.lecture ? undefined : cote}>
    <div><p style="font-size:18px;font-weight:600">{m.titre}</p>{#if m.detail}<p class="mu" style="margin-top:4px;white-space:pre-line">{m.detail}</p>{/if}</div>
    <div class="row" style="gap:6px 14px">{#each m.agents as a (a)}<span class="row" style="gap:6px"><Point id={a} />{nomAgent(a)}</span>{/each}</div>
    <dl class="dl">
      <dt>Début</dt><dd>{court(m.debut)}</dd>
      <dt>Échéance</dt><dd>{court(m.echeance)} {#if m.retard}<Badge t="En retard" k="danger" i="triangle-alert" />{/if}</dd>
      {#if m.h1 >= 0}<dt>Horaires</dt><dd>De {T(m.h1)} à {T(m.h2)}</dd>{/if}
      {#if m.frequence}<dt>Fréquence</dt><dd>{m.frequence}</dd>{/if}
      <dt>Temps prévu</dt><dd>{m.temps || 'Non précisé'}</dd>
      {#if m.libre}<dt>Précisions</dt><dd>{m.libre}</dd>{/if}
      <dt>Rattrapage</dt><dd>{m.rattrapage ? 'Oui' + (m.gains.length ? ', ' + m.gains.map((g) => prenom(g.agent) + ' ' + H(g.comptees)).join(', ') + (m.coef !== 100 ? `, coefficient ${coefTexte(m.coef)} compris` : '') : ', aucune heure hors emploi du temps') : 'Non, sur le temps de travail'}</dd>
      <dt>Signature</dt><dd>{#if m.signe}<button type="button" class="lien" onclick={() => voirDocument(m.signe)}>Exemplaire signé</button>{:else}Pas encore rangé{#if !E.lecture}{' · '}<button type="button" class="lien" onclick={() => ouvrir('document', { genre: 'mission', mission: m.id })}>Ajouter le scan signé</button>{/if}{/if}</dd>
    </dl>
    <div>
      <p class="fw sm" style="margin-bottom:8px">Où en est-elle ?</p>
      {#if E.lecture}<Badge t={et!.t} k={et!.k} />{:else}<Choix nom="État" options={ETATS} valeur={m.etat} onchange={etat} />{/if}
    </div>
    <div>
      <p class="fw sm" style="margin-bottom:6px">Suivi</p>
      {#each m.notes as n (n.id)}
        <div class="row nowrap sm haut" style="margin-bottom:4px"><span class="mu">{court(n.date)}</span><span class="sp">{n.texte}</span>{#if !E.lecture}<button type="button" class="btn b3 s ic" style="height:20px" aria-label="Supprimer la note" onclick={() => agir(() => api.SupprimerNote(n.id))}><Icone n="x" taille={13} /></button>{/if}</div>
      {:else}<p class="mu sm">Aucune note.</p>{/each}
      {#if !E.lecture}<div class="row nowrap" style="margin-top:8px"><input bind:value={note} placeholder="Ajouter une note" aria-label="Note" onkeydown={(e) => { if (e.key === 'Enter') { e.preventDefault(); void noter() } }} /><button type="button" class="btn b2" disabled={!note.trim()} onclick={noter}>Ajouter</button></div>{/if}
    </div>
    <div><button type="button" class="btn b1" data-premier onclick={() => apercevoir({ genre: 'mission', mission: m.id })}><Icone n="file-text" />Voir l'ordre de mission</button></div>
  </Modale>
{/if}
{#snippet cote()}
  <button type="button" class="btn b2" onclick={() => ouvrir('missionSaisie', { id })}><Icone n="pencil" />Modifier</button>
  <button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>
{/snippet}
