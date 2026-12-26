<script lang="ts">
  // Le code de secours, montré une seule fois et retapé pour prouver qu'il est noté.
  import Icone from './Icone.svelte'
  let { code, bouton, faire, occupe = false }: { code: string; bouton: string; faire: (c: string) => void; occupe?: boolean } = $props()
  let retape = $state('')
  const net = (s: string) => s.toUpperCase().replace(/[^A-Z0-9]/g, '')
</script>

<form onsubmit={(e) => { e.preventDefault(); if (net(retape) === net(code)) faire(retape) }}>
  <p class="gros" style="display:flex;gap:12px;align-items:flex-start;margin-bottom:18px"><Icone n="triangle-alert" taille={30} />Notez ce code sur papier maintenant. Il ne sera plus jamais affiché.</p>
  <div class="code">{code}</div>
  <p style="font-size:17px;line-height:1.5;margin:18px 0"><b>Si vous perdez le mot de passe et ce code, toutes les données sont perdues.</b> Personne ne pourra les récupérer. Gardez ce papier au coffre, pas sur l'ordinateur.</p>
  <label class="f"><span>Retapez le code pour prouver que vous l'avez noté</span><input data-premier bind:value={retape} onpaste={(e) => e.preventDefault()} autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX-XXXX" style="height:48px;font:600 19px ui-monospace,Consolas,monospace;letter-spacing:.05em;text-transform:uppercase" /></label>
  <button class="btn b1" style="height:44px;margin-top:18px" disabled={net(retape) !== net(code) || occupe}><Icone n="check" />{bouton}</button>
</form>
