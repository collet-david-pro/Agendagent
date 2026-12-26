<script lang="ts">
  import Alerte from '../composants/Alerte.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, aller, api, nomAgent } from '../lib/etat.svelte'
  let { agent }: { agent: number } = $props()
  // svelte-ignore state_referenced_locally
  const n = nomAgent(agent)
  let tape = $state('')
</script>

<Modale titre="Supprimer définitivement {n}" ok="Supprimer définitivement" danger bloque={tape.trim().toLowerCase() !== n.toLowerCase()} faire={async () => { await api.SupprimerAgent(agent, tape); aller('agents'); E.agent = 0 }} bien="Agent supprimé">
  <Alerte k="danger">Sa fiche, ses horaires, ses absences, ses heures, ses contrats et ses documents seront effacés. Il n'y a pas de retour en arrière. Les anciennes sauvegardes, elles, le contiennent encore.</Alerte>
  <label class="f"><span>Pour confirmer, tapez « {n} »</span><input bind:value={tape} autocomplete="off" /></label>
</Modale>
