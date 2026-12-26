<script lang="ts">
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import EdtAgent from '../composants/EdtAgent.svelte'
  import Icone from '../composants/Icone.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, apercevoir, ouvrir } from '../lib/etat.svelte'
  if (!E.equipe.some((a) => a.id === E.agent)) E.agent = E.equipe[0]?.id ?? 0
</script>

<Tete titre="Emplois du temps" sous="La semaine type de chaque agent">
  {#if E.agent}<ChoixAgent bind:valeur={E.agent} /><button class="btn b1" onclick={() => apercevoir({ genre: 'edt', agents: [E.agent] })}><Icone n="printer" />Imprimer</button>{/if}
</Tete>
{#if E.agent}<EdtAgent agent={E.agent} />
{:else}<section class="card vide"><Icone n="users" />Ajoutez d'abord un agent.<button class="btn b1" onclick={() => ouvrir('agent')}><Icone n="plus" />Ajouter un agent</button></section>{/if}
