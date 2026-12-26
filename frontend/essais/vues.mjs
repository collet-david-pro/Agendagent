// Photographie tous les écrans de la démonstration : node essais/vues.mjs <dossier> [largeur] [sombre]
import { lancer } from './outils.mjs'
const [, , sortie, largeur = '1440', mode = ''] = process.argv
const { page, url, erreurs, fin } = await lancer({ largeur: +largeur, hauteur: Math.round(+largeur * 0.62), sombre: mode === 'sombre' })
try {
  let n = 0
  const vue = async (nom) => { await page.mouse.move(720, 2); await page.waitForTimeout(250); await page.screenshot({ path: `${sortie}/${String(++n).padStart(2, '0')}-${nom}.png` }) }
  const menu = (t) => page.locator('.side nav').getByRole('button', { name: t }).click()
  await page.goto(url)
  await vue('premier')
  await page.getByRole('button', { name: 'Essayer avec' }).click()
  await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
  await vue('bord')
  await page.locator('.page').evaluate((e) => e.scrollTo(0, 9999)); await vue('bord-bas')
  await page.getByRole('button', { name: '3 juin' }).click(); await vue('bord-juin')
  await page.getByRole('button', { name: '14 janvier' }).click()
  await menu('Planning du jour'); await vue('planning')
  await page.getByRole('button', { name: 'Par secteur' }).click(); await vue('planning-secteur')
  await menu('Absences'); await vue('absences')
  await menu('Missions'); await vue('missions')
  await page.locator('tr.lk').first().click(); await vue('mission'); await page.keyboard.press('Escape')
  await menu('Agents'); await vue('agents')
  await page.getByRole('button', { name: 'Isabelle Costa' }).click(); await vue('fiche')
  for (const [t, c] of [['Emploi du temps', 'edt'], ['Calendrier annuel', 'cal'], ['Absences et heures', 'heures'], ['Documents', 'docs']]) { await page.getByRole('tab', { name: t }).click(); await vue('fiche-' + c) }
  await menu('Emplois du temps'); await page.locator('.bk').first().click(); await vue('plage'); await page.keyboard.press('Escape')
  await menu('Calendrier annuel'); await page.getByRole('button', { name: "Jours d'ouverture" }).click(); await vue('calendrier')
  await menu('Secteurs'); await vue('secteurs')
  await menu('Documents'); await vue('documents')
  await menu('Impressions'); await vue('impressions')
  await page.getByRole('button', { name: 'Voir', exact: true }).first().click(); await page.locator('.pv canvas').waitFor(); await page.waitForTimeout(600); await vue('apercu')
  await page.keyboard.press('Escape')
  await menu('Préparer'); await vue('preparer')
  await menu('Paramètres')
  for (const t of await page.getByRole('tab').allTextContents()) { await page.getByRole('tab', { name: t }).click(); await vue('param') }
  await menu('Aide'); await vue('aide')
  await page.getByRole('button', { name: 'Saisir une absence' }).first().click(); await page.locator('.dlg select').first().selectOption({ index: 1 }); await vue('absence')
  // Rien ne doit dépasser en largeur.
  console.log('débordement :', await page.evaluate(() => document.documentElement.scrollWidth > innerWidth))
} finally {
  if (erreurs.length) console.log('ERREURS', [...new Set(erreurs)])
  await fin()
}
