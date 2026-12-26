<script lang="ts">
  import Icone from './composants/Icone.svelte'
  import Code from './composants/Code.svelte'
  import Restaurer from './fenetres/Restaurer.svelte'
  import { E, api, entrer, rate } from './lib/etat.svelte'

  let vue = $state<'' | 'oubli' | 'nouveau' | 'code'>('')
  let mdp = $state(''), encore = $state(''), code = $state(''), occupe = $state(false), restaurer = $state(false)
  const premier = $derived(E.etat!.phase === 'premier')
  const MINI = 8

  async function tenter(f: () => Promise<unknown>) {
    if (occupe) return
    occupe = true
    try { await f() } catch (e) { rate(e) }
    occupe = false
  }
  const vers = (v: typeof vue) => { vue = v; mdp = encore = ''; if (v !== 'nouveau') code = '' }
  const ouvrir = () => tenter(async () => { try { await entrer(await api.Ouvrir(mdp)) } finally { mdp = '' } })
  const demo = () => tenter(async () => entrer(await api.OuvrirDemo()))
  const dossier = () => tenter(async () => { E.etat = await api.ChoisirDossier() })
  const continuer = () => tenter(async () => { const c = await api.PreparerCoffre(mdp); vers('code'); code = c })
  const verifier = () => tenter(async () => { await api.VerifierCode(code); vers('nouveau') })
  const changer = () => tenter(async () => entrer(await api.OuvrirAvecCode(code, mdp)))
  const soumettre = (f: () => void) => (e: Event) => { e.preventDefault(); f() }
</script>

{#snippet deuxFois(l: string)}
  <!-- svelte-ignore a11y_autofocus -->
  <label class="f"><span>{l}</span><input type="password" bind:value={mdp} autofocus autocomplete="new-password" /><p class="hint">{MINI} caractères au moins. Une petite phrase est plus sûre et plus facile à retenir.</p></label>
  <label class="f"><span>Encore une fois</span><input type="password" bind:value={encore} autocomplete="new-password" />{#if encore && encore !== mdp}<p class="hint" style="color:var(--da)">Les deux mots de passe sont différents.</p>{/if}</label>
{/snippet}
{#snippet autres()}
  <div class="row" style="justify-content:space-between;margin:14px -10px 0">
    {#if premier}<button class="btn b3 s" onclick={() => (restaurer = true)}><Icone n="database-backup" />Restaurer une sauvegarde</button>
    {:else}<button class="btn b3 s" onclick={() => vers('oubli')}>Mot de passe oublié</button>{/if}
    <button class="btn b3 s" onclick={demo} disabled={occupe}><Icone n="play" />Essayer avec des données fictives</button>
  </div>
{/snippet}

<div class="ver">
  {#if vue === 'code'}
    <div class="bx w"><Code {code} bouton="Je l'ai noté, ouvrir l'application" faire={(c) => tenter(async () => entrer(await api.ConfirmerCode(c)))} {occupe} /></div>
  {:else if vue === 'oubli'}
    <div class="bx">
      <div class="logo"><Icone n="key-round" /></div>
      <h1>Mot de passe oublié</h1>
      <p class="sub" style="margin-bottom:20px">Tapez le code de secours noté à l'installation. Vous choisirez ensuite un nouveau mot de passe.</p>
      <form class="g" style="gap:14px" onsubmit={soumettre(verifier)}>
        <!-- svelte-ignore a11y_autofocus -->
        <label class="f"><span>Code de secours</span><input bind:value={code} autofocus autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX-XXXX" style="font-family:ui-monospace,Consolas,monospace;text-transform:uppercase" /></label>
        <button class="btn b1" disabled={!code.trim() || occupe}>Continuer</button>
        <button type="button" class="btn b3" onclick={() => vers('')}>Retour</button>
      </form>
      <button class="btn b3 s" style="margin:10px 0 0 -10px" onclick={() => (restaurer = true)}><Icone n="database-backup" />Restaurer une sauvegarde</button>
    </div>
  {:else if vue === 'nouveau'}
    <div class="bx">
      <div class="logo"><Icone n="key-round" /></div>
      <h1>Nouveau mot de passe</h1>
      <p class="sub" style="margin-bottom:20px">Le code de secours reste le même : gardez-le.</p>
      <form class="g" style="gap:14px" onsubmit={soumettre(changer)}>
        {@render deuxFois('Choisissez un mot de passe')}
        <button class="btn b1" style="height:42px" disabled={mdp.length < MINI || mdp !== encore || occupe}>Changer et ouvrir</button>
      </form>
    </div>
  {:else if premier}
    <div class="bx">
      <div class="logo"><Icone n="shield" /></div>
      <h1>Bienvenue dans Agend'agent</h1>
      <p class="sub" style="margin-bottom:20px">Vos données contiennent des informations personnelles. Elles sont chiffrées avec un mot de passe obligatoire.</p>
      <form class="g" style="gap:14px" onsubmit={soumettre(continuer)}>
        {@render deuxFois('Choisissez un mot de passe')}
        <div class="sm"><p class="fw">Vos données seront gardées ici</p><p class="mu" style="overflow-wrap:anywhere">{E.etat!.dossier}</p>{#if !E.etat!.portable}<button type="button" class="lien" onclick={dossier}>Choisir un autre dossier</button>{/if}</div>
        <button class="btn b1" style="height:42px" disabled={mdp.length < MINI || mdp !== encore || occupe}>{occupe ? 'Un instant…' : 'Continuer'}</button>
      </form>
      {@render autres()}
    </div>
  {:else}
    <div class="bx">
      <div class="logo"><Icone n="calendar-check" /></div>
      <h1>Agend'agent</h1>
      <p class="sub" style="margin-bottom:22px">Entrez votre mot de passe pour ouvrir vos données.</p>
      <form class="g" style="gap:14px" onsubmit={soumettre(ouvrir)}>
        <!-- svelte-ignore a11y_autofocus -->
        <label class="f"><span>Mot de passe</span><input type="password" bind:value={mdp} autofocus autocomplete="current-password" /></label>
        <button class="btn b1" style="height:42px" disabled={!mdp || occupe}><Icone n="log-in" />{occupe ? 'Ouverture…' : 'Ouvrir'}</button>
      </form>
      {@render autres()}
    </div>
  {/if}
</div>
{#if restaurer}<Restaurer onfermer={() => (restaurer = false)} />{/if}
