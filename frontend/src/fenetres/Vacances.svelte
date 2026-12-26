<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  let { v, etab }: { v?: metier.Vacances; etab: number } = $props()
  // svelte-ignore state_referenced_locally
  let s = $state(v ? { ...v } : { id: 0, etab, nom: '', debut: E.ctx.ref, fin: E.ctx.ref, manuel: true })
  async function supprimer() {
    if (await demander('Supprimer cette période', `« ${s.nom} » redeviendra une période de cours.`, 'Supprimer') && (await agir(() => api.SupprimerVacances(s.id), 'Période supprimée'))) fermer()
  }
</script>

<Modale titre={v ? 'Modifier la période' : 'Ajouter des vacances'} ok="Enregistrer" bloque={!s.nom.trim() || !s.debut || !s.fin} faire={() => api.SauverVacances(metier.Vacances.createFrom(s))} bien="Période enregistrée" gauche={v ? retirer : undefined}>
  <label class="f"><span>Nom</span><input bind:value={s.nom} placeholder="Vacances d'été" /></label>
  <div class="deux"><label class="f"><span>Premier jour</span><input type="date" bind:value={s.debut} /></label><label class="f"><span>Dernier jour</span><input type="date" bind:value={s.fin} min={s.debut} /></label></div>
  <p class="mu sm">Une période saisie à la main n'est jamais remplacée par une synchronisation.</p>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
