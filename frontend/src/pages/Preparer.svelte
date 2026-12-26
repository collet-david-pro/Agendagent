<script lang="ts">
  import type { app } from '../lib/wailsjs/go/models'
  import Alerte from '../composants/Alerte.svelte'
  import Etapes from '../composants/Etapes.svelte'
  import Icone from '../composants/Icone.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, aller, api, changerAnnee, suivre } from '../lib/etat.svelte'
  import { moyen, nb } from '../lib/outils'
  let p = $state.raw<app.Preparation | null>(null)
  suivre(() => api.Preparation(), (v) => (p = v))
  // Chaque étape s'ouvre sur l'année à préparer.
  async function vers(page: string) {
    if (E.ctx.an.debut !== p!.annee.debut) await changerAnnee(p!.annee.debut)
    aller(page)
  }
</script>

{#if p}
  <Tete titre="Préparer l'année {p.annee.libelle}" sous="Rien de ce que vous changez ici ne touche l'année en cours"><button class="btn b1" onclick={() => vers('edt')}><Icone n="calendar-days" />Ouvrir les emplois du temps {p.annee.libelle}</button></Tete>
  <div class="mb"><Alerte i="calendar-check"><b>Bascule automatique le {moyen(p.annee.debut)}</b>, dans {nb(p.jours, 'jour')}. L'année en cours passera dans l'historique, consultable et imprimable. Les compteurs d'heures repartiront à zéro.</Alerte></div>
  <section class="card"><Etapes l={p.etapes} {vers} /></section>
{/if}
