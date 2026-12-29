// Parcours complet, avec le vrai moteur : de la première ouverture à la rentrée
// suivante. Tout est fictif. Lancer : make essai
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import assert from 'node:assert/strict'
import { lancer } from './outils.mjs'

const { page, url, dossier, erreurs, regler, fin } = await lancer()
const MDP = 'une petite phrase', MDP2 = 'une autre phrase'

// ---------- raccourcis ----------
const bouton = (t, o = {}) => page.getByRole('button', { name: t, exact: true, ...o })
const menu = (t) => page.locator('.side nav').getByRole('button', { name: t }).click()
const dlg = () => page.locator('.dlg').last()
// Le libellé peut être suivi d'une aide.
const champ = (l) => dlg().getByLabel(new RegExp('^\\s*' + l.replace(/[()]/g, '\\$&') + '(?![a-zà-ÿ ,])')).first()
const valider = (t = 'Enregistrer') => dlg().locator('footer').getByRole('button', { name: t, exact: true }).click()
const ferme = () => page.locator('.ov').waitFor({ state: 'detached' })
const dit = (t) => page.locator('.toast:not(.err)', { hasText: t }).last().waitFor()
const refuse = (t) => page.locator('.toast.err', { hasText: t }).last().waitFor()
const voit = (t) => page.getByText(t).first().waitFor()
const api = (m, ...a) => page.evaluate(([m, a]) => window.go.app.App[m](...a), [m, a])
const ctx = (annee = '') => api('Contexte', annee, 0)
const heure = async (l, v) => { await champ(l).fill(v) }
let etapes = 0
async function etape(nom, f) {
  try { await f() } catch (e) {
    await page.screenshot({ path: '/tmp/agendagent-echec.png' })
    console.error(`ÉCHEC : ${nom}\n${e.message}\nVoir /tmp/agendagent-echec.png`, erreurs)
    await fin(); process.exit(1)
  }
  if (erreurs.length) { console.error(`ERREUR JS pendant : ${nom}`, erreurs); await fin(); process.exit(1) }
  console.log('ok  ' + nom); etapes++
}
let code = ''
const ouvrirAvec = async (m) => { await page.getByLabel('Mot de passe').fill(m); await bouton('Ouvrir').click() }

// ---------- première ouverture ----------
await regler('date', '2026-10-05 09:00') // un lundi
await etape('mot de passe obligatoire', async () => {
  await page.goto(url)
  await page.getByLabel('Choisissez un mot de passe').fill('court')
  assert(await bouton('Continuer').isDisabled())
  await page.getByLabel('Choisissez un mot de passe').fill(MDP)
  await page.getByLabel('Encore une fois').fill(MDP + 'x')
  await voit('Les deux mots de passe sont différents')
  await page.getByLabel('Encore une fois').fill(MDP)
  await bouton('Continuer').click()
})
await etape('code de secours retapé, collage refusé', async () => {
  code = (await page.locator('.code').innerText()).trim()
  assert.match(code, /^([A-Z0-9]{4}-){3}[A-Z0-9]{4}$/)
  const c = page.getByLabel('Retapez le code')
  await c.evaluate((e, v) => { const d = new DataTransfer(); d.setData('text', v); e.dispatchEvent(new ClipboardEvent('paste', { clipboardData: d, bubbles: true, cancelable: true })) }, code)
  assert.equal(await c.inputValue(), '')
  assert(await page.getByRole('button', { name: "Je l'ai noté" }).isDisabled())
  await c.fill(code.toLowerCase().replaceAll('-', ' '))
  await page.getByRole('button', { name: "Je l'ai noté" }).click()
})
await etape('premier établissement', async () => {
  await page.getByLabel('Nom').fill('Collège des Essais')
  await page.getByLabel('Ville').fill('Villeneuve')
  await page.getByLabel('Académie').selectOption('Amiens')
  await bouton('Continuer').click()
  await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
  assert.equal((await ctx()).an.libelle, '2026-2027')
})

