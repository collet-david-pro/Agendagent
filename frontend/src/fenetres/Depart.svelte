<script lang="ts">
  import Alerte from '../composants/Alerte.svelte'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, api, apercevoir, nomAgent } from '../lib/etat.svelte'
  let { agent = 0 }: { agent?: number } = $props()
  // svelte-ignore state_referenced_locally
  let a = $state(agent), quand = $state(E.ctx.jour), dossier = $state(true)
</script>

<Modale titre="Départ d'un agent" ok="Archiver l'agent" bloque={!a || !quand} faire={() => api.ArchiverAgent(a, quand)} bien={`${nomAgent(a)} est archivé`} apres={() => { if (dossier) void apercevoir({ genre: 'dossier', agents: [a], documents: true }) }}>
  <ChoixAgent l="Agent" bind:valeur={a} />
  <label class="f"><span>Dernier jour de présence</span><input type="date" bind:value={quand} /></label>
  <Alerte i="archive">Sa fiche et ses documents sont archivés, rien n'est effacé. Il disparaît des plannings après cette date.</Alerte>
  <label class="ck"><input type="checkbox" bind:checked={dossier} />Créer le PDF de son dossier pour le nouvel établissement</label>
  <p class="mu sm">Il contient sa fiche, ses horaires, ses heures, ses missions et ses documents. Les motifs d'absence n'y figurent pas.</p>
</Modale>
