// Les fenêtres de réglages, la recherche et l'impression, sur la démonstration.
// Complète parcours.mjs. Lancer : make essai
import assert from 'node:assert/strict'
import { readFileSync, writeFileSync } from 'node:fs'
import { lancer } from './outils.mjs'

const { page, url, dossier, erreurs, regler, fin } = await lancer()
const bouton = (t) => page.getByRole('button', { name: t, exact: true })
const menu = (t) => page.locator('.side nav').getByRole('button', { name: t }).click()
const onglet = async (t) => { await menu('Paramètres'); await page.getByRole('tab', { name: t }).click() }
const dlg = () => page.locator('.dlg').last()
const champ = (l) => dlg().getByLabel(new RegExp('^\\s*' + l + '(?![a-zà-ÿ ,])')).first()
const valider = (t = 'Enregistrer') => dlg().locator('footer').getByRole('button', { name: t, exact: true }).click()
const ferme = () => page.locator('.ov').waitFor({ state: 'detached' })
const dit = (t) => page.locator('.toast:not(.err)', { hasText: t }).last().waitFor()
const voit = (t) => page.getByText(t).first().waitFor()
const api = (m, ...a) => page.evaluate(([m, a]) => window.go.app.App[m](...a), [m, a])
const ctx = () => api('Contexte', '', 0)
let n = 0
async function etape(nom, f) {
  try { await f(); assert.deepEqual(erreurs, []) } catch (e) {
    await page.screenshot({ path: '/tmp/agendagent-echec2.png' })
    console.error(`ÉCHEC : ${nom}\n${e.message}\nVoir /tmp/agendagent-echec2.png`, erreurs)
    await fin(); process.exit(1)
  }
  console.log('ok  ' + nom); n++
}

await page.goto(url)
await page.getByRole('button', { name: 'Essayer avec' }).click()
await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()