// ---------- lieux ----------
await etape('bâtiment, salles, secteurs', async () => {
  await menu('Secteurs')
  await bouton('Ajouter un bâtiment').first().click()
  await champ('Nom').fill('Bâtiment principal'); await valider(); await ferme()
  await bouton('Ajouter des salles').click()
  await champ('Étage').fill('1er étage')
  await dlg().getByLabel('Nom, ou plusieurs').fill('Salle 101, Salle 102, Salle 103'); await valider(); await ferme()
  await bouton('Ajouter un secteur').click()
  await champ('Nom').fill('1er étage')
  await dlg().getByRole('button', { name: 'Tout cocher' }).click()
  await valider(); await ferme()
  await bouton('Ajouter un secteur').click()
  await champ('Nom').fill('Self'); await valider(); await ferme()
  const c = await ctx()
  assert.deepEqual(c.secteurs.map((s) => [s.code, s.salles.length]), [['A', 3], ['B', 0]])
})

// ---------- agents ----------
await etape('agent titulaire à 80 %', async () => {
  await menu('Agents')
  await bouton('Ajouter un agent').first().click()
  await champ('Prénom').fill('Alice'); await champ('Nom').fill('Martin'); await champ('Fonction').fill('Agente polyvalente')
  await champ('Quotité (%)').fill('80')
  await valider(); await dit('Agent ajouté')
  await page.getByRole('heading', { name: 'Alice Martin' }).waitFor()
})
await etape('plage tirée à la souris, appliquée aux autres jours', async () => {
  const c = await page.locator('.col[data-col="0"]').boundingBox()
  await page.mouse.move(c.x + 40, c.y + 40); await page.mouse.down(); await page.mouse.move(c.x + 40, c.y + 150, { steps: 5 }); await page.mouse.up()
  await dlg().getByText('Nouvelle plage, lundi').waitFor()
  await heure('Début', '07:00'); await heure('Fin', '12:00')
  await dlg().getByText('1er étage').click()
  for (const j of ['mardi', 'mercredi', 'jeudi', 'vendredi']) await dlg().getByLabel(j).check()
  await valider(); await dit('Emploi du temps enregistré'); await ferme()
  assert.equal(await page.locator('.bk').count(), 5)
})
await etape('chevauchement refusé, dépassement signalé', async () => {
  await bouton('Ajouter une plage').click()
  await heure('Début', '11:00'); await heure('Fin', '14:00')
  await dlg().getByText('Cette plage en recouvre une autre').waitFor()
  assert(await dlg().getByRole('button', { name: 'Enregistrer' }).isDisabled())
  await heure('Début', '12:30'); await heure('Fin', '22:00')
  await dlg().getByText('on dépasse les horaires').waitFor()
  await heure('Fin', '15:30')
  for (const j of ['mardi', 'jeudi', 'vendredi']) await dlg().getByLabel(j).check()
  await valider(); await ferme()
  const h = await api('Horaires', 1, (await ctx()).an.debut, '')
  assert.equal(h.bilan.semaine, 5 * 300 + 4 * 180)
  assert.equal(h.bilan.du, Math.round(1607 * 60 * 0.8))
})
await etape('journée de permanence', async () => {
  await bouton('Permanences').click()
  await bouton('Ajouter une plage').click()
  await heure('Début', '08:00'); await heure('Fin', '12:00'); await valider(); await ferme()
  assert.equal((await api('Horaires', 1, (await ctx()).an.debut, '')).bilan.permanence, 240)
})
await etape('titulaire de nuit, horaires copiés puis corrigés', async () => {
  await menu('Agents'); await bouton('Ajouter un agent').click()
  await champ('Prénom').fill('Bruno'); await champ('Nom').fill('Petit'); await valider()
  await page.getByRole('heading', { name: 'Bruno Petit' }).waitFor()
  await bouton("Copier celui d'un autre agent").click()
  await valider('Copier'); await dit('Emploi du temps copié'); await ferme()
  assert.equal(await page.locator('.bk').count(), 9)
  await page.locator('.col[data-col="4"] .bk').last().click()
  await heure('Début', '22:00'); await heure('Fin', '06:00')
  await dlg().getByText('Plage de nuit').waitFor()
  await valider(); await ferme()
  await page.locator('.bk.suite').waitFor()
  assert.equal((await api('Horaires', 2, (await ctx()).an.debut, '')).bilan.semaine, 5 * 300 + 3 * 180 + 480)
})
await etape('contractuel : remplacement et contrat obligatoires', async () => {
  await menu('Agents'); await bouton('Ajouter un agent').click()
  await champ('Prénom').fill('Chloé'); await champ('Nom').fill('Durand')
  await champ('Statut').selectOption({ label: 'Contractuel' })
  assert(await dlg().getByRole('button', { name: 'Enregistrer' }).isDisabled())
  await champ('Il remplace').selectOption({ label: 'Poste vacant' })
  await champ('Début du contrat').fill('2026-10-01'); await champ('Fin du contrat').fill('2027-03-31')
  await dlg().getByLabel('Heures par semaine, heures').fill('30')
  await valider(); await page.getByRole('heading', { name: 'Chloé Durand' }).waitFor()
  await bouton("Copier celui d'un autre agent").click()
  await champ('Reprendre celui de').selectOption({ label: 'Alice Martin' }); await valider('Copier'); await ferme()
  const b = (await api('Horaires', 3, (await ctx()).an.debut, '')).bilan
  assert.equal(b.contratHebdo, 1800)
  await voit('avec le contrat')
})

