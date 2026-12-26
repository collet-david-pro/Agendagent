<script lang="ts">
  import type { base } from '../lib/wailsjs/go/models'
  import Modale from '../composants/Modale.svelte'
  import { api } from '../lib/etat.svelte'
  let { d }: { d: base.Document } = $props()
  // svelte-ignore state_referenced_locally
  let nom = $state(d.nom.replace(/\.pdf$/i, ''))
</script>

<Modale titre="Renommer le document" ok="Renommer" bloque={!nom.trim()} faire={() => api.RenommerDocument(d.id, nom)} bien="Document renommé"><label class="f"><span>Nom</span><input bind:value={nom} /></label></Modale>
