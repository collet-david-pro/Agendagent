<script lang="ts">
  import Choix from '../composants/Choix.svelte'
  import Icone from '../composants/Icone.svelte'
  import TableMissions from '../composants/TableMissions.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, ouvrir } from '../lib/etat.svelte'
  let f = $state('tous')
  const ordre = ['cours', 'faire', 'fait', 'annul']
  const l = $derived(E.ctx.missions.filter((m) => f === 'tous' || m.etat === f || (f === 'signer' && !m.signe && m.etat !== 'annul')).sort((a, b) => ordre.indexOf(a.etat) - ordre.indexOf(b.etat) || a.echeance.localeCompare(b.echeance)))
</script>

<Tete titre="Missions" sous="Les ordres de mission et leur suivi">{#if !E.lecture}<button class="btn b1" onclick={() => ouvrir('missionSaisie')}><Icone n="plus" />Nouvelle mission</button>{/if}</Tete>
<div class="mb"><Choix nom="Filtre" options={[['tous', 'Toutes'], ['faire', 'À faire'], ['cours', 'En cours'], ['fait', 'Réalisées'], ['annul', 'Annulées'], ['signer', 'À faire signer']]} bind:valeur={f} /></div>
<section class="card" style="overflow:hidden">
  {#if l.length}<TableMissions {l} />
  {:else}<div class="vide"><Icone n="clipboard-list" />{E.ctx.missions.length ? 'Aucune mission dans cet état.' : `Aucune mission en ${E.ctx.an.libelle}.`}</div>{/if}
</section>
