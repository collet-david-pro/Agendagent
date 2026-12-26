<script lang="ts">
  import { app } from '../lib/wailsjs/go/models'
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import Rappel from '../composants/Rappel.svelte'
  import { E, api, nomAgent, rate } from '../lib/etat.svelte'
  let { genre = 'contrat', agent = 0, mission = 0 }: { genre?: string; agent?: number; mission?: number } = $props()
  // svelte-ignore state_referenced_locally
  let g = $state(genre), a = $state(agent), m = $state(mission), f = $state.raw<app.FichierChoisi | null>(null), nom = $state('')
  async function choisir() {
    try {
      const x = await api.ChoisirPDF()
      if (x?.jeton) { f = x; nom = x.nom.replace(/\.pdf$/i, '') }
    } catch (e) { rate(e) }
  }
  const missions = $derived([...E.ctx.missions].sort((x, y) => +!!x.signe - +!!y.signe || y.numero - x.numero))
</script>

<Modale titre="Ajouter un document" ok="Ajouter" bloque={!f || !nom.trim() || (g === 'contrat' ? !a : !m)} faire={() => api.AjouterDocument(f!.jeton, g, nom, g === 'contrat' ? a : 0, g === 'mission' ? m : 0)} bien="Document rangé et chiffré">
  <label class="f"><span>Type</span><select bind:value={g}><option value="contrat">Contrat</option><option value="mission">Ordre de mission signé</option></select><p class="hint">Aucun autre type n'est possible.</p></label>
  {#if g === 'contrat'}<ChoixAgent l="Agent" bind:valeur={a} tous />
  {:else}<label class="f"><span>Mission</span><select bind:value={m}><option value={0} disabled>Choisir…</option>{#each missions as x (x.id)}<option value={x.id}>N° {x.numero}, {x.titre} ({x.agents.map(nomAgent).join(', ')}){x.signe ? ', déjà signé' : ''}</option>{/each}</select></label>{/if}
  <button type="button" class="card" style="border-style:dashed;box-shadow:none;padding:22px;text-align:center" onclick={choisir}><Icone n="upload" /><br />{f ? f.nom : 'Choisir un fichier PDF'}{#if f}<br /><span class="mu xs">{Math.max(1, Math.round(f.taille / 1024))} Ko, cliquez pour en changer</span>{/if}</button>
  {#if f}<label class="f"><span>Nom dans l'application</span><input bind:value={nom} /></label>{/if}
  <Rappel />
</Modale>
