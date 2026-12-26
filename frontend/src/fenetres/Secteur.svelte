<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  let { s }: { s?: metier.Secteur } = $props()
  // svelte-ignore state_referenced_locally
  const libre = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('').find((l) => !E.ctx.secteurs.some((x) => x.code.toUpperCase() === l)) ?? ''
  // svelte-ignore state_referenced_locally
  let x = $state(s ? { ...s, salles: [...s.salles] } : { id: 0, etab: E.etab || E.ctx.etabs[0].id, code: libre, nom: '', salles: [] as number[], actif: true, annee: '' })
  const batiments = $derived(E.ctx.batiments.filter((b) => b.etab === x.etab && b.salles.length))
  const tout = (ids: number[]) => (x.salles = ids.every((i) => x.salles.includes(i)) ? x.salles.filter((i) => !ids.includes(i)) : [...new Set([...x.salles, ...ids])])
  const etages = (b: { salles: { id: number; nom: string; etage: string }[] }) => { const m = new Map<string, typeof b.salles>(); for (const y of b.salles) m.set(y.etage, [...(m.get(y.etage) ?? []), y]); return [...m] }
  async function supprimer() {
    if (await demander('Retirer ce secteur', `Le secteur ${x.code} ne sera plus proposé à partir de ${E.ctx.an.libelle}. Les années terminées le gardent.`, 'Retirer') && (await agir(() => api.SauverSecteur(metier.Secteur.createFrom({ ...x, actif: false }), E.ctx.an.debut), 'Secteur retiré'))) fermer()
  }
</script>

<Modale titre={s ? `Modifier le secteur ${s.code}` : 'Ajouter un secteur'} large ok="Enregistrer" bloque={!x.code.trim() || !x.nom.trim()} faire={() => api.SauverSecteur(metier.Secteur.createFrom(x), E.ctx.an.debut)} bien="Secteur enregistré" gauche={s ? retirer : undefined}>
  <div style="display:grid;grid-template-columns:110px 1fr;gap:14px">
    <label class="f"><span>Code</span><input bind:value={x.code} maxlength="6" /></label>
    <label class="f"><span>Nom</span><input data-premier bind:value={x.nom} placeholder="1er étage" /></label>
  </div>
  {#if E.plusieurs && !s}<label class="f"><span>Établissement</span><select bind:value={x.etab} onchange={() => (x.salles = [])}>{#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}</select></label>{/if}
  <fieldset>
    <legend>Salles et espaces du secteur <span class="mu" style="font-weight:400">({x.salles.length} choisis)</span></legend>
    {#each batiments as b (b.id)}
      {#each etages(b) as [e, l] (e)}
        <div style="margin-bottom:14px"><p class="row sm mu" style="margin-bottom:7px">{b.nom}{e ? ', ' + e : ''}<button type="button" class="btn b3 s" style="height:22px" onclick={() => tout(l.map((y) => y.id))}>Tout cocher</button></p><div class="coches">{#each l as y (y.id)}<label class="ck"><input type="checkbox" value={y.id} bind:group={x.salles} /><span>{y.nom}</span></label>{/each}</div></div>
      {/each}
    {:else}<p class="mu sm">Aucune salle pour l'instant. Vous pourrez les ajouter ensuite.</p>{/each}
  </fieldset>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Retirer</button>{/snippet}
