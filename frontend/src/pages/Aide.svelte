<script lang="ts">
  import Icone from '../composants/Icone.svelte'
  import Tete from '../composants/Tete.svelte'
  import { E, aller } from '../lib/etat.svelte'
  const ETAPES = [
    ['param:etab', 'Remplir les paramètres', "Établissement, horaires d'ouverture, heures d'un 100 %, signataires"],
    ['secteurs', 'Créer les salles et les secteurs', 'Bâtiment, étage, salle, puis secteur'],
    ['agents', 'Ajouter les agents', 'Coordonnées, statut, couleur, contrat'],
    ['edt', 'Saisir les semaines types', 'Journées classiques et journée de permanence'],
    ['cal:etab', 'Choisir les permanences', 'Et qui vient chaque jour'],
  ]
  const FAQ = [
    ['Comment se calculent les heures ?', "Les heures prévues viennent de l'emploi du temps, jour par jour, selon le calendrier : journées classiques, permanences où l'agent vient, jours fériés exclus. Les repas et le temps passé dans un autre établissement ne comptent pas. La pause obligatoire est comprise dans les heures. Le volume à faire vient des paramètres, multiplié par la quotité."],
    ['Avec ou sans rattrapage ?', "Sans rattrapage, l'absence est autorisée : l'agent ne perd rien. Avec rattrapage, les heures prévues à son emploi du temps s'ajoutent à ce qu'il doit. Les heures en plus font le chemin inverse. Une récupération utilise les heures qu'on lui doit."],
    ['À quoi sert le coefficient ?', "Parfois, une heure faite en plus donne droit à davantage, ou à moins. Vous saisissez les heures réellement faites et choisissez le coefficient : 2 h à 1,5 ajoutent 3 h au compteur. Sans rien changer, une heure compte pour une heure. Il se règle aussi sur les missions qui donnent droit à un rattrapage."],
    ["Que se passe-t-il à la fin de l'année ?", "L'année suivante devient l'année en cours toute seule. Les compteurs repartent à zéro, l'ancien solde reste dans l'historique. Les semaines types et les secteurs continuent si vous ne les avez pas préparés. Les contrats, jamais."],
    ["Changer un emploi du temps en cours d'année", "Dans « Emplois du temps », choisissez la date à partir de laquelle le changement s'applique. Ce qui précède ne bouge pas. Pour un seul jour, passez par le calendrier annuel de l'agent."],
    ['Un agent partagé avec un autre établissement', "Ajoutez une plage « Autre établissement » dans sa semaine : il y est indisponible et ces heures ne sont pas comptées ici. Sur sa fiche, réglez sa quotité ou ses heures à la main."],
    ['Qui voit les absences ?', "Vous seul, dans l'application, et la collectivité dans le bilan pour les RH. Elles n'apparaissent jamais sur les plannings, les calendriers ou les dossiers imprimés pour les agents."],
    ["J'ai oublié mon mot de passe", "Sur l'écran d'ouverture, « Mot de passe oublié » demande le code de secours noté au premier lancement. Sans mot de passe ni code, personne ne peut ouvrir les données."],
    ["Changer d'ordinateur", "Faites une sauvegarde dans les paramètres, copiez le fichier sur le nouvel ordinateur, installez Agend'agent, puis choisissez « Restaurer une sauvegarde » au premier lancement."],
    ['Ce qui passe par internet', "Deux lectures seulement : les vacances et jours fériés, et le numéro de la dernière version. Aucune donnée sur les agents ou l'établissement n'est envoyée."],
  ]
</script>

<Tete titre="Aide et à propos" />
<div class="g g2 ab">
  <section class="card"><div class="ch"><h2>Questions courantes</h2></div>
    {#each FAQ as [q, r] (q)}<details style="border-bottom:1px solid var(--bd);padding:12px 20px"><summary class="fw" style="cursor:pointer">{q}</summary><p class="mu sm" style="margin-top:8px">{r}</p></details>{/each}
  </section>
  <div class="g">
    <section class="card"><div class="ch"><h2>Par où commencer</h2></div>
      {#each ETAPES as [p, t, d], i (p)}<button class="li" onclick={() => aller(p)}><span class="rd primary">{i + 1}</span><div class="t"><b>{t}</b><span>{d}</span></div><Icone n="chevron-right" /></button>{/each}
    </section>
    <section class="card"><div class="ch"><h2>À propos</h2></div><div class="cb" style="display:grid;gap:10px">
      <p>Agend'agent {E.etat?.version}, logiciel libre sous licence MIT.</p>
      <p class="mu sm">Conçu et codé par Claude, guidé par David Collet.</p>
      <p class="mu sm">Calendrier : ministère de l'Éducation nationale (data.education.gouv.fr) et calendrier.api.gouv.fr, sous Licence Ouverte 2.0.</p>
      <p class="mu sm">Vos données restent sur ce poste, chiffrées. Un PDF enregistré ou imprimé hors de l'application n'est plus protégé par elle.</p>
    </div></section>
  </div>
</div>
