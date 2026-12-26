<script lang="ts">
  import Choix from '../composants/Choix.svelte'
  import Icone from '../composants/Icone.svelte'
  import Rappel from '../composants/Rappel.svelte'
  import TableDocuments from '../composants/TableDocuments.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, ouvrir } from '../lib/etat.svelte'
  let f = $state('tous')
  // Les ordres de mission suivent l'année affichée, les contrats sont toujours là.
  const visibles = $derived(E.ctx.documents.filter((d) => (d.genre === 'contrat' ? !E.etab || E.agents.get(d.agent)?.etab === E.etab : E.ctx.missions.some((m) => m.id === d.mission))))
  const l = $derived(visibles.filter((d) => f === 'tous' || d.genre === f).sort((a, b) => b.ajouteLe.localeCompare(a.ajouteLe) || b.id - a.id))
</script>

<Tete titre="Documents" sous="Les contrats et les ordres de mission, chiffrés sur ce poste"><button class="btn b1" onclick={() => ouvrir('document')}><Icone n="upload" />Ajouter un document</button></Tete>
<div class="mb"><Choix nom="Filtre" options={[['tous', 'Tous'], ['contrat', 'Contrats'], ['mission', `Ordres de mission ${E.ctx.an.libelle}`]]} bind:valeur={f} /></div>
<section class="card mb" style="overflow:hidden">{#if l.length}<TableDocuments {l} />{:else}<div class="vide"><Icone n="folder" />Aucun document.</div>{/if}</section>
<Rappel />
