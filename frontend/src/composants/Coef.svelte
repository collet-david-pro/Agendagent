<script lang="ts">
  // Coefficient de rattrapage, en centièmes (150 pour 1,5). Vaut -1 tant que la
  // saisie libre n'est pas correcte : l'enregistrement est alors bloqué.
  import Choix from './Choix.svelte'
  import { coefTexte, lireCoef } from '../lib/outils'
  let { valeur = $bindable() }: { valeur: number } = $props()
  const COURANTS = [[100, '1'], [125, '1,25'], [150, '1,5'], [0, 'Autre']] as const
  // svelte-ignore state_referenced_locally
  let choix = $state<number>(COURANTS.some(([v]) => v === valeur) ? valeur : 0)
  // svelte-ignore state_referenced_locally
  let texte = $state(coefTexte(valeur))
</script>

<div>
  <p class="fw sm" style="margin-bottom:5px">Coefficient</p>
  <div class="row" style="gap:10px">
    <Choix nom="Coefficient" options={COURANTS} bind:valeur={choix} onchange={(v) => { if (v) { valeur = v; texte = coefTexte(v) } }} />
    {#if !choix}<input inputmode="decimal" style="width:86px" aria-label="Autre coefficient" aria-invalid={valeur < 0} bind:value={texte} oninput={() => (valeur = lireCoef(texte))} />{/if}
  </div>
  {#if valeur < 0}<p class="hint" style="color:var(--da)">Un nombre entre 0,1 et 5, par exemple 1,75.</p>{/if}
</div>
