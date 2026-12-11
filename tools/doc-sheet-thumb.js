// Chụp ảnh bìa cho bảng Excel: node tools/doc-sheet-thumb.js <bang.table.html> <anh.png>   (cần playwright)
const { chromium } = require('playwright')
const fs = require('fs')
;(async () => {
  const [src, out] = process.argv.slice(2)
  const b = await chromium.launch(); const p = await b.newPage({ viewport: { width: 1040, height: 800 }, deviceScaleFactor: 0.5 })
  await p.setContent(`<style>body{margin:0;padding:14px;background:#fff;font:13px/1.45 sans-serif;color:#0B2A6F}table{border-collapse:collapse}th{background:#0B2A6F;color:#fff}td,th{border:1px solid #cfd6ea;padding:6px 8px;vertical-align:top;text-align:left}</style>` + fs.readFileSync(src, 'utf8'))
  await p.screenshot({ path: out, clip: { x: 0, y: 0, width: 1040, height: 800 } }); await b.close()
})()
