<script lang="ts">
  import { metier } from './lib/wailsjs/go/models'
  import Icone from './composants/Icone.svelte'
  import { E, agir, api, maj } from './lib/etat.svelte'

  let e = $state({ id: 0, nom: '', genre: 'collège', adresse: '', ville: '', chef: '', secretaire: '', collectivite: '', academie: '', zoneFeries: '', jours: [], synchroLe: '' })
  let occupe = $state(false)
  async function creer(ev: Event) {
    ev.preventDefault()
    occupe = true
    await agir(() => api.SauverEtab(metier.Etablissement.createFrom(e)))
    occupe = false
    api.Synchroniser(false).then((m) => { if (m && E.ctx) void maj() }, () => {})
  }
</script>

<div class="ver">
  <div class="bx" style="width:560px">
    <div class="logo"><Icone n="school" /></div>
    <h1>Votre établissement</h1>
    <p class="sub" style="margin-bottom:20px">Quatre informations pour commencer. Le reste se remplit plus tard, dans les paramètres.</p>
    <form class="g" style="gap:14px" onsubmit={creer}>
      <!-- svelte-ignore a11y_autofocus -->
      <label class="f"><span>Nom</span><input bind:value={e.nom} autofocus placeholder="Collège des Tilleuls" /></label>
      <div class="deux">
        <label class="f"><span>Type</span><select bind:value={e.genre}><option value="collège">Collège</option><option value="lycée">Lycée</option><option value="cité scolaire">Cité scolaire</option><option value="autre lieu">Autre lieu</option></select></label>
        <label class="f"><span>Ville</span><input bind:value={e.ville} /></label>
      </div>
      <label class="f"><span>Académie</span><select bind:value={e.academie}><option value="">Choisir…</option>{#each E.ctx.academies as a (a.nom)}<option value={a.nom}>{a.nom}{a.zone.startsWith('zone') ? ` (${a.zone})` : ''}</option>{/each}</select><p class="hint">Elle sert à récupérer les vacances scolaires et les jours fériés.</p></label>
      <button class="btn b1" style="height:42px" disabled={!e.nom.trim() || !e.academie || occupe}>Continuer</button>
    </form>
  </div>
</div>
