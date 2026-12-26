<script lang="ts">
  import Modale from '../composants/Modale.svelte'
  import { metier } from '../lib/wailsjs/go/models'
  import { E, api, dire, maj } from '../lib/etat.svelte'
  let e = $state({ id: 0, nom: '', genre: 'collège', adresse: '', ville: '', chef: '', secretaire: '', collectivite: E.ctx.etabs[0].collectivite, academie: E.ctx.etabs[0].academie, zoneFeries: '', jours: [], synchroLe: '' })
  const apres = () => api.Synchroniser(false).then((m) => { if (m) { dire(m); void maj() } }, () => {})
</script>

<Modale titre="Ajouter un établissement" ok="Ajouter" bloque={!e.nom.trim()} faire={() => api.SauverEtab(metier.Etablissement.createFrom(e))} bien="Établissement ajouté. Un choix apparaît en haut à gauche." {apres}>
  <label class="f"><span>Nom</span><input bind:value={e.nom} placeholder="Lycée des Tilleuls" /></label>
  <div class="deux">
    <label class="f"><span>Type</span><select bind:value={e.genre}><option value="collège">Collège</option><option value="lycée">Lycée</option><option value="cité scolaire">Cité scolaire</option><option value="autre lieu">Autre lieu</option></select></label>
    <label class="f"><span>Ville</span><input bind:value={e.ville} /></label>
  </div>
  <label class="f"><span>Académie</span><select bind:value={e.academie}>{#each E.ctx.academies as a (a.nom)}<option>{a.nom}</option>{/each}</select></label>
</Modale>
