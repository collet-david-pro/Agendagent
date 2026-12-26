<script lang="ts">
  import Tete from '../composants/Tete.svelte'
  import ParamActivites from './param/Activites.svelte'
  import ParamAnnee from './param/Annee.svelte'
  import ParamDossiers from './param/Dossiers.svelte'
  import ParamEtabs from './param/Etabs.svelte'
  import ParamHeures from './param/Heures.svelte'
  import ParamSecurite from './param/Securite.svelte'
  import ParamSignataires from './param/Signataires.svelte'
  import ParamVersions from './param/Versions.svelte'
  import { E } from '../lib/etat.svelte'
  const TABS = [['etab', 'Établissements', ParamEtabs], ['annee', 'Année et horaires', ParamAnnee], ['heures', "Types d'agents et heures", ParamHeures], ['act', 'Activités et pause', ParamActivites], ['sign', 'Signataires', ParamSignataires], ['secu', 'Sécurité', ParamSecurite], ['doss', 'Documents et sauvegardes', ParamDossiers], ['maj', 'Versions', ParamVersions]] as const
  const Page = $derived((TABS.find((t) => t[0] === E.param) ?? TABS[0])[2])
</script>

<Tete titre="Paramètres" />
<div class="tabs" role="tablist">{#each TABS as [k, n] (k)}<button role="tab" aria-selected={E.param === k} class:on={E.param === k} onclick={() => (E.param = k)}>{n}</button>{/each}</div>
<Page />
