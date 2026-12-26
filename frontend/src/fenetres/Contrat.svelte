<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Duree from '../composants/Duree.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer, nom, nomAgent } from '../lib/etat.svelte'
  import { court } from '../lib/outils'
  // dernier : contrat précédent, dont on reprend les heures mais jamais les dates.
  let { agent, contrat, dernier }: { agent: number; contrat?: metier.Contrat; dernier?: metier.Contrat } = $props()
  // svelte-ignore state_referenced_locally
  let c = $state(contrat ? { ...contrat } : { id: 0, agent, debut: '', fin: '', semaine: dernier?.semaine ?? 2100, vacances: dernier?.vacances ?? 2100, remplace: dernier?.remplace ?? -1 })
  async function supprimer() {
    if (await demander('Supprimer ce contrat', `Du ${court(c.debut)} au ${court(c.fin)}. ${nomAgent(agent)} ne sera plus prévu pendant cette période.`, 'Supprimer') && (await agir(() => api.SupprimerContrat(c.id), 'Contrat supprimé'))) fermer()
  }
</script>

<Modale titre="{contrat ? 'Modifier le' : 'Nouveau'} contrat de {nomAgent(agent)}" ok="Enregistrer" bloque={!c.debut || !c.fin || c.remplace < 0} faire={() => api.SauverContrat(metier.Contrat.createFrom(c))} bien="Contrat enregistré" gauche={contrat ? retirer : undefined}>
  <div class="deux">
    <label class="f"><span>Début</span><input type="date" bind:value={c.debut} /></label>
    <label class="f"><span>Fin</span><input type="date" bind:value={c.fin} min={c.debut} /></label>
    <Duree l="Heures par semaine" bind:valeur={c.semaine} max={60} />
    <Duree l="Pendant les vacances" bind:valeur={c.vacances} max={60} />
  </div>
  <label class="f"><span>Il remplace</span><select bind:value={c.remplace}><option value={-1} disabled>Choisir…</option><option value={0}>Poste vacant</option>{#each E.ctx.agents.filter((x) => x.id !== agent && (!x.sousContrat || x.id === c.remplace)) as x (x.id)}<option value={x.id}>{nom(x)}{x.archive ? ' (archivé)' : ''}</option>{/each}</select></label>
  <p class="mu sm">En dehors de ses contrats, l'agent n'est pas prévu et aucune heure ne lui est comptée. Un contrat n'est jamais renouvelé tout seul.</p>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={supprimer}><Icone n="trash" />Supprimer</button>{/snippet}