// ---------- calendrier ----------
await etape('permanences sur plusieurs jours', async () => {
  await menu('Calendrier annuel')
  await page.getByRole('button', { name: "Jours d'ouverture" }).click()
  await page.getByLabel('Choisir plusieurs jours').check()
  for (const x of ['2026-10-20', '2026-10-21']) await page.locator(`[data-jour="${x}"]`).click()
  await bouton('Modifier ces jours').click()
  await dlg().getByLabel('Alice Martin').check()
  await valider(); await dit('2 jours modifiés'); await ferme()
  const c = await api('CalendrierAgent', 1, (await ctx()).an.debut)
  assert.equal(c.jours.find((j) => j.x === '2026-10-20').minutes, 240)
  assert.equal(c.bilan.permanences, 2)
})
await etape('un jour férié ne compte pas', async () => {
  const c = await api('CalendrierAgent', 1, (await ctx()).an.debut)
  assert.equal(c.jours.find((j) => j.x === '2026-11-11').minutes, 0)
})
await etape("horaires particuliers d'un seul jour", async () => {
  await page.getByRole('button', { name: 'Par agent' }).click()
  await page.locator('.ph select').selectOption({ label: 'Alice Martin' })
  await page.locator('[data-jour="2026-10-12"]').click()
  await dlg().getByRole('button', { name: 'Retirer cette plage' }).last().click()
  await valider('Enregistrer ce jour'); await dit('Ce jour est modifié'); await ferme()
  const c = await api('CalendrierAgent', 1, (await ctx()).an.debut)
  assert.equal(c.jours.find((j) => j.x === '2026-10-12').minutes, 300)
  assert.equal(c.jours.find((j) => j.x === '2026-10-19')?.absence ?? '', '')
})

