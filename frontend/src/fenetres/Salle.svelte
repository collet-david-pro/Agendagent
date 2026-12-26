<script lang="ts">
  import { base } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  import { CATEGORIES } from '../lib/lieux'
  let { salle, batiment = 0 }: { salle?: base.Salle; batiment?: number } = $props()
  const batiments = $derived(E.ctx.batiments.filter((b) => !E.etab || b.etab === E.etab))
  // svelte-ignore state_referenced_locally
  let s = $state(salle ? { ...salle } : { id: 0, batiment: batiment || E.ctx.batiments.find((b) => !E.etab || b.etab === E.etab)?.id || 0, etage: '', nom: '', categorie: 'Salle de classe' })
  const etages = $derived([...new Set(E.ctx.batiments.flatMap((b) => b.salles.map((x) => x.etage)).filter(Boolean))])
  async function supprimer() {
    if (await demander('Supprimer la salle', `« ${s.nom} » sera retirée de l'application et de ses secteurs.`, 'Supprimer') && (await agir(() => api.SupprimerSalle(s.id), 'Salle supprimée'))) fermer()
  }
</script>

<Modale titre={salle ? 'Modifier la salle' : 'Ajouter des salles'} ok="Enregistrer" bloque={!s.nom.trim() || !s.batiment} faire={() => api.SauverSalles(base.Salle.createFrom(s))} bien="Enregistré" gauche={salle ? retirer : undefined}>
  <div class="deux">
    <label class="f"><span>Bâtiment</span><select bind:value={s.batiment}>{#each batiments as b (b.id)}<option value={b.id}>{b.nom}</option>{/each}</select></label>
    <label class="f"><span>Étage</span><input bind:value={s.etage} list="etages" placeholder="1er étage" /><datalist id="etages">{#each etages as e (e)}<option value={e}></option>{/each}</datalist></label>
  </div>
  <label class="f"><span>{salle ? 'Nom' : 'Nom, ou plusieurs noms séparés par des virgules'}</span><input data-premier bind:value={s.nom} placeholder={salle ? '' : 'Salle 101, Salle 102, Salle 103'} /></label>
  <label class="f"><span>Catégorie</span><select bind:value={s.categorie}>{#each Object.keys(CATEGORIES) as c (c)}<option>{c}</option>{/each}</select></label>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
