<script lang="ts">
  import { untrack } from 'svelte'
  import { metier } from '../../lib/wailsjs/go/models'
  import Heure from '../../composants/Heure.svelte'
  import { E, agir, api, demander } from '../../lib/etat.svelte'
  import { Cap, JOURS, MOIS, jourMois, moyen } from '../../lib/outils'
  const r = $derived(E.ctx.reglages)
  let etab = $state(E.etab || E.ctx.etabs[0].id)
  const e = $derived(E.ctx.etabs.find((x) => x.id === etab) ?? E.ctx.etabs[0])
  // svelte-ignore state_referenced_locally
  let jours = $state(e.jours.map((j) => ({ ...j })))
  // Une synchronisation en arrière-plan ne doit pas effacer une saisie en cours.
  const garde = $derived(etab + JSON.stringify(e.jours))
  $effect(() => { void garde; jours = untrack(() => e.jours.map((j) => ({ ...j }))) })
  const change = $derived(etab + JSON.stringify(jours) !== garde)
  const sauver = () => agir(() => api.SauverEtab(metier.Etablissement.createFrom({ ...e, jours })), "Horaires d'ouverture enregistrés")
  const FIXES = ['09-01', '01-01']
  // svelte-ignore state_referenced_locally
  let autre = $state(!FIXES.includes(r.debutAnnee)), jour = $state(+r.debutAnnee.slice(3)), mois = $state(+r.debutAnnee.slice(0, 2)), n = $state(0)
  async function debut(v: string) {
    if (v !== r.debutAnnee && (await demander("Changer l'année de référence", `L'année commencera le ${jourMois(v)}. L'année en cours est ajustée, les années terminées ne changent pas. Les compteurs repartiront à zéro à cette date.`, 'Changer', false))) await agir(() => api.SauverReglage('debut_annee', v), 'Année de référence modifiée')
    n++
  }
  const deux = (x: number) => String(x).padStart(2, '0')
</script>

<div class="g g2 ab">
  <section class="card"><div class="ch"><h2>Année de référence</h2></div><div class="cb g">
    {#key n}
      <label class="f"><span>Début de l'année</span><select value={autre || !FIXES.includes(r.debutAnnee) ? 'autre' : r.debutAnnee} onchange={(x) => { const v = x.currentTarget.value; autre = v === 'autre'; if (!autre) void debut(v) }}><option value="09-01">1er septembre (année scolaire)</option><option value="01-01">1er janvier (année civile)</option><option value="autre">Autre date…</option></select><p class="hint">En ce moment : du {moyen(E.ctx.an.debut)} au {moyen(E.ctx.an.fin)}. Les compteurs repartent à zéro ensuite.</p></label>
    {/key}
    {#if autre}<div class="row nowrap"><input type="number" min="1" max="31" bind:value={jour} style="width:80px" aria-label="Jour" /><select bind:value={mois} aria-label="Mois" style="width:160px">{#each MOIS as m, i (m)}<option value={i + 1}>{m}</option>{/each}</select><button class="btn b2" onclick={() => debut(`${deux(mois)}-${deux(jour)}`)}>Appliquer</button></div>{/if}
    <label class="f"><span>Rappel renforcé des heures dues aux agents, à partir du</span><input type="date" value="2027-{r.rappel}" onchange={(x) => { const v = x.currentTarget.value.slice(5); if (v) void agir(() => api.SauverReglage('rappel', v), `Rappel à partir du ${jourMois(v)}, chaque année`) }} /><p class="hint">Chaque année, à partir du {jourMois(r.rappel)}. L'année écrite ici ne compte pas.</p></label>
  </div></section>
  <section class="card">
    <div class="ch"><h2>Jours et horaires d'ouverture</h2><span class="sp"></span>{#if E.plusieurs}<select style="width:220px" aria-label="Établissement" bind:value={etab}>{#each E.ctx.etabs as x (x.id)}<option value={x.id}>{x.nom}</option>{/each}</select>{/if}</div>
    <table class="tb"><thead><tr><th>Jour</th><th>Au plus tôt</th><th>Au plus tard</th></tr></thead><tbody>
      {#each jours as j, i (i)}<tr><td><label class="ck"><input type="checkbox" bind:checked={j.ouvert} />{Cap(JOURS[i])}</label></td><td style="width:140px">{#if j.ouvert}<Heure nom="{JOURS[i]}, au plus tôt" bind:valeur={j.min} />{:else}<span class="mu">Fermé</span>{/if}</td><td style="width:140px">{#if j.ouvert}<Heure nom="{JOURS[i]}, au plus tard" bind:valeur={() => j.max % 1440, (v) => (j.max = v || 1440)} />{/if}</td></tr>{/each}
    </tbody></table>
    <div class="cb row"><button class="btn b1" disabled={!change} onclick={sauver}>Enregistrer</button><p class="mu sm">Un dépassement est signalé, jamais bloqué.</p></div>
  </section>
</div>