// ---------- absences ----------
await etape('absence avec rattrapage, puis heures en plus', async () => {
  await bouton('Saisir une absence').first().click()
  await champ('Agent').selectOption({ label: 'Alice Martin' })
  await dlg().getByText('Avec rattrapage').click()
  await dlg().getByText('Son compteur passera').waitFor()
  await valider("Enregistrer l'absence"); await dit('Absence de Alice Martin enregistrée'); await ferme()
  let a = await api('Absences', (await ctx()).an.debut, 0)
  assert.equal(a.compteurs.find((c) => c.agent === 1).solde, -480)
  await menu('Absences')
  await bouton('Heures en plus').click()
  await champ('Agent').selectOption({ label: 'Alice Martin' })
  await dlg().getByLabel('Durée, heures').fill('3'); await valider(); await ferme()
  a = await api('Absences', (await ctx()).an.debut, 0)
  assert.equal(a.compteurs.find((c) => c.agent === 1).solde, -300)
})
await etape('coefficient de rattrapage : 1,5, valeur libre, saisie refusée, puis retour à 1', async () => {
  const solde = async () => (await api('Absences', (await ctx()).an.debut, 0)).compteurs.find((c) => c.agent === 1).solde
  const ligne = () => page.locator('tr.lk', { hasText: '+' }).first()
  await ligne().click()
  await dlg().getByRole('button', { name: '1,5', exact: true }).click()
  await dlg().getByText('= 4 h 30').waitFor()
  await valider(); await ferme()
  assert.equal(await solde(), -210)
  await page.getByText('3 h × 1,5').waitFor()
  await ligne().click()
  await dlg().getByRole('button', { name: 'Autre', exact: true }).click()
  await dlg().getByLabel('Autre coefficient').fill('9')
  await dlg().getByText('entre 0,1 et 5').waitFor()
  assert(await dlg().getByRole('button', { name: 'Enregistrer', exact: true }).isDisabled())
  await dlg().getByLabel('Autre coefficient').fill('0,5'); await valider(); await ferme()
  assert.equal(await solde(), -390)
  await ligne().click()
  assert.equal(await dlg().getByLabel('Autre coefficient').inputValue(), '0,5')
  await dlg().getByRole('button', { name: '1', exact: true }).click(); await valider(); await ferme()
  assert.equal(await solde(), -300)
})
await etape("absence de quelques heures, sans rattrapage : le tableau de bord dit ce qui n'est pas fait", async () => {
  await bouton('Saisir une absence').first().click()
  await champ('Agent').selectOption({ label: 'Bruno Petit' })
  await dlg().getByLabel('De telle heure à telle heure').check()
  await heure('De', '07:00'); await heure('À', '09:00')
  await valider("Enregistrer l'absence"); await ferme()
  const a = await api('Absences', (await ctx()).an.debut, 0)
  assert.equal(a.compteurs.find((c) => c.agent === 2).solde, 0)
  assert.equal(a.mouvements.length, 3)
  await menu('Tableau de bord')
  await voit('Absents aujourd')
})

// ---------- missions ----------
await etape('mission le soir avec rattrapage : ordre de mission', async () => {
  await menu('Missions'); await bouton('Nouvelle mission').click()
  await champ('Intitulé').fill('Préparer la salle pour la réunion')
  await dlg().getByLabel('Bruno Petit').check()
  await champ('Début').fill('2026-10-06'); await champ('Échéance').fill('2026-10-06')
  await dlg().getByLabel('Horaires précis').check()
  await heure('De', '17:00'); await heure('À', '19:00')
  await dlg().getByText('En dehors des horaires').waitFor()
  await dlg().getByLabel("Donne droit à un rattrapage").check()
  await dlg().getByRole('button', { name: '1,25', exact: true }).click()
  await dlg().getByText('comptées 2 h 30').waitFor()
  await valider("Enregistrer et voir l'ordre de mission")
  await page.locator('.pv canvas').first().waitFor()
  await page.getByRole('button', { name: 'Fermer' }).click()
  assert.equal((await ctx()).documents.length, 1)
})
await etape('suivi, note, mission réalisée : heures au compteur', async () => {
  await page.locator('tr.lk').first().click()
  await dlg().getByLabel('Note', { exact: true }).fill('Tables sorties'); await dlg().getByRole('button', { name: 'Ajouter', exact: true }).click()
  await dlg().getByText('Tables sorties').waitFor()
  await dlg().getByRole('button', { name: 'Réalisée' }).click()
  await dit('Mission réalisée : 2 h 30')
  await page.keyboard.press('Escape'); await ferme()
  const a = await api('Absences', (await ctx()).an.debut, 0), c = a.compteurs.find((c) => c.agent === 2)
  assert.equal(c.solde + c.avenir, 150)
})

