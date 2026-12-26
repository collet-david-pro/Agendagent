<script lang="ts">
  import type { base } from '../lib/wailsjs/go/models'
  import Badge from './Badge.svelte'
  import Icone from './Icone.svelte'
  import Point from './Point.svelte'
  import { E, agir, api, demander, nomAgent, ouvrir, prenom, voirDocument } from '../lib/etat.svelte'
  import { court } from '../lib/outils'
  let { l }: { l: base.Document[] } = $props()
  const agents = (d: base.Document) => (d.agent ? [d.agent] : (E.ctx.missions.find((m) => m.id === d.mission)?.agents ?? []))
  const signee = (d: base.Document) => d.signe || E.ctx.documents.some((x) => x.mission === d.mission && x.signe)
  async function supprimer(d: base.Document) {
    if (await demander('Supprimer le document', `« ${d.nom} » sera effacé de l'application.`, 'Supprimer')) await agir(() => api.SupprimerDocument(d.id), 'Document supprimé')
  }
</script>

<table class="tb">
  <thead><tr><th>Document</th><th>Type</th><th>Agent</th><th>Ajouté le</th><th>Signature</th><th></th></tr></thead>
  <tbody>
    {#each l as d (d.id)}
      <tr class="lk" onclick={() => voirDocument(d.id)}>
        <td><button class="row nowrap"><Icone n="file-text" />{d.nom}</button></td>
        <td><Badge t={d.genre === 'contrat' ? 'Contrat' : 'Ordre de mission'} k={d.genre === 'contrat' ? 'primary' : 'info'} /></td>
        <td><span class="row" style="gap:4px 12px">{#each agents(d) as a (a)}<span class="row nw" style="gap:6px"><Point id={a} />{agents(d).length > 1 ? prenom(a) : nomAgent(a)}</span>{/each}</span></td>
        <td class="nw">{court(d.ajouteLe)}</td>
        <td>{#if d.genre === 'contrat'}<span class="mu">Sans objet</span>{:else if d.signe}<Badge t="Signé et scanné" k="success" i="check" />{:else if signee(d)}<span class="mu">Original</span>{:else}<Badge t="À faire signer" k="warning" />{/if}</td>
        <td class="r nw" style="padding-left:0">
          {#if d.genre === 'mission' && !signee(d)}<button class="btn b3 s" onclick={(e) => { e.stopPropagation(); ouvrir('document', { genre: 'mission', mission: d.mission }) }}><Icone n="upload" />Ajouter le signé</button>{/if}
          <button class="btn b3 s ic" aria-label="Renommer {d.nom}" title="Renommer" onclick={(e) => { e.stopPropagation(); ouvrir('renommer', { d }) }}><Icone n="pencil" /></button>
          {#if d.genre === 'contrat' || d.signe}<button class="btn b3 s ic" aria-label="Supprimer {d.nom}" title="Supprimer" onclick={(e) => { e.stopPropagation(); void supprimer(d) }}><Icone n="trash" /></button>{/if}
        </td>
      </tr>
    {/each}
  </tbody>
</table>
