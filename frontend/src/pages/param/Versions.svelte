<script lang="ts">
  import Alerte from '../../composants/Alerte.svelte'
  import { E, agir, api, dire, rate } from '../../lib/etat.svelte'
  let occupe = $state(false)
  async function chercher() {
    occupe = true
    try { E.version = await api.ChercherVersion(); if (!E.version) dire('Aucune nouvelle version trouvée') } catch (e) { rate(e) }
    occupe = false
  }
</script>

<section class="card" style="max-width:640px"><div class="cb g">
  <p>Version installée : <b>{E.etat?.version}</b></p>
  {#if E.version}<Alerte i="bell"><b>La version {E.version.version} est sortie.</b><br /><button class="lien" onclick={() => api.OuvrirVersion(E.version!.adresse)}>Voir la page de téléchargement</button></Alerte>{/if}
  <label class="ck"><input type="checkbox" checked={E.ctx.reglages.verifierVersion} onchange={(e) => agir(() => api.SauverReglage('verifier_version', e.currentTarget.checked ? '1' : '0'))} />Vérifier au démarrage s'il existe une nouvelle version</label>
  <p class="hint" style="margin:0">Rien n'est téléchargé tout seul. Aucune donnée n'est envoyée.</p>
  <div class="row"><button class="btn b2" disabled={occupe || !E.ctx.reglages.verifierVersion} onclick={chercher}>Vérifier maintenant</button><button class="btn b3" onclick={() => api.OuvrirVersion('')}>Ouvrir la page des versions</button></div>
</div></section>