// ---------- documents ----------
const pdf = dossier + '/essai.pdf'
await etape('PDF : aperçu, A3, enregistrement', async () => {
  await regler('fichier', pdf)
  await menu('Impressions')
  for (const i of [0, 1, 2]) {
    await bouton('Voir').nth(i).click(); await page.locator('.pv canvas').first().waitFor()
    await page.locator('.pv').getByRole('button', { name: 'A3' }).click(); await page.waitForTimeout(500); await page.locator('.pv canvas').first().waitFor()
    if (!i) { await bouton('Enregistrer').click(); await dit('est enregistré') }
    await page.keyboard.press('Escape'); await page.locator('.pv').waitFor({ state: 'detached' })
  }
  assert.equal(readFileSync(pdf).subarray(0, 5).toString(), '%PDF-')
})
await etape('bilan RH : mot de passe exigé', async () => {
  const f = dossier + '/rh.pdf'
  await regler('fichier', f)
  await bouton('Préparer').click(); await valider('Voir le bilan')
  await page.locator('.pv canvas').first().waitFor()
  await bouton('Enregistrer').click()
  await champ('Mot de passe du fichier').fill('secret-rh'); await champ('Encore une fois').fill('secret-rh')
  await valider(); await dit('est enregistré'); await ferme()
  assert(readFileSync(f).includes('/Encrypt'), 'le PDF doit être chiffré')
  await page.keyboard.press('Escape')
})
await etape('ordre de mission signé et contrat rangés, fichiers chiffrés', async () => {
  await regler('fichier', pdf)
  await menu('Documents')
  await page.getByRole('button', { name: 'Ajouter le signé' }).click()
  await dlg().getByRole('button', { name: 'Choisir un fichier PDF' }).click(); await champ("Nom dans l'application").waitFor()
  await valider('Ajouter'); await dit('Document rangé'); await ferme()
  await bouton('Ajouter un document').click()
  await champ('Agent').selectOption({ label: 'Chloé Durand' })
  await dlg().getByRole('button', { name: 'Choisir un fichier PDF' }).click(); await champ("Nom dans l'application").fill('Contrat Chloé')
  await valider('Ajouter'); await ferme()
  const c = await ctx()
  assert.equal(c.documents.length, 3); assert(c.missions[0].signe)
  const d = c.reglages.dossierDocuments
  for (const f of readdirSync(d, { recursive: true })) { const p = `${d}/${f}`; if (statSync(p).isFile()) assert.notEqual(readFileSync(p).subarray(0, 5).toString(), '%PDF-', p) }
  await page.locator('tr.lk', { hasText: 'Contrat Chloé' }).click()
  await page.locator('.pv canvas').first().waitFor(); await page.keyboard.press('Escape')
})
await etape('un fichier qui n’est pas un PDF est refusé', async () => {
  await regler('fichier', dossier + '/configuration.json')
  await bouton('Ajouter un document').click()
  await champ('Agent').selectOption({ label: 'Chloé Durand' })
  await dlg().getByRole('button', { name: 'Choisir un fichier PDF' }).click(); await valider('Ajouter')
  await refuse("n'est pas un PDF"); await page.keyboard.press('Escape'); await ferme()
})

// ---------- horaires datés ----------
await etape("nouveaux horaires à partir d'une date", async () => {
  await page.evaluate(() => window.go.app.App.SauverReglage('mise_en_place', '')).catch(() => {})
  await menu('Emplois du temps')
  await page.locator('.ph select').selectOption({ label: 'Alice Martin' })
  await page.getByLabel("Les changements s'appliquent").fill('2027-01-04'); await page.getByText('Ce qui précède cette date ne bouge pas').waitFor()
  await page.locator('.col[data-col="0"] .bk').first().click()
  await heure('Début', '08:00'); await valider(); await dit('Emploi du temps enregistré'); await ferme()
  const c = await api('CalendrierAgent', 1, (await ctx()).an.debut), m = (x) => c.jours.find((j) => j.x === x).minutes
  assert.equal(m('2026-12-07'), 480); assert.equal(m('2027-01-04'), 420)
})

