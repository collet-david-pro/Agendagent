<script lang="ts">
  import Alerte from '../../composants/Alerte.svelte'
  import Icone from '../../composants/Icone.svelte'
  import { E, api, dire, maj, ouvrir, rate } from '../../lib/etat.svelte'
  import { Cap, court } from '../../lib/outils'
  const r = $derived(E.ctx.reglages), demo = $derived(E.etat?.demo)
  let occupe = $state(false)
  async function faire(f: () => Promise<string>, bien: (v: string) => string) {
    occupe = true
    try { const v = await f(); await maj(); if (v) dire(bien(v)) } catch (e) { rate(e) }
    occupe = false
  }
  const derniere = $derived(r.derniereSauvegarde ? `le ${court(r.derniereSauvegarde)} à ${r.derniereSauvegarde.slice(11)}` : 'aucune')
</script>

<div class="g g2 ab">
  <section class="card"><div class="ch"><h2>Dossier des documents</h2></div><div class="cb g">
    <div><p class="fw sm">Emplacement</p><p class="mu sm" style="overflow-wrap:anywhere">{r.dossierDocuments}</p></div>
    <div><button class="btn b2" disabled={demo || occupe} onclick={() => faire(api.ChoisirDossierDocuments, () => 'Documents déplacés')}><Icone n="folder" />Changer de dossier</button></div>
    <Alerte k="warning" i="shield"><b>Aucun document médical.</b> Pas d'arrêt de travail ni de certificat ici, pour respecter le RGPD. Seuls les contrats et les ordres de mission sont prévus.</Alerte>
  </div></section>
  <section class="card"><div class="ch"><h2>Sauvegardes</h2></div><div class="cb g">
    {#if r.erreurSauvegarde}<Alerte k="danger"><b>La sauvegarde du jour a échoué.</b> {Cap(r.erreurSauvegarde)}</Alerte>{/if}
    <p class="sm">Dernière sauvegarde : <b>{derniere}</b>.<br /><span class="mu">Une copie se fait toute seule chaque jour où vous ouvrez l'application. Elle est chiffrée comme vos données : il faut votre mot de passe pour la relire.</span></p>
    <div><p class="fw sm">Emplacement</p><p class="mu sm" style="overflow-wrap:anywhere">{r.dossierSauvegardes}</p></div>
    <p class="hint" style="margin:0">Choisissez de préférence un autre disque : clé USB ou dossier du réseau. En cas de panne de l'ordinateur, les données seront à l'abri.</p>
    <div class="row"><button class="btn b1" disabled={demo || occupe} onclick={() => faire(api.Sauvegarder, (p) => 'Sauvegarde faite : ' + p.split(/[\\/]/).pop())}><Icone n="database-backup" />Sauvegarder maintenant</button><button class="btn b2" disabled={demo || occupe} onclick={() => faire(api.ChoisirDossierSauvegardes, () => 'Emplacement des sauvegardes changé')}>Changer de dossier</button><button class="btn b2" disabled={demo || occupe} onclick={() => ouvrir('restaurer')}>Restaurer</button></div>
  </div></section>
</div>
