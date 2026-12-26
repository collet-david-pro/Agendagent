<script lang="ts">
  import type { Component } from 'svelte'
  import type { Fenetre } from '../lib/etat.svelte'
  import Absence from './Absence.svelte'
  import Activite from './Activite.svelte'
  import Agent from './Agent.svelte'
  import Batiment from './Batiment.svelte'
  import Contrat from './Contrat.svelte'
  import Copier from './Copier.svelte'
  import Depart from './Depart.svelte'
  import Document from './Document.svelte'
  import Etab from './Etab.svelte'
  import JourAgent from './JourAgent.svelte'
  import JourEtab from './JourEtab.svelte'
  import Mission from './Mission.svelte'
  import MissionSaisie from './MissionSaisie.svelte'
  import NouveauCode from './NouveauCode.svelte'
  import Plage from './Plage.svelte'
  import Plus from './Plus.svelte'
  import Renommer from './Renommer.svelte'
  import Rh from './Rh.svelte'
  import Restaurer from './Restaurer.svelte'
  import Salle from './Salle.svelte'
  import Secteur from './Secteur.svelte'
  import Signataire from './Signataire.svelte'
  import Supprimer from './Supprimer.svelte'
  import Type from './Type.svelte'
  import Vacances from './Vacances.svelte'

  const F: Record<string, Component<any>> = { absence: Absence, activite: Activite, agent: Agent, batiment: Batiment, contrat: Contrat, copier: Copier, depart: Depart, document: Document, etab: Etab, jourAgent: JourAgent, jourEtab: JourEtab, mission: Mission, missionSaisie: MissionSaisie, nouveauCode: NouveauCode, plage: Plage, plus: Plus, renommer: Renommer, rh: Rh, restaurer: Restaurer, salle: Salle, secteur: Secteur, signataire: Signataire, supprimer: Supprimer, type: Type, vacances: Vacances }
  let { f }: { f: Fenetre } = $props()
  // La fenêtre garde ses valeurs jusqu'au bout, même une fois refermée : chaque
  // ouverture recrée ce composant.
  // svelte-ignore state_referenced_locally
  const p = f.p, C = F[f.nom]
</script>

<C {...p} />
