<script lang="ts">
  import Icone from '../../composants/Icone.svelte'
  import { E, agir, api, dire, ouvrir, rate } from '../../lib/etat.svelte'
  let actuel = $state(''), mdp = $state(''), encore = $state('')
  const demo = $derived(E.etat?.demo)
  async function changer(e: Event) {
    e.preventDefault()
    try { await api.ChangerMotDePasse(actuel, mdp); actuel = mdp = encore = ''; dire('Mot de passe changé') } catch (x) { rate(x) }
  }
</script>

<div class="g g2 ab">
  <form class="card" onsubmit={changer}><div class="ch"><h2>Mot de passe</h2></div><div class="cb g">
    {#if demo}<p class="mu sm">La démonstration n'a pas de mot de passe.</p>{/if}
    <label class="f"><span>Mot de passe actuel</span><input type="password" bind:value={actuel} disabled={demo} autocomplete="current-password" /></label>
    <label class="f"><span>Nouveau mot de passe</span><input type="password" bind:value={mdp} disabled={demo} autocomplete="new-password" /><p class="hint">8 caractères au moins.</p></label>
    <label class="f"><span>Encore une fois</span><input type="password" bind:value={encore} disabled={demo} autocomplete="new-password" />{#if encore && encore !== mdp}<p class="hint" style="color:var(--da)">Les deux mots de passe sont différents.</p>{/if}</label>
    <div><button class="btn b1" disabled={!actuel || mdp.length < 8 || mdp !== encore}>Changer le mot de passe</button></div>
  </div></form>
  <div class="g">
    <section class="card"><div class="ch"><h2>Code de secours</h2></div><div class="cb g"><p class="mu sm">Il ne sert qu'en cas d'oubli du mot de passe. En créer un nouveau annule l'ancien. Le mot de passe actuel est demandé.</p><div><button class="btn b2" disabled={demo} onclick={() => ouvrir('nouveauCode')}><Icone n="key-round" />Créer un nouveau code</button></div></div></section>
    <section class="card"><div class="ch"><h2>Verrouillage automatique</h2></div><div class="cb"><label class="f"><span>Après une inactivité de</span><select value={E.ctx.reglages.verrou} onchange={(e) => agir(() => api.SauverReglage('verrou', e.currentTarget.value), 'Réglage enregistré')}>{#each [5, 10, 15, 30, 60] as n (n)}<option value={n}>{n} minutes</option>{/each}<option value={0}>Jamais</option></select><p class="hint">Une saisie en cours et non enregistrée est perdue au verrouillage.</p></label></div></section>
  </div>
</div>