// ---------- sécurité ----------
await etape('sauvegarde, modification, restauration', async () => {
  await menu('Paramètres'); await page.getByRole('tab', { name: 'Documents et sauvegardes' }).click()
  await bouton('Sauvegarder maintenant').click(); await dit('Sauvegarde faite')
  const d = (await ctx()).reglages.dossierSauvegardes, z = readdirSync(d).filter((f) => f.endsWith('.zip')).sort().at(-1)
  await regler('fichier', `${d}/${z}`)
  await menu('Agents'); await bouton('Ajouter un agent').click(); await champ('Nom').fill('Provisoire'); await valider()
  await page.getByRole('heading', { name: 'Provisoire' }).waitFor()
  await menu('Paramètres')
  await bouton('Restaurer').click()
  await dlg().getByRole('button', { name: 'Choisir le fichier' }).click()
  await dlg().getByLabel('Mot de passe de cette sauvegarde').fill('mauvais mot'); await valider('Restaurer')
  await refuse('mot de passe')
  await dlg().getByLabel('Mot de passe de cette sauvegarde').fill(MDP); await valider('Restaurer')
  await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
  assert.equal((await ctx()).agents.length, 3)
})
await etape('verrouillage, mauvais mot de passe', async () => {
  await bouton('Verrouiller').click()
  await ouvrirAvec('pas le bon'); await page.locator('.toast.err').last().waitFor()
  await assert.rejects(ctx())
  await ouvrirAvec(MDP); await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
})
await etape('mot de passe oublié : code de secours', async () => {
  await bouton('Verrouiller').click(); await bouton('Mot de passe oublié').click()
  await page.getByLabel('Code de secours').fill('AAAA-BBBB-CCCC-DDDD'); await bouton('Continuer').click()
  await page.locator('.toast.err').last().waitFor()
  await page.getByLabel('Code de secours').fill(code); await bouton('Continuer').click()
  await page.getByLabel('Choisissez un mot de passe').fill(MDP2); await page.getByLabel('Encore une fois').fill(MDP2)
  await bouton('Changer et ouvrir').click(); await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
})
await etape("nouveau code de secours : l'ancien ne marche plus", async () => {
  await menu('Paramètres'); await page.getByRole('tab', { name: 'Sécurité' }).click()
  await bouton('Créer un nouveau code').click()
  await champ('Mot de passe actuel').fill(MDP2); await valider('Créer le code')
  const neuf = (await page.locator('.code').innerText()).trim()
  await page.getByLabel('Retapez le code').fill(neuf); await page.getByRole('button', { name: "Je l'ai noté" }).click(); await dit('Nouveau code'); await ferme()
  await bouton('Verrouiller').click()
  await assert.rejects(api('VerifierCode', code)); await api('VerifierCode', neuf)
  await ouvrirAvec(MDP2); await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
})

