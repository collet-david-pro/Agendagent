// Affichage et impression des PDF avec PDF.js, entièrement hors ligne. Le
// résultat ne dépend pas du lecteur de PDF installé sur le poste.
import * as pdfjs from 'pdfjs-dist/legacy/build/pdf.mjs'
import worker from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'

pdfjs.GlobalWorkerOptions.workerSrc = worker

export type Pdf = Awaited<ReturnType<typeof pdfjs.getDocument>['promise']>

export const lirePdf = (url: string): Promise<Pdf> =>
  pdfjs.getDocument({
    url,
    cMapUrl: '/pdfjs/cmaps/',
    cMapPacked: true,
    standardFontDataUrl: '/pdfjs/standard_fonts/',
    wasmUrl: '/pdfjs/wasm/',
    iccUrl: '/pdfjs/iccs/',
  }).promise

/** Dessine une page dans un canevas ; echelle 1 = 72 points par pouce. */
export async function dessiner(pdf: Pdf, n: number, canvas: HTMLCanvasElement, echelle: number) {
  const page = await pdf.getPage(n)
  const v = page.getViewport({ scale: echelle })
  canvas.width = Math.floor(v.width)
  canvas.height = Math.floor(v.height)
  await page.render({ canvas, viewport: v }).promise
}

/** Ouvre la fenêtre d'impression, une image de 200 points par pouce par page. */
export async function imprimer(pdf: Pdf) {
  document.getElementById('papier')?.remove()
  const papier = document.createElement('div')
  papier.id = 'papier'
  const v = (await pdf.getPage(1)).getViewport({ scale: 1 })
  const style = document.createElement('style')
  style.textContent = `@page{size:${((v.width / 72) * 25.4).toFixed(1)}mm ${((v.height / 72) * 25.4).toFixed(1)}mm;margin:0}`
  papier.append(style)
  for (let n = 1; n <= pdf.numPages; n++) {
    const c = document.createElement('canvas')
    await dessiner(pdf, n, c, 200 / 72)
    const img = new Image()
    img.src = c.toDataURL('image/png')
    await img.decode()
    papier.append(img)
  }
  document.body.append(papier)
  addEventListener('afterprint', () => papier.remove(), { once: true })
  window.print()
}
