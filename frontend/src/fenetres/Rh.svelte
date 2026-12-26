<script lang="ts">
  import Modale from '../composants/Modale.svelte'
  import Point from '../composants/Point.svelte'
  import { E, apercevoir, nom } from '../lib/etat.svelte'
  let du = $state(E.ctx.an.debut), au = $state(E.ctx.ref), horaires = $state(true), absences = $state(true), missions = $state(true)
  let agents = $state(E.equipe.filter((a) => !E.etab || a.etab === E.etab).map((a) => a.id))
  const ids = $derived(E.equipe.map((a) => a.id))
</script>

<Modale titre="Bilan pour les RH" large ok="Voir le bilan" bloque={!agents.length || !du || !au || au < du || !(horaires || absences || missions)} recharger={false} faire={async () => {}} apres={() => void apercevoir({ genre: 'rh', rh: { du, au, agents: [...agents], horaires, absences, missions } as any })}>
  <div class="deux"><label class="f"><span>Du</span><input type="date" bind:value={du} min={E.ctx.an.debut} max={E.ctx.an.fin} /></label><label class="f"><span>Au</span><input type="date" bind:value={au} min={du} max={E.ctx.an.fin} /></label></div>
  <fieldset><legend>Contenu</legend><div class="row" style="gap:20px"><label class="ck"><input type="checkbox" bind:checked={horaires} />Horaires</label><label class="ck"><input type="checkbox" bind:checked={absences} />Absences</label><label class="ck"><input type="checkbox" bind:checked={missions} />Missions</label></div></fieldset>
  <fieldset><legend>Agents</legend><div class="coches">{#each E.equipe as a (a.id)}<label class="ck"><input type="checkbox" value={a.id} bind:group={agents} /><Point id={a.id} />{nom(a)}</label>{/each}</div><div class="row" style="margin-top:10px"><button type="button" class="btn b2 s" onclick={() => (agents = ids)}>Tous</button><button type="button" class="btn b2 s" onclick={() => (agents = [])}>Aucun</button></div></fieldset>
  <p class="mu sm">Un mot de passe sera demandé pour enregistrer le fichier. Seul le type d'absence y figure, sans autre détail.</p>
</Modale>
