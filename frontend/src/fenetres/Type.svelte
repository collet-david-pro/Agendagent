<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Duree from '../composants/Duree.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  let { t }: { t?: metier.TypeAgent } = $props()
  // svelte-ignore state_referenced_locally
  let x = $state(t ? { ...t } : { id: 0, nom: '', contrat: false, etab: 0, archive: false, minutes: 0, parSem: false, nbAgents: 0 })
  async function retirer() {
    if (await demander("Retirer ce type d'agent", `« ${x.nom} » ne sera plus proposé.`, 'Retirer') && (await agir(() => api.SauverType(metier.TypeAgent.createFrom({ ...x, archive: true }), E.ctx.an.debut), 'Type retiré'))) fermer()
  }
</script>

<Modale titre={t ? "Modifier le type d'agent" : "Ajouter un type d'agent"} ok="Enregistrer" bloque={!x.nom.trim() || !x.minutes} faire={() => api.SauverType(metier.TypeAgent.createFrom(x), E.ctx.an.debut)} bien="Enregistré, tous les écarts sont recalculés" gauche={t ? sup : undefined}>
  <label class="f"><span>Nom</span><input bind:value={x.nom} placeholder="Titulaire logé" /></label>
  <div class="deux"><Duree l="Un 100 % vaut" bind:valeur={x.minutes} /><label class="f"><span>Comptées</span><select bind:value={x.parSem}><option value={false}>par an</option><option value={true}>par semaine</option></select></label></div>
  <label class="ck"><input type="checkbox" bind:checked={x.contrat} disabled={!!t} /><span>Sous contrat<br /><span class="mu xs">Prévu seulement pendant ses contrats, avec un agent remplacé ou un poste vacant</span></span></label>
  {#if E.ctx.reglages.separes}<label class="f"><span>Proposé dans</span><select bind:value={x.etab}><option value={0}>Tous les établissements</option>{#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}</select></label>{/if}
  <p class="hint" style="margin:0">Ces heures valent à partir de {E.ctx.an.libelle}. Les années terminées gardent les leurs.</p>
</Modale>
{#snippet sup()}<button type="button" class="btn bd" onclick={retirer}><Icone n="trash" />Retirer</button>{/snippet}
