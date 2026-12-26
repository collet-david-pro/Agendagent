<script lang="ts">
  import ChoixAgent from '../composants/ChoixAgent.svelte'
  import Icone from '../composants/Icone.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, aller, apercevoir, ouvrir } from '../lib/etat.svelte'
  if (!E.equipe.some((a) => a.id === E.agent)) E.agent = E.equipe[0]?.id ?? 0
  let tous = $state(false)
  const agents = $derived(tous ? E.equipe.map((a) => a.id) : [E.agent])
</script>

{#snippet carte(i: string, t: string, d: string, k: string, bouton: string, faire: () => void)}
  <section class="card"><div class="cb" style="display:flex;flex-direction:column;gap:9px;height:100%"><div class="row"><span class="rd {k}"><Icone n={i} /></span><h2>{t}</h2></div><p class="mu sm" style="flex:1">{d}</p><div class="row"><button class="btn b2 s" disabled={!E.agent} onclick={faire}><Icone n="eye" />{bouton}</button></div></div></section>
{/snippet}

<Tete titre="Impressions et bilans" sous="Un document tient sur une seule page, en A4 ou en A3. Les plannings ne montrent jamais les absences." />
{#if !E.agent}<section class="card vide mb"><Icone n="users" />Ajoutez d'abord un agent.</section>{/if}
<h3 style="margin:6px 0 12px">Pour les agents</h3>
<div class="row mb"><span class="mu">Documents individuels de</span><span style={tous ? 'opacity:.45' : ''}><ChoixAgent bind:valeur={E.agent} /></span><label class="ck"><input type="checkbox" bind:checked={tous} />Toute l'équipe, une page par agent</label></div>
<div class="g g3 mb">
  {@render carte('calendar-days', 'Emploi du temps', "La semaine type de l'agent, avec sa pause et ses repas.", 'primary', 'Voir', () => apercevoir({ genre: 'edt', agents }))}
  {@render carte('calendar-range', 'Calendrier annuel', "Les jours travaillés et non travaillés, sur toute l'année.", 'primary', 'Voir', () => apercevoir({ genre: 'annuel', agents }))}
  {@render carte('users', "Planning de l'équipe", 'La semaine type de tous les agents sur une page, à afficher. Pour une semaine précise, passez par « Planning du jour ».', 'primary', 'Voir', () => apercevoir({ genre: 'equipe' }))}
</div>
<h3 style="margin:22px 0 12px">Pour la direction et la collectivité</h3>
<div class="g g3">
  {@render carte('scale', 'Bilan pour les RH', 'Horaires, absences, heures et missions, pour la période et les agents choisis. PDF protégé par un mot de passe.', 'info', 'Préparer', () => ouvrir('rh'))}
  {@render carte('clipboard-list', 'Ordre de mission', 'Un seul document, même pour plusieurs agents. Ouvrez la mission pour le voir et choisir le signataire.', 'info', 'Voir les missions', () => aller('missions'))}
  {@render carte('archive', "Dossier d'un agent", "Un PDF unique avec sa fiche, ses horaires, ses heures, ses missions et ses documents. C'est celui à remettre à un agent qui part.", 'info', 'Voir', () => apercevoir({ genre: 'dossier', agents: [E.agent], documents: true }))}
</div>
