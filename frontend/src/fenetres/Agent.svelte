<script lang="ts">
  import { app } from '../lib/wailsjs/go/models'
  import Duree from '../composants/Duree.svelte'
  import Modale from '../composants/Modale.svelte'
  import { E, api, fiche, nom } from '../lib/etat.svelte'
  import { H } from '../lib/outils'

  let { id = 0 }: { id?: number } = $props()
  const COULEURS = ['#2563eb', '#ea580c', '#0d9488', '#c026d3', '#65a30d', '#e11d48', '#0891b2', '#7c3aed', '#ca8a04', '#db2777', '#059669', '#4f46e5', '#b45309', '#64748b']
  // svelte-ignore state_referenced_locally
  const av = E.agents.get(id)
  const libre = COULEURS.find((c) => !E.ctx.agents.some((a) => !a.archive && a.couleur.toLowerCase() === c)) ?? COULEURS[E.ctx.agents.length % COULEURS.length]
  let a = $state({ id: av?.id ?? 0, nom: av?.nom ?? '', prenom: av?.prenom ?? '', mail: av?.mail ?? '', tel: av?.tel ?? '', fonction: av?.fonction ?? '', couleur: av?.couleur ?? libre, etab: av?.etab ?? (E.etab || E.ctx.etabs[0].id), arrivee: av?.arrivee ?? '', depart: av?.depart ?? '', archive: av?.archive ?? false })
  const types = $derived(E.ctx.types.filter((t) => (!t.archive || t.id === av?.type) && (!E.ctx.reglages.separes || !t.etab || t.etab === a.etab)))
  let type = $state(av?.type || E.ctx.types.find((t) => !t.archive)?.id || 0), quotite = $state(av?.quotite ?? 100), aManuel = $state(av?.aManuel ?? false), manuel = $state(av?.manuel ?? 0)
  const t = $derived(E.ctx.types.find((x) => x.id === type))
  let c = $state({ id: 0, agent: 0, debut: '', fin: '', semaine: 0, vacances: 0, remplace: -1 })
  const avecContrat = $derived(!av && !!t?.contrat)
  $effect(() => { if (t?.contrat && !c.semaine) c.semaine = c.vacances = t.parSem ? t.minutes : 2100 })
  let cree = 0
  const sauver = async () => { cree = await api.SauverAgent(app.SaisieAgent.createFrom({ agent: a, type, quotite, aManuel, manuel, annee: E.ctx.an.debut, contrat: avecContrat ? c : null })) }
</script>

<Modale titre={av ? 'Modifier ' + nom(av) : 'Ajouter un agent'} ok="Enregistrer" bloque={!a.nom.trim() || !type || (avecContrat && (!c.debut || !c.fin || c.remplace < 0))} faire={sauver} bien={av ? 'Fiche enregistrée' : 'Agent ajouté. Il reste à saisir son emploi du temps.'} apres={() => { if (!av) fiche(cree, 'edt') }}>
  <div class="deux">
    <label class="f"><span>Prénom</span><input bind:value={a.prenom} /></label>
    <label class="f"><span>Nom</span><input bind:value={a.nom} /></label>
    <label class="f"><span>Adresse mail</span><input type="email" bind:value={a.mail} /></label>
    <label class="f"><span>Téléphone</span><input type="tel" bind:value={a.tel} /></label>
    <label class="f"><span>Fonction</span><input bind:value={a.fonction} placeholder="Agent polyvalent" /></label>
    <label class="f"><span>Arrivée (facultatif)</span><input type="date" bind:value={a.arrivee} /></label>
  </div>
  <fieldset>
    <legend>Couleur, reprise sur tous les plannings</legend>
    <div class="row"><div class="pastilles">{#each COULEURS as x (x)}<button type="button" class:on={a.couleur.toLowerCase() === x} style="--c:{x}" aria-label="Couleur {x}" onclick={() => (a.couleur = x)}></button>{/each}</div><input type="color" bind:value={a.couleur} aria-label="Autre couleur" /></div>
  </fieldset>
  {#if E.plusieurs}<label class="f"><span>Établissement principal</span><select bind:value={a.etab}>{#each E.ctx.etabs as e (e.id)}<option value={e.id}>{e.nom}</option>{/each}</select><p class="hint">Les heures faites dans un autre établissement se saisissent dans l'emploi du temps.</p></label>{/if}
  <label class="f"><span>Statut</span><select bind:value={type}>{#each types as x (x.id)}<option value={x.id}>{x.nom}</option>{/each}</select></label>
  {#if avecContrat}
    <label class="f"><span>Il remplace</span><select bind:value={c.remplace}><option value={-1} disabled>Choisir…</option><option value={0}>Poste vacant</option>{#each E.ctx.agents.filter((x) => !x.archive && !x.sousContrat) as x (x.id)}<option value={x.id}>{nom(x)}</option>{/each}</select><p class="hint">Obligatoire pour un contractuel.</p></label>
    <div class="deux">
      <label class="f"><span>Début du contrat</span><input type="date" bind:value={c.debut} /></label>
      <label class="f"><span>Fin du contrat</span><input type="date" bind:value={c.fin} min={c.debut} /></label>
      <Duree l="Heures par semaine" bind:valeur={c.semaine} max={60} />
      <Duree l="Pendant les vacances" bind:valeur={c.vacances} max={60} />
    </div>
  {:else if t?.contrat}
    <p class="mu sm">Les dates et les heures de ses contrats se modifient sur sa fiche.</p>
  {:else if t}
    <div class="deux">
      <label class="f"><span>Quotité (%)</span><input type="number" min="1" max="200" bind:value={quotite} disabled={aManuel} /><p class="hint">100 % = {H(t.minutes)} par {t.parSem ? 'semaine' : 'an'}{quotite !== 100 && !aManuel ? `, soit ${H((t.minutes * quotite) / 100)}` : ''}</p></label>
      <div>
        <label class="ck" style="margin:22px 0 8px"><input type="checkbox" bind:checked={aManuel} />Heures par an à la main</label>
        {#if aManuel}<Duree bind:valeur={manuel} aide="Remplace le calcul" />{/if}
      </div>
    </div>
    {#if av}<p class="hint" style="margin:0">Le statut et les heures valent à partir de {E.ctx.an.libelle}. Les années terminées ne changent pas.</p>{/if}
  {/if}
</Modale>
