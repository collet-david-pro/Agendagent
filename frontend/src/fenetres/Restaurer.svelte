<script lang="ts">
  import { app } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Icone from '../composants/Icone.svelte'
  import Modale from '../composants/Modale.svelte'
  import { api, entrer, fermer, rate } from '../lib/etat.svelte'
  import { court, nb } from '../lib/outils'
  let { onfermer = fermer }: { onfermer?: () => void } = $props()
  let s = $state.raw<app.Sauvegarde | null>(null), mdp = $state('')
  let e: app.Etat | null = null
  async function choisir() {
    try { const x = await api.ChoisirSauvegarde(); if (x?.jeton) s = x } catch (x) { rate(x) }
  }
</script>

<Modale titre="Restaurer une sauvegarde" ok="Restaurer" bloque={!s || !mdp} recharger={false} faire={async () => { e = await api.Restaurer(s!.jeton, mdp) }} apres={() => void entrer(e!)} {onfermer}>
  <button type="button" class="card" style="border-style:dashed;box-shadow:none;padding:22px;text-align:center" onclick={choisir}><Icone n="database-backup" /><br />{s ? s.nom : 'Choisir le fichier de sauvegarde (.zip)'}{#if s}<br /><span class="mu xs">Du {court(s.date)}, {nb(s.documents, 'document')}</span>{/if}</button>
  <label class="f"><span>Mot de passe de cette sauvegarde</span><input type="password" bind:value={mdp} autocomplete="off" /><p class="hint">Celui en service le jour de la sauvegarde.</p></label>
  <Alerte k="warning">Les données actuelles seront remplacées par celles de la sauvegarde. Elles sont d'abord mises de côté, dans le dossier des sauvegardes.</Alerte>
</Modale>
