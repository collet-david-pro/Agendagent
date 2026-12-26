<script lang="ts">
  import Badge from '../../composants/Badge.svelte'
  import Icone from '../../composants/Icone.svelte'
  import { E, ouvrir } from '../../lib/etat.svelte'
</script>

<section class="card" style="max-width:640px"><div class="ch"><h2>Signataires des ordres de mission</h2><span class="sp"></span><button class="btn b2 s" onclick={() => ouvrir('signataire')}><Icone n="plus" />Ajouter</button></div>
  {#each E.ctx.signataires as s, i (s.id)}<div class="li"><div class="t"><b>{s.nom}</b><span>{s.fonction}</span></div>{#if !i}<Badge t="Proposé par défaut" k="primary" />{/if}<button class="btn b3 s ic" aria-label="Modifier {s.nom}" onclick={() => ouvrir('signataire', { s })}><Icone n="pencil" /></button></div>
  {:else}<div class="vide"><Icone n="pencil" />Ajoutez ceux qui signent : chef d'établissement, secrétaire général, agent-chef…</div>{/each}
</section>
