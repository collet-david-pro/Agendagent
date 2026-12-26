<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Alerte from '../composants/Alerte.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, api, nomAgent } from '../lib/etat.svelte'
  let { agent, effet }: { agent: number; effet: string } = $props()
  // svelte-ignore state_referenced_locally
  let de = $state(E.equipe.find((a) => a.id !== agent)?.id ?? 0)
  async function copier() {
    const h = await api.Horaires(de, E.ctx.an.debut, '')
    await api.SauverHoraires(agent, effet, h.semaine as any, h.perm.map((p) => metier.Plage.createFrom(p)))
  }
</script>

<Modale titre="Copier un emploi du temps" ok="Copier" bloque={!de || de === agent} faire={copier} bien={`Emploi du temps copié, à ajuster pour ${nomAgent(agent)}`}>
  <ChoixAgent l="Reprendre celui de" bind:valeur={de} />
  <Alerte k="warning">Il remplacera la semaine et la journée de permanence de {nomAgent(agent)}. Vous pourrez ensuite tout modifier.</Alerte>
</Modale>
