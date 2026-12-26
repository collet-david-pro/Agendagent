<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Badge from './Badge.svelte'
  import Point from './Point.svelte'
  import { ouvrir, prenom } from '../lib/etat.svelte'
  import { etatMission } from '../lib/missions'
  import { court } from '../lib/outils'
  let { l }: { l: app.Mission[] } = $props()
</script>

<table class="tb">
  <thead><tr><th>N°</th><th>Mission</th><th>Agents</th><th>Échéance</th><th>Temps prévu</th><th>État</th><th>Signature</th></tr></thead>
  <tbody>
    {#each l as m (m.id)}
      {@const e = etatMission(m)}
      <tr class="lk" onclick={() => ouvrir('mission', { id: m.id })}>
        <td class="mu">{m.numero}</td>
        <td><button class="fw">{m.titre}</button>{#if m.frequence}<br /><span class="mu sm">{m.frequence}</span>{/if}</td>
        <td><span class="row" style="gap:4px 12px">{#each m.agents as a (a)}<span class="row nw" style="gap:6px"><Point id={a} />{prenom(a)}</span>{/each}</span></td>
        <td class="nw">{court(m.echeance)}</td>
        <td class="mu">{m.temps}</td>
        <td><Badge t={e.t} k={e.k} i={e.i} /></td>
        <td>{#if m.signe}<Badge t="Signé" k="success" i="check" />{:else if m.etat === 'annul'}<span class="mu">Sans objet</span>{:else}<Badge t="À faire signer" k="warning" />{/if}</td>
      </tr>
    {/each}
  </tbody>
</table>