// ---------- la rentrée suivante ----------
await etape("préparer l'année suivante sans toucher à celle-ci", async () => {
  await menu('Préparer'); await page.getByRole('button', { name: 'Ouvrir les emplois du temps' }).click()
  await voit('Vous préparez 2027-2028')
  await page.locator('.ph select').selectOption({ label: 'Alice Martin' })
  await page.locator('.col[data-col="0"] .bk').first().click()
  await heure('Début', '06:00'); await valider(); await ferme()
  const m = async (an, x) => (await api('CalendrierAgent', 1, an)).jours.find((j) => j.x === x).minutes
  assert.equal(await m('2026-09-01', '2027-06-14'), 420); assert.equal(await m('2027-09-01', '2027-09-06'), 540)
  await bouton("Revenir à l'année en cours").click()
})
await etape('bascule du 1er septembre', async () => {
  await regler('date', '2027-09-02 08:00')
  await bouton('Verrouiller').click(); await ouvrirAvec(MDP2)
  await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
  const c = await ctx()
  assert.equal(c.an.libelle, '2027-2028')
  assert.deepEqual(c.annees.map((a) => a.etat), ['passee', 'courante', 'future'])
  assert.equal(c.agents.find((a) => a.id === 3).dansAnnee, false, 'un contrat ne se renouvelle pas')
  assert((await api('Absences', c.an.debut, 0)).compteurs.every((x) => !x.solde), 'compteurs remis à zéro')
  await menu('Agents'); await voit('Sans contrat en 2027-2028')
})
await etape("l'année passée se lit mais ne s'écrit plus", async () => {
  await page.getByLabel('Année affichée').selectOption({ label: '2026-2027' })
  await voit('Année 2026-2027, terminée'); await voit('Chloé Durand')
  assert.equal(await bouton('Ajouter un agent').count(), 0)
  assert.equal((await api('Absences', '2026-09-01', 0)).compteurs.find((c) => c.agent === 1).solde, -300)
  await assert.rejects(api('SauverPlus', { id: 0, agent: 1, date: '2027-01-05', minutes: 60, motif: 'x', mission: 0 }))
  await menu('Impressions'); await bouton('Voir').first().click(); await page.locator('.pv canvas').first().waitFor(); await page.keyboard.press('Escape')
  await bouton("Revenir à l'année en cours").click()
})

// ---------- départ, second établissement, démonstration ----------
await etape("départ d'un agent : dossier PDF, puis suppression définitive", async () => {
  await menu('Agents'); await page.getByRole('button', { name: 'Chloé Durand' }).click()
  await bouton('Archiver').click(); await valider("Archiver l'agent")
  await page.locator('.pv canvas').first().waitFor(); await page.getByRole('button', { name: 'Fermer' }).click()
  await bouton('Supprimer').click()
  assert(await dlg().getByRole('button', { name: 'Supprimer définitivement' }).isDisabled())
  await dlg().getByLabel('Pour confirmer').fill('chloé durand'); await valider('Supprimer définitivement'); await dit('Agent supprimé')
  assert.equal((await ctx()).agents.length, 2)
})
await etape('second établissement, agent partagé', async () => {
  await menu('Paramètres'); await page.getByRole('tab', { name: 'Établissements' }).click()
  await bouton('Ajouter un établissement').click()
  await champ('Nom').fill('Lycée des Essais'); await champ('Type').selectOption('lycée'); await valider('Ajouter'); await ferme()
  await menu('Emplois du temps')
  await page.locator('.ph select').selectOption({ label: 'Alice Martin' })
  await bouton('Ajouter une plage').click()
  await heure('Début', '16:00'); await heure('Fin', '18:00')
  await champ('Établissement').selectOption({ label: 'Lycée des Essais' }); await valider(); await ferme()
  await page.getByLabel('Établissement affiché').selectOption({ label: 'Lycée des Essais' })
  await menu('Agents'); await voit('Alice Martin')
  assert.equal(await page.locator('tbody tr').count(), 1)
  await page.getByLabel('Établissement affiché').selectOption({ label: 'Tous les établissements' })
})
await etape('démonstration : séparée des vraies données', async () => {
  await bouton('Verrouiller').click()
  await page.getByRole('button', { name: 'Essayer avec' }).click(); await voit('Démonstration.')
  assert.equal((await ctx()).agents.length, 11)
  await bouton('Quitter la démo').click(); await ouvrirAvec(MDP2)
  await page.getByRole('heading', { name: 'Tableau de bord' }).waitFor()
  assert.equal((await ctx()).agents.length, 2)
})
await etape("rien de lisible sur le disque", async () => {
  for (const f of readdirSync(dossier + '/donnees', { recursive: true })) {
    const p = `${dossier}/donnees/${f}`
    if (statSync(p).isFile()) for (const mot of ['Martin', 'Alice', MDP2]) assert(!readFileSync(p).includes(mot), `${mot} lisible dans ${f}`)
  }
  assert(existsSync(dossier + '/configuration.json'))
})
await fin()
console.log(`\n${etapes} étapes réussies`)
