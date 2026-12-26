<script lang="ts">
  // Un PDF affiché dans l'application, à imprimer ou à enregistrer.
  import { app, metier } from '../lib/wailsjs/go/models'
  import Badge from './Badge.svelte'
  import Choix from './Choix.svelte'
  import Icone from './Icone.svelte'
  import Modale from './Modale.svelte'
  import { E, api, dire, maj, rate } from '../lib/etat.svelte'
  import { dessiner, imprimer, lirePdf, type Pdf } from '../lib/pdf'

  const v = $derived(E.apercu!)
  let pdf = $state.raw<Pdf | null>(null)
  let zone: HTMLElement
  let occupe = $state(false), protege = $state(false), mdp = $state(''), encore = $state('')
  let boite: HTMLElement

  $effect(() => {
    const url = v.a.url
    let vivant = true
    pdf = null
    lirePdf(url).then((p) => { if (vivant) pdf = p; else void p.destroy() }, rate)
    return () => { vivant = false; void pdf?.destroy() }
  })
  $effect(() => { boite.querySelector<HTMLElement>('button')?.focus() })

  // Chaque page occupe la fenêtre au mieux, nette sur les écrans denses.
  function page(canvas: HTMLCanvasElement, n: number) {
    const p = pdf!
    void p.getPage(n).then(async (x) => {
      const t = x.getViewport({ scale: 1 })
      const e = Math.min((zone.clientWidth - 60) / t.width, t.width > t.height ? (zone.clientHeight - 52) / t.height : 1.5)
      const d = Math.max(1, devicePixelRatio)
      await dessiner(p, n, canvas, e * d)
      canvas.style.width = canvas.width / d + 'px'
    }).catch(() => {})
  }
  async function refaire(plus: Partial<app.Demande>) {
    const q = app.Demande.createFrom({ ...v.q, ...plus })
    const avant = E.apercu
    try {
      const a = await api.Preparer(q)
      if (E.apercu === avant) E.apercu = { a, q } // refermé entre-temps : on n'y revient pas
    } catch (e) { rate(e) }
  }
  async function signataire(id: number) {
    const m = E.ctx.missions.find((m) => m.id === v.q?.mission)
    if (m && !E.lecture) {
      try { await api.SauverMission(metier.Mission.createFrom({ ...m, signataire: id })); await maj() } catch (e) { rate(e); return }
    }
    await refaire({ signataire: id })
  }
  async function tirer() {
    if (!pdf) return
    occupe = true
    try { await imprimer(pdf) } catch (e) { rate(e) }
    occupe = false
  }
  async function enregistrer(motDePasse: string) {
    const n = await api.EnregistrerApercu(v.a.jeton, motDePasse)
    if (n) dire(`« ${n} » est enregistré`)
  }
  const fermer = () => (E.apercu = null)
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && !protege && !E.question) fermer() }} />
<div class="pv" role="dialog" aria-modal="true" aria-label={v.a.nom} bind:this={boite} inert={protege}>
  <div class="barre">
    <h2>{v.a.nom.replace(/\.pdf$/, '')}</h2>
    {#if v.q?.genre === 'mission' && E.ctx.signataires.length > 1}
      <select style="width:310px" aria-label="Signataire" value={v.q.signataire || E.ctx.missions.find((m) => m.id === v.q?.mission)?.signataire || E.ctx.signataires[0].id} onchange={(e) => signataire(+e.currentTarget.value)}>
        {#each E.ctx.signataires as s (s.id)}<option value={s.id}>Signé par {s.nom}, {s.fonction.toLowerCase()}</option>{/each}
      </select>
    {/if}
    {#if v.a.secret}<Badge t="Fichier protégé par un mot de passe" k="info" i="lock" />{/if}
    <span class="sp"></span>
    {#if v.a.pages > 1}<span class="mu sm">{v.a.pages} pages</span>{/if}
    {#if v.q && v.q.genre !== 'dossier'}<Choix nom="Format" options={[['A4', 'A4'], ['A3', 'A3']]} valeur={v.q.a3 ? 'A3' : 'A4'} onchange={(x) => refaire({ a3: x === 'A3' })} />{/if}
    <button class="btn b2" onclick={() => { if (v.a.secret) { mdp = encore = ''; protege = true } else enregistrer('').catch(rate) }}><Icone n="download" />Enregistrer</button>
    <button class="btn b1" disabled={!pdf || occupe} onclick={tirer}><Icone n="printer" />{occupe ? 'Préparation…' : 'Imprimer'}</button>
    <button class="btn b3 ic" onclick={fermer} aria-label="Fermer"><Icone n="x" /></button>
  </div>
  <div class="zone" bind:this={zone}>
    {#if pdf}{#key pdf}{#each { length: pdf.numPages } as _, i (i)}<canvas use:page={i + 1}></canvas>{/each}{/key}
    {:else}<p style="color:#fff">Préparation du document…</p>{/if}
  </div>
</div>
{#if protege}
  <Modale titre="Protéger le fichier" ok="Enregistrer" haute recharger={false} bloque={mdp.length < 6 || mdp !== encore} faire={() => enregistrer(mdp)} onfermer={() => (protege = false)}>
    <p class="mu sm">Ce document contient des informations personnelles. Choisissez un mot de passe, à donner à part au destinataire.</p>
    <label class="f"><span>Mot de passe du fichier</span><input type="password" bind:value={mdp} autocomplete="new-password" /><p class="hint">6 caractères au moins.</p></label>
    <label class="f"><span>Encore une fois</span><input type="password" bind:value={encore} autocomplete="new-password" />{#if encore && encore !== mdp}<p class="hint" style="color:var(--da)">Les deux mots de passe sont différents.</p>{/if}</label>
  </Modale>
{/if}
