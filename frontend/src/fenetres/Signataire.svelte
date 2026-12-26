<script lang="ts">
  import { base } from '../lib/wailsjs/go/models'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, agir, api, fermer } from '../lib/etat.svelte'
  let { s }: { s?: base.Signataire } = $props()
  // svelte-ignore state_referenced_locally
  let nom = $state(s?.nom ?? ''), fonction = $state(s?.fonction ?? ''), premier = $state(!!s && E.ctx.signataires[0]?.id === s.id)
  function sauver(retire = false) {
    const x = { id: s?.id ?? 0, nom, fonction, rang: 0 }
    let l = E.ctx.signataires.map((y) => (y.id === s?.id ? x : { ...y }))
    if (!s) l.push(x)
    if (retire) l = l.filter((y) => y !== x)
    else if (premier) l = [x, ...l.filter((y) => y !== x)]
    return api.SauverSignataires(l.map((y, i) => base.Signataire.createFrom({ ...y, rang: i })))
  }
</script>

<Modale titre={s ? 'Modifier le signataire' : 'Ajouter un signataire'} ok="Enregistrer" bloque={!nom.trim()} faire={() => sauver()} bien="Signataire enregistré" gauche={s ? retirer : undefined}>
  <label class="f"><span>Nom</span><input bind:value={nom} placeholder="Mme Claire Fontaine" /></label>
  <label class="f"><span>Fonction</span><input bind:value={fonction} placeholder="Principale" /></label>
  <label class="ck"><input type="checkbox" bind:checked={premier} />Proposé par défaut</label>
</Modale>
{#snippet retirer()}<button type="button" class="btn bd" onclick={async () => { if (await agir(() => sauver(true), 'Signataire retiré')) fermer() }}><Icone n="trash" />Retirer</button>{/snippet}
