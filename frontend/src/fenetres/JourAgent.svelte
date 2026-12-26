<script lang="ts">
  import { app, metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Heure from '../composants/Heure.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, fermer, nomAgent, ouvrir, suivre } from '../lib/etat.svelte'
  import { comptee, type Plage } from '../lib/journee'
  import { H, T, long } from '../lib/outils'

  let { agent, x, modifie = false, info = '' }: { agent: number; x: string; modifie?: boolean; info?: string } = $props()
  let l = $state<{ d: number; f: number; act: number; reste: Plage }[]>([]), absences = $state.raw<app.Interruption[]>([]), pret = $state(false)
  suivre(() => api.PlagesDuJour(agent, x), (v) => {
    absences = v.absences
    if (pret) return // la saisie commencée est gardée
    l = v.plages.map((p) => ({ d: p.d, f: p.f, act: p.act, reste: p }))
    pret = true
  })
  const fin = (p: { d: number; f: number }) => (p.f % 1440 <= p.d % 1440 ? (p.f % 1440) + 1440 : p.f % 1440)
  const plages = $derived(l.map((p) => metier.Plage.createFrom({ ...p.reste, d: p.d % 1440, f: fin(p), act: p.act })))
  const total = $derived(plages.filter(comptee).reduce((s, p) => s + p.f - p.d, 0))
  function ajouter() {
    const d = l.length ? Math.min(1380, fin(l[l.length - 1])) : 480
    l = [...l, { d, f: d + 60, act: E.ctx.activites.find((a) => !a.archivee)!.id, reste: { etab: 0, sect: [], poste: '' } as unknown as Plage }]
  }
</script>

<Modale titre={`${nomAgent(agent)}, ${long(x)}`} large ok={E.lecture ? '' : 'Enregistrer ce jour'} bloque={!pret} faire={() => api.SauverJourAgent(agent, x, plages, false)} bien="Ce jour est modifié, la semaine type ne change pas" gauche={E.lecture ? undefined : cote}>
  {#each absences as b, i (i)}<Alerte k="warning" i="user-x">Absence : {b.type}{b.d >= 0 ? `, de ${T(b.d)} à ${T(b.f)}` : ''}, {b.rattrapage ? 'avec' : 'sans'} rattrapage</Alerte>{/each}
  <p class="mu sm">{info ? info + '. ' : ''}{modifie ? 'Ce jour a déjà des horaires particuliers.' : "Les horaires changent pour ce jour uniquement. La semaine type ne bouge pas."}</p>
  {#each l as p, i (i)}
    <div style="display:grid;grid-template-columns:120px 120px 1fr 36px;gap:12px;align-items:center">
      <Heure nom="Début" bind:valeur={p.d} /><Heure nom="Fin" bind:valeur={p.f} />
      <select bind:value={p.act} aria-label="Activité">{#each E.ctx.activites.filter((a) => !a.archivee || a.id === p.act) as a (a.id)}<option value={a.id}>{a.nom}{p.act === a.id && p.reste.sect.length ? `, ${p.reste.sect.map((s) => E.secteurs.get(s)?.code).filter(Boolean).join(' + ')}` : ''}</option>{/each}</select>
      <button type="button" class="btn b3 ic" aria-label="Retirer cette plage" onclick={() => (l = l.filter((_, k) => k !== i))}><Icone n="trash" /></button>
    </div>
  {:else}{#if pret}<p class="mu">Aucun horaire ce jour-là.</p>{/if}{/each}
  {#if !E.lecture}<div class="row"><button type="button" class="btn b2 s" onclick={ajouter}><Icone n="plus" />Ajouter une plage</button><span class="sp"></span><span class="mu sm">Total compté : {H(total)}</span></div>{/if}
</Modale>
{#snippet cote()}
  <button type="button" class="btn b2" onclick={() => ouvrir('absence', { agent, jour: x })}><Icone n="user-x" />Absence</button>
  {#if modifie}<button type="button" class="btn b3" onclick={async () => { if (await agir(() => api.SauverJourAgent(agent, x, [], true), 'Retour à la semaine type')) fermer() }}>Revenir à la semaine type</button>{/if}
{/snippet}
