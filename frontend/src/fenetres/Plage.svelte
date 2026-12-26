<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Heure from '../composants/Heure.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, auLieu, duLieu, fermer } from '../lib/etat.svelte'
  import type { Plage } from '../lib/journee'
  import { Cap, H, JOURS, T } from '../lib/outils'

  // jours : les sept listes de la semaine, ou une seule en permanence.
  type P = { agent: number; jours: Plage[][]; perm: boolean; j: number; i: number; plage: Partial<Plage>; sauver: (l: Plage[][]) => Promise<unknown> }
  let { agent, jours, perm, j, i, plage, sauver }: P = $props()

  // svelte-ignore state_referenced_locally
  const a = E.agents.get(agent)!
  const utiles = $derived(E.ctx.activites.filter((x) => x.id === plage.act || (!x.archivee && (!E.ctx.reglages.separes || !x.etab || x.etab === (etab || a.etab)))))
  // svelte-ignore state_referenced_locally
  let d = $state(plage.d!), f = $state(plage.f!), etab = $state(plage.etab || a.etab), sect = $state([...(plage.sect ?? [])]), poste = $state(plage.poste ?? '')
  // svelte-ignore state_referenced_locally
  let act = $state(plage.act || E.ctx.activites.find((x) => !x.archivee)?.id || 0)
  let aussi = $state<number[]>([])

  const activite = $derived(E.activites.get(act))
  const hors = $derived(activite?.genre === 'repas' || activite?.genre === 'exterieur')
  const secteurs = $derived(E.ctx.secteurs.filter((s) => s.etab === etab))
  const debut = $derived(d % 1440), fin = $derived(f % 1440 <= debut ? (f % 1440) + 1440 : f % 1440)
  const e = $derived(E.ctx.etabs.find((x) => x.id === etab))
  const o = $derived.by(() => {
    const l = (e?.jours ?? []).filter((x) => x.ouvert)
    return perm ? { ouvert: true, min: Math.min(1440, ...l.map((x) => x.min)), max: Math.max(0, ...l.map((x) => x.max)) } : e?.jours[j]
  })
  const croise = $derived(jours[j].some((q, k) => k !== i && q.d < fin && q.f > debut))
  const depasse = $derived(activite?.genre !== 'exterieur' && o && (!o.ouvert || debut < o.min || fin > o.max))

  const enreg = (retirer = false) => {
    const p = { d: debut, f: fin, act, etab: etab === a.etab ? 0 : etab, sect: hors ? [] : sect.filter((s) => secteurs.some((x) => x.id === s)), poste: activite?.genre === 'restauration' ? poste : '' } as Plage
    const vieux = jours[j][i]
    const l = jours.map((x) => [...x])
    if (i >= 0) l[j].splice(i, 1)
    if (!retirer) {
      l[j].push(p)
      // Ailleurs, la plage remplace celle d'avant et ce qu'elle recouvre.
      for (const k of aussi) l[k] = [...l[k].filter((q) => !(vieux && q.d === vieux.d && q.f === vieux.f) && !(q.d < fin && q.f > debut)), metier.Plage.createFrom({ ...p, sect: [...p.sect] })]
    }
    for (const x of l) x.sort((u, v) => u.d - v.d)
    return sauver(l)
  }
  const basculer = (id: number) => (sect = sect.includes(id) ? sect.filter((s) => s !== id) : [...sect, id])
</script>

<Modale titre={`${i < 0 ? 'Nouvelle plage' : 'Modifier la plage'}, ${perm ? 'permanence' : JOURS[j]}`} ok="Enregistrer" bloque={croise || !act} faire={() => enreg()} bien="Emploi du temps enregistré, heures recalculées" gauche={i < 0 ? undefined : retirer}>
  <div class="deux"><Heure l="Début" bind:valeur={d} /><Heure l="Fin" bind:valeur={f} /></div>
  <label class="f"><span>Activité</span><select bind:value={act}>{#each utiles as x (x.id)}<option value={x.id}>{x.nom}</option>{/each}</select></label>
  {#if E.plusieurs && activite?.genre !== 'exterieur'}
    <label class="f"><span>Établissement</span><select bind:value={etab}>{#each E.ctx.etabs as x (x.id)}<option value={x.id}>{x.nom}</option>{/each}</select></label>
  {/if}
  {#if !hors}
    <fieldset>
      <legend>Secteurs</legend>
      {#if secteurs.length}
        <div class="coches d">{#each secteurs as s (s.id)}<label class="ck"><input type="checkbox" checked={sect.includes(s.id)} onchange={() => basculer(s.id)} /><span class="chip">{s.code}</span><span class="mu sm">{s.nom}</span></label>{/each}</div>
      {:else}<p class="mu sm">Aucun secteur créé. Ils se créent dans « Secteurs et salles ».</p>{/if}
    </fieldset>
  {/if}
  {#if activite?.genre === 'restauration'}<label class="f"><span>Poste (facultatif)</span><input bind:value={poste} placeholder="Plonge, self, cuisson…" /></label>{/if}
  {#if !perm}
    <fieldset>
      <legend>Appliquer aussi à</legend>
      <div class="row" style="gap:14px">
        {#each JOURS as n, k (k)}{#if k !== j}<label class="ck"><input type="checkbox" value={k} bind:group={aussi} />{n}</label>{/if}{/each}
      </div>
      {#if aussi.length}<p class="hint">Ce qui se trouve déjà à ces heures-là sera remplacé.</p>{/if}
    </fieldset>
  {/if}
  {#if croise}<Alerte k="danger">Cette plage en recouvre une autre.</Alerte>{/if}
  {#if fin > 1440}<Alerte i="moon">Plage de nuit : elle se termine le lendemain à {T(fin)} et compte pour {perm ? 'la permanence' : JOURS[j]}.</Alerte>{/if}
  {#if depasse && !croise}
    <Alerte k="warning">{#if o?.ouvert}Attention, on dépasse les horaires {E.plusieurs ? `de ${e?.nom}` : duLieu()} ({T(o.min)} à {T(o.max)}).{:else}{Cap(JOURS[j])}, c'est fermé {auLieu()}.{/if} Vous pouvez quand même enregistrer.</Alerte>
  {/if}
  <p class="mu sm">Durée : {H(fin - debut)}{activite?.comptee ? '' : ', non comptée dans les heures'}</p>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={async () => { if (await agir(() => enreg(true), 'Plage supprimée')) fermer() }}><Icone n="trash" />Supprimer</button>{/snippet}
