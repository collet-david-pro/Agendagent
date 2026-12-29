<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Badge from './Badge.svelte'
  import Point from './Point.svelte'
  import { E, dire, fiche, nomAgent, ouvrir } from '../lib/etat.svelte'
  import { H, T, coefTexte, court, signe } from '../lib/outils'
  let { l, un = false }: { l: app.Mouvement[]; un?: boolean } = $props()
  const detail = (m: app.Mouvement) => (m.genre === 'plus' ? (m.plus.coef !== 100 ? `${H(m.plus.minutes)} × ${coefTexte(m.plus.coef)}` : 'Heures en plus') : m.absence.h1 >= 0 ? `${T(m.absence.h1)} à ${T(m.absence.h2)}` : m.absence.debut === m.absence.fin ? 'Journée complète' : 'Jusqu’au ' + court(m.absence.fin).slice(0, 5))
  function modifier(m: app.Mouvement) {
    if (E.lecture) return
    if (m.genre === 'absence') ouvrir('absence', { absence: m.absence })
    else if (m.plus.mission) { if (E.ctx.missions.some((x) => x.id === m.plus.mission)) ouvrir('mission', { id: m.plus.mission }); else dire('Ces heures viennent d’une mission') }
    else ouvrir('plus', { plus: m.plus })
  }
</script>

<table class="tb c">
  <thead><tr><th>Date</th>{#if !un}<th>Agent</th>{/if}<th>Nature</th><th>Détail</th><th>Rattrapage</th><th class="r">Compteur</th></tr></thead>
  <tbody>
    {#each l as m (m.genre + (m.absence.id || m.plus.id))}
      <tr class={E.lecture ? '' : 'lk'} onclick={() => modifier(m)}>
        <td class="nw">{court(m.date)}{#if m.avenir}<br /><Badge t="À venir" />{/if}</td>
        {#if !un}<td><button class="row nw nowrap" onclick={(e) => { e.stopPropagation(); fiche(m.agent, 'heures') }}><Point id={m.agent} />{nomAgent(m.agent)}</button></td>{/if}
        <td>{#if E.lecture}{m.genre === 'plus' ? m.plus.motif : m.absence.type}{:else}<button>{m.genre === 'plus' ? m.plus.motif : m.absence.type}</button>{/if}</td>
        <td class="mu nw">{detail(m)}</td>
        <td class="nw">{#if m.genre === 'absence'}{#if m.absence.type === 'Récupération'}<Badge t="Récupère" k="info" />{:else if m.absence.rattrapage}<Badge t="Avec" k="warning" />{:else}<Badge t="Sans" />{/if}{/if}</td>
        <td class="r nw fw" style="color:var(--{m.minutes > 0 ? 'in' : m.minutes < 0 ? 'wa' : 'mu'})">{m.minutes ? signe(m.minutes) : '0 h'}</td>
      </tr>
    {:else}<tr><td colspan="6" class="mu">Aucun mouvement.</td></tr>{/each}
  </tbody>
</table>
