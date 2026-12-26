<script lang="ts">
  import Code from '../composants/Code.svelte'
  import Modale from '../composants/Modale.svelte'
  import { api, dire, fermer, rate } from '../lib/etat.svelte'
  let mdp = $state(''), code = $state(''), occupe = $state(false)
  async function confirmer(c: string) {
    occupe = true
    try { await api.ConfirmerNouveauCode(c); dire("Nouveau code de secours en service, l'ancien ne marche plus"); fermer() } catch (e) { rate(e) }
    occupe = false
  }
</script>

{#if code}
  <div class="ov"><div class="dlg l" role="dialog" aria-modal="true" aria-label="Nouveau code de secours"><div class="bdy" style="padding:30px"><Code {code} bouton="Je l'ai noté" faire={confirmer} {occupe} /><button type="button" class="btn b3" style="justify-self:start" onclick={fermer}>Abandonner et garder l'ancien code</button></div></div></div>
{:else}
  <Modale titre="Nouveau code de secours" ok="Créer le code" bloque={!mdp} recharger={false} faire={async () => { code = await api.PreparerNouveauCode(mdp) }} onfermer={() => { if (!code) fermer() }}>
    <p>Préparez de quoi écrire : le code s'affichera en grand, une seule fois.</p>
    <label class="f"><span>Mot de passe actuel</span><input type="password" bind:value={mdp} autocomplete="current-password" /></label>
  </Modale>
{/if}
