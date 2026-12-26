<script lang="ts">
  import { metier } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, demander, fermer } from '../lib/etat.svelte'
  let { a }: { a?: metier.Activite } = $props()
  const ICONES = ['brush-cleaning', 'utensils', 'concierge-bell', 'wrench', 'hammer', 'leaf', 'truck', 'package', 'shirt', 'moon', 'shield', 'book-open', 'users', 'briefcase']
  // svelte-ignore state_referenced_locally
  let x = $state(a ? { ...a } : { id: 0, nom: '', court: '', icone: 'briefcase', genre: '', comptee: true, etab: 0, archivee: false })
  async function retirer() {
    if (await demander('Retirer cette activité', `« ${x.nom} » ne sera plus proposée. Les emplois du temps qui l'utilisent la gardent.`, 'Retirer') && (await agir(() => api.SauverActivite(metier.Activite.createFrom({ ...x, archivee: true })), 'Activité retirée'))) fermer()
  }
</script>

<Modale titre={a ? "Modifier l'activité" : 'Ajouter une activité'} ok="Enregistrer" bloque={!x.nom.trim()} faire={() => api.SauverActivite(metier.Activite.createFrom({ ...x, archivee: false }))} bien="Activité enregistrée" gauche={a && !a.genre && !a.archivee ? sup : undefined}>
  <div class="deux"><label class="f"><span>Nom</span><input bind:value={x.nom} placeholder="Espaces verts" /></label><label class="f"><span>Nom court, sur les plannings</span><input bind:value={x.court} placeholder={x.nom || 'Espaces verts'} /></label></div>
  <fieldset><legend>Icône</legend><div class="row">{#each ICONES as i (i)}<button type="button" class="btn ic {x.icone === i ? 'b1' : 'b2'}" aria-label="Icône {i}" aria-pressed={x.icone === i} onclick={() => (x.icone = i)}><Icone n={i} /></button>{/each}</div></fieldset>
  {#if x.genre !== 'repas' && x.genre !== 'exterieur'}<label class="ck"><input type="checkbox" bind:checked={x.comptee} />Comptée dans les heures de l'agent</label>{/if}
  {#if E.ctx.reglages.separes}<label class="f"><span>Proposée dans</span><select bind:value={x.etab}><option value={0}>Tous les établissements</option>{#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}</select></label>{/if}
</Modale>
{#snippet sup()}<button type="button" class="btn bd" onclick={retirer}><Icone n="trash" />Retirer</button>{/snippet}
