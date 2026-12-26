<script lang="ts">
  import { tick, type Snippet } from 'svelte'
  import Icone from './Icone.svelte'
  import { agir, fermer, rate } from '../lib/etat.svelte'

  type P = {
    titre: string
    children: Snippet
    /** Libellé du bouton principal ; sans lui, la fenêtre se ferme seulement. */
    ok?: string
    danger?: boolean
    bloque?: boolean
    /** Action principale. La fenêtre se ferme si elle réussit. */
    faire?: () => Promise<unknown>
    bien?: string
    /** Après la fermeture. */
    apres?: () => void
    gauche?: Snippet
    large?: boolean
    haute?: boolean
    recharger?: boolean
    onfermer?: () => void
  }
  let { titre, children, ok = '', danger = false, bloque = false, faire, bien = '', apres, gauche, large = false, haute = false, recharger = true, onfermer = fermer }: P = $props()

  let occupe = $state(false)
  let boite: HTMLElement
  $effect(() => {
    const avant = document.activeElement as HTMLElement | null
    ;(boite.querySelector<HTMLElement>('[data-premier]') ?? boite.querySelector<HTMLElement>('.bdy input:not([type=checkbox]):not([type=radio]):not([disabled]),.bdy select,.bdy textarea') ?? boite.querySelector<HTMLElement>('footer .b1,footer .btn'))?.focus()
    return () => avant?.focus?.()
  })

  async function valider(e: Event) {
    e.preventDefault()
    if (!faire || bloque || occupe) return
    const ici = document.activeElement as HTMLElement | null
    occupe = true
    let bon = true
    if (recharger) bon = await agir(faire, bien)
    else try { await faire() } catch (x) { rate(x); bon = false }
    occupe = false
    if (bon) { onfermer(); apres?.(); return }
    // Le bouton, un instant désactivé, a perdu le curseur : la touche Échap doit rester active.
    await tick()
    ;(ici?.isConnected ? ici : boite)?.focus()
  }
  // La touche Tab reste dans la fenêtre.
  function touche(e: KeyboardEvent) {
    if (e.key === 'Escape') { e.stopPropagation(); onfermer() }
    if (e.key !== 'Tab') return
    const l = [...boite.querySelectorAll<HTMLElement>('button,input,select,textarea,a[href]')].filter((x) => !(x as HTMLButtonElement).disabled && x.offsetParent)
    const un = l[0], fin = l[l.length - 1]
    if (e.shiftKey && document.activeElement === un) { e.preventDefault(); fin.focus() }
    else if (!e.shiftKey && document.activeElement === fin) { e.preventDefault(); un.focus() }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="ov" class:haute onkeydown={touche}>
  <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
  <form class="dlg" class:l={large} role="dialog" aria-modal="true" aria-label={titre} tabindex="-1" style="outline:none" bind:this={boite} onsubmit={valider}>
    <header><h2>{titre}</h2><span class="sp"></span><button type="button" class="btn b3 ic s" onclick={onfermer} aria-label="Fermer"><Icone n="x" /></button></header>
    <div class="bdy">{@render children()}</div>
    <footer>
      {#if gauche}{@render gauche()}<span class="sp"></span>{/if}
      <button type="button" class="btn b2" onclick={onfermer}>{ok ? 'Annuler' : 'Fermer'}</button>
      {#if ok}<button class="btn b1" class:rouge={danger} disabled={bloque || occupe}>{ok}</button>{/if}
    </footer>
  </form>
</div>
