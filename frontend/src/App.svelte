<script lang="ts">
  import { onMount } from 'svelte'
  import Apercu from './composants/Apercu.svelte'
  import Bulle from './composants/Bulle.svelte'
  import Icone from './composants/Icone.svelte'
  import Modale from './composants/Modale.svelte'
  import Cadre from './Cadre.svelte'
  import Fenetres from './fenetres/Fenetres.svelte'
  import Ouverture from './Ouverture.svelte'
  import PremierEtab from './PremierEtab.svelte'
  import { E, api, entrer, maj, rate, theme, verrouiller } from './lib/etat.svelte'

  const ouvert = $derived(E.etat?.phase === 'ouvert' && !!E.ctx)
  const devant = $derived(!!(E.fen || E.apercu || E.question))

  onMount(() => {
    theme()
    api.Etat().then(entrer, rate)

    // Verrouillage après une inactivité. L'heure est relue régulièrement : une
    // mise en veille compte aussi comme une inactivité.
    let vu = Date.now()
    const ici = () => (vu = Date.now())
    for (const t of ['pointerdown', 'pointermove', 'keydown', 'wheel']) addEventListener(t, ici, { passive: true })
    let minute = 0
    const garde = setInterval(() => {
      if (!ouvert) { vu = Date.now(); return }
      const n = E.ctx.reglages.verrou
      if (n && !E.etat?.demo && Date.now() - vu > n * 60_000) { vu = Date.now(); void verrouiller(); return }
      // L'heure avance : le tableau de bord et le planning suivent.
      if (++minute % 4 === 0 && !devant && !E.etat?.demo && ['bord', 'planning'].includes(E.page)) maj().catch(() => {})
    }, 15_000)
    return () => clearInterval(garde)
  })
</script>

{#if E.etat}
  {#if !ouvert}<Ouverture />
  {:else if !E.ctx.etabs.length}<PremierEtab />
  {:else}<div style="display:contents" inert={devant}><Cadre /></div>{/if}
{/if}

{#if E.fen}{#key E.fen}<div style="display:contents" inert={!!(E.apercu || E.question)}><Fenetres f={E.fen} /></div>{/key}{/if}
{#if E.apercu}<div style="display:contents" inert={!!E.question}><Apercu /></div>{/if}
{#if E.question}
  {@const q = E.question}
  <Modale titre={q.titre} ok={q.oui} danger={q.danger} haute recharger={false} faire={async () => q.repondre(true)} onfermer={() => q.repondre(false)}><p style="white-space:pre-line">{q.texte}</p></Modale>
{/if}
<div class="toasts" aria-live="polite">
  {#each E.toasts as t (t.id)}<div class="toast" class:err={t.erreur} role={t.erreur ? 'alert' : 'status'}><Icone n={t.erreur ? 'triangle-alert' : 'check'} />{t.texte}</div>{/each}
</div>
<Bulle />
