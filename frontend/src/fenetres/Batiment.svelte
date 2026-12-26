<script lang="ts">
  import { base } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  import { nb } from '../lib/outils'
  let { b }: { b?: base.Batiment } = $props()
  // svelte-ignore state_referenced_locally
  let nom = $state(b?.nom ?? ''), etab = $state(b?.etab ?? (E.etab || E.ctx.etabs[0].id))
  async function supprimer() {
    if (await demander('Supprimer le bâtiment', `« ${b!.nom} » et ${nb(b!.salles.length, 'salle sera effacée', 'salles seront effacés')}, y compris dans les secteurs.`, 'Supprimer') && (await agir(() => api.SupprimerBatiment(b!.id), 'Bâtiment supprimé'))) fermer()
  }
</script>

<Modale titre={b ? 'Modifier le bâtiment' : 'Ajouter un bâtiment'} ok="Enregistrer" bloque={!nom.trim()} faire={() => api.SauverBatiment(base.Batiment.createFrom({ id: b?.id ?? 0, etab, nom, salles: [] }))} bien="Bâtiment enregistré" gauche={b ? retirer : undefined}>
  <label class="f"><span>Nom</span><input bind:value={nom} placeholder="Bâtiment principal" /></label>
  {#if E.plusieurs}<label class="f"><span>Établissement</span><select bind:value={etab}>{#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}</select></label>{/if}
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
