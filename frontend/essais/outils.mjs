// Lance le serveur d'essai (vrai moteur Go) et un navigateur Chrome.
import { spawn, execFileSync } from 'node:child_process'
import { chromium } from 'playwright-core'

const racine = new URL('../../', import.meta.url).pathname.replace(/%20/g, ' ')

export async function lancer({ largeur = 1440, hauteur = 900, sombre = false } = {}) {
  if (!process.env.ESSAI_PRET) execFileSync('go', ['build', '-o', 'build/bin/essai', './cmd/essai'], { cwd: racine, stdio: 'inherit' })
  const p = spawn(racine + 'build/bin/essai', [], { cwd: racine, stdio: ['ignore', 'pipe', 'inherit'] })
  const [url, dossier] = await new Promise((r) => { let t = ''; p.stdout.on('data', (d) => { t += d; const l = t.trim().split('\n'); if (l.length > 1) r(l) }) })
  const nav = await chromium.launch({ channel: 'chrome' })
  const ctx = await nav.newContext({ viewport: { width: largeur, height: hauteur }, locale: 'fr-FR', colorScheme: sombre ? 'dark' : 'light', reducedMotion: 'reduce' })
  const page = await ctx.newPage()
  const erreurs = []
  page.on('pageerror', (e) => erreurs.push(e.message))
  page.on('console', (m) => { if (m.type() === 'error' && !m.text().includes('404')) erreurs.push(m.text()) })
  page.setDefaultTimeout(4000)
  const regler = (quoi, v) => fetch(`${url}/essai/${quoi}`, { method: 'POST', body: new URLSearchParams({ v }) }).then((r) => r.json())
  const fin = async () => { await nav.close(); p.kill() }
  return { page, url, dossier, erreurs, regler, fin }
}