await etape('changer ce que vaut un 100 % recalcule les écarts', async () => {
  await onglet("Types d'agents")
  await page.locator('tr', { hasText: 'Titulaire' }).click()
  await dlg().getByLabel('Un 100 % vaut, heures').fill('1593'); await valider(); await dit('écarts'); await ferme()
  const b = (await api('Bilans', (await ctx()).an.debut, 0)).map((x) => x.bilan)
  assert(b.some((x) => x.du === 1593 * 60))
  await bouton('Ajouter un type').click(); await champ('Nom').fill('Titulaire logé'); await dlg().getByLabel('Un 100 % vaut, heures').fill('1700'); await valider(); await ferme()
  assert.equal((await ctx()).types.length, 3)
})
await etape('activités : ajout, retrait, retour', async () => {
  await onglet('Activités')
  await bouton('Ajouter une activité').click(); await champ('Nom').fill('Espaces verts')
  await dlg().getByRole('button', { name: 'Icône leaf' }).click(); await valider(); await ferme(); await voit('Espaces verts')
  const li = page.locator('.li', { hasText: 'Espaces verts' })
  await li.getByRole('button').click(); await dlg().getByRole('button', { name: 'Retirer' }).click(); await valider('Retirer'); await ferme()
  assert((await ctx()).activites.find((a) => a.nom === 'Espaces verts').archivee)
})
await etape('pause obligatoire', async () => {
  await page.getByLabel('Durée (minutes)').fill('30'); await bouton('Enregistrer').click(); await dit('Pause enregistrée')
  assert.equal((await ctx()).pause.minutes, 30)
})
await etape("horaires d'ouverture, début d'année, rappel", async () => {
  await onglet('Année')
  await page.getByLabel('samedi', { exact: false }).first().check()
  await bouton('Enregistrer').click(); await dit("Horaires d'ouverture")
  assert((await ctx()).etabs[0].jours[5].ouvert)
  await page.getByLabel('Rappel renforcé').fill('2027-05-15'); await page.keyboard.press('Tab')
  await dit('Rappel'); assert.equal((await ctx()).reglages.rappel, '05-15')
  await page.getByLabel("Début de l'année").selectOption('01-01'); await valider('Annuler'); await ferme()
  assert.equal((await ctx()).reglages.debutAnnee, '09-01')
})
await etape('signataires', async () => {
  await onglet('Signataires')
  await bouton('Ajouter').click(); await champ('Nom').fill('Paul Essai'); await champ('Fonction').fill('Adjoint')
  await dlg().getByLabel('Proposé par défaut').check(); await valider(); await ferme()
  assert.equal((await ctx()).signataires[0].nom, 'Paul Essai')
})
await etape("fiche de l'établissement et logo", async () => {
  await onglet('Établissements')
  await page.getByLabel('Collectivité', { exact: true }).fill('Département de démonstration'); await bouton('Enregistrer').click(); await dit('Établissement enregistré')
  const png = dossier + '/logo.png'
  const b64 = await page.evaluate(() => { const c = document.createElement('canvas'); c.width = c.height = 40; const x = c.getContext('2d'); x.fillStyle = '#4f46e5'; x.fillRect(0, 0, 40, 40); return c.toDataURL('image/png').split(',')[1] })
  writeFileSync(png, Buffer.from(b64, 'base64')); await regler('fichier', png)
  await bouton('Choisir').first().click(); await dit('Logo enregistré')
  await page.waitForFunction(() => document.querySelector('.logoimg')?.naturalWidth === 40)
})
await etape('vacances saisies à la main', async () => {
  await menu('Calendrier annuel'); await page.getByRole('button', { name: "Jours d'ouverture" }).click()
  await bouton('Ajouter').click(); await champ('Nom').fill('Pont'); await champ('Premier jour').fill('2027-03-12'); await champ('Dernier jour').fill('2027-03-12'); await valider(); await ferme(); await voit('Pont')
  const c = await api('CalendrierEtab', (await ctx()).etabs[0].id, (await ctx()).an.debut)
  assert.notEqual(c.jours.find((j) => j.x === '2027-03-12').info.type, 'ouvert')
})
await etape('un jour férié peut être forcé', async () => {
  await page.locator('[data-jour="2027-05-06"]').click()
  await dlg().getByLabel('Journée classique').check(); await valider(); await ferme()
  const c = await api('CalendrierEtab', (await ctx()).etabs[0].id, (await ctx()).an.debut)
  assert.equal(c.jours.find((j) => j.x === '2027-05-06').info.type, 'ouvert')
})
await etape('renommer un document', async () => {
  await menu('Documents'); await page.locator('tr', { hasText: 'Contrat Julie' }).getByRole('button', { name: /^Renommer/ }).click()
  await champ('Nom').fill('Contrat de Julie, 2026'); await valider('Renommer'); await ferme(); await voit('Contrat de Julie, 2026')
})
await etape('recherche', async () => {
  const r = page.getByLabel('Rechercher', { exact: true })
  await r.fill('benali'); await voit('Karim Benali'); await r.press('Enter')
  await page.getByRole('heading', { name: 'Karim Benali' }).waitFor()
  await r.fill('neons'); await page.locator('.res button').first().click(); await voit('Mission n°'); await page.keyboard.press('Escape'); await ferme()
})
await etape('aucune absence sur le planning remis aux agents', async () => {
  await menu('Planning du jour'); await page.getByLabel('Comme le voient les agents').check()
  assert.equal(await page.locator('.pl.abs').count(), 0)
  assert.equal(await page.getByText('Maladie').count(), 0)
})
await etape('impression : une page par feuille, au bon format', async () => {
  await page.evaluate(() => { window.print = () => { window.imprime = true } })
  await menu('Impressions')
  await page.getByLabel("Toute l'équipe").check()
  await bouton('Voir').first().click(); await page.locator('.pv canvas').first().waitFor()
  await bouton('Imprimer').click(); await page.waitForFunction(() => window.imprime, null, { timeout: 20000 })
  const pages = await page.locator('#papier img').count()
  assert.equal(pages, (await ctx()).agents.length)
  const f = dossier + '/impression.pdf'
  await page.pdf({ path: f, preferCSSPageSize: true, printBackground: true })
  const t = readFileSync(f, 'latin1')
  assert.equal((t.match(/\/Type\s*\/Page\b/g) ?? []).length, pages, 'une feuille par agent, sans page blanche')
  const [, l, h] = t.match(/\/MediaBox\s*\[\s*0 0 ([\d.]+) ([\d.]+)/)
  assert(Math.abs(l - 842) < 4 && Math.abs(h - 595) < 4, `A4 paysage attendu : ${l} × ${h}`)
  await page.keyboard.press('Escape')
})
await etape('la version se vérifie et se coupe', async () => {
  await onglet('Versions'); await page.getByLabel('Vérifier au démarrage').uncheck(); await page.waitForTimeout(200)
  assert.equal((await ctx()).reglages.verifierVersion, false)
  assert(await bouton('Vérifier maintenant').isDisabled())
})
await fin()
console.log(`\n${n} étapes réussies`)
