// Sau khi build: tạo trang HTML riêng cho từng đường dẫn (tiêu đề, mô tả, ảnh chia sẻ riêng) để Google, Facebook, Zalo,
// Telegram... đọc được ngay mà không cần chạy JavaScript. Tạo thêm sitemap.xml và robots.txt.
// Địa chỉ gốc lấy từ SITE_URL (mặc định trong scripts/seo.json).
import { readFileSync, writeFileSync, existsSync, readdirSync, statSync } from 'node:fs'

const seo = JSON.parse(readFileSync(new URL('./seo.json', import.meta.url), 'utf8'))
const SITE = (process.env.SITE_URL || seo.site).replace(/\/$/, '')
const OUT = new URL('../../site/', import.meta.url).pathname
const html = readFileSync(OUT + 'index.html', 'utf8')
const esc = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')

function set(h, re, to) {
  if (!re.test(h)) throw new Error('index.html thiếu thẻ khớp ' + re)
  return h.replace(re, to)
}

const orgLd = {
  '@context': 'https://schema.org',
  '@graph': [
    { '@type': 'Organization', '@id': SITE + '/#org', name: 'Công ty TNHH Công nghệ 3RDVN', alternateName: '3RDVN Technology', url: 'https://3rdvn.io.vn', taxID: '4001342613', logo: SITE + '/icon-512.png',
      address: { '@type': 'PostalAddress', streetAddress: 'Tổ 10 Tỉnh Thủy, Phường Quảng Phú', addressLocality: 'Thành phố Đà Nẵng', addressCountry: 'VN' },
      contactPoint: { '@type': 'ContactPoint', telephone: '+84398192414', email: 'admin_support@3rdvn.io.vn', contactType: 'customer support', availableLanguage: ['vi', 'en'] } },
    { '@type': 'WebSite', '@id': SITE + '/#web', url: SITE + '/', name: seo.name, inLanguage: 'vi', publisher: { '@id': SITE + '/#org' } },
  ],
}

/* nội dung mặc định (cùng nguồn với CMS) để dựng phần chữ cho máy tìm kiếm đọc được khi chưa chạy JavaScript */
const DEF = JSON.parse(readFileSync(new URL('../../server/seed/defaults.json', import.meta.url), 'utf8'))
const PRIO = { '': '1.0', 'san-pham': '0.9', baogia: '0.9', advertiser: '0.8', 'mo-hinh': '0.8', 'dang-ky': '0.8', 'cong-nghe': '0.7', 'doi-tac': '0.6', 'hoi-dap': '0.7', 'tuyen-dung': '0.5', 'lien-he': '0.7', 'chinh-sach': '0.4' }
const plain = (md) => String(md || '').replace(/\{\{[a-z_]+\}\}/g, '').replace(/[#*_>`]/g, '').replace(/\[([^\]]+)\]\([^)]+\)/g, '$1').replace(/\s+/g, ' ').trim()

/** Phần thân dựng sẵn: tiêu đề, mô tả, nội dung chính của trang và liên kết tới mọi trang. Vue thay toàn bộ khi chạy. */
function seedBody(slug, p) {
  let x = ''
  if (slug === 'hoi-dap') x = '<dl>' + DEF.faq.map((f) => `<dt>${esc(f.q.vi)}</dt><dd>${esc(plain(f.a.vi))}</dd>`).join('') + '</dl>'
  else if (slug === 'san-pham') x = DEF.product.projects.map((pr) => `<section><h2>${esc(pr.name.vi)}</h2><p>${esc(pr.tag.vi)}</p><p>${esc(pr.desc.vi)}</p>${(pr.points || []).length ? '<ul>' + pr.points.map((t) => `<li>${esc(t.vi)}</li>`).join('') + '</ul>' : ''}</section>`).join('')
  else if (slug === 'baogia') x = '<ul>' + DEF.quote.plans.map((pl) => `<li><b>${esc(pl.name.vi)}</b>: ${esc(pl.price.vi)} ${esc(pl.unit.vi)}. ${esc(pl.desc.vi)}</li>`).join('') + '</ul>'
  else if (slug === '') x = '<ul>' + DEF.product.projects.map((pr) => `<li><a href="/vi/san-pham">${esc(pr.name.vi)}</a>: ${esc(pr.tag.vi)}</li>`).join('') + '</ul>'
  else {
    const lg = Object.values(DEF.legal || {}).find((d) => d && d.slug === slug)
    if (lg) x = `<p>${esc(plain(lg.body?.vi || '').slice(0, 1200))}</p>`
  }
  const nav = Object.entries(seo.pages).map(([s2, q]) => `<li><a href="/vi${s2 ? '/' + s2 : ''}">${esc(q.title.replace(/ \| 3RDHub Vietnam$/, ''))}</a></li>`).join('')
  return `<main class="seedpg"><h1>${esc(p.head)}</h1><p>${esc(p.desc)}</p>${x}<nav aria-label="Các trang"><ul>${nav}</ul></nav>` +
    `<p>Công ty TNHH Công nghệ 3RDVN, mã số thuế 4001342613, Tổ 10 Tỉnh Thủy, Phường Quảng Phú, Thành phố Đà Nẵng. Hotline (+84) 398 192 414.</p></main>`
}

/** Tiêu đề và mô tả nằm trong khối SSI: nginx thay bằng bản sửa trong CMS (nếu có), không thì giữ bản dựng sẵn này. */
const ssi = (name, kind, page, inner) => `<!--# block name="${name}" -->${inner}<!--# endblock --><!--# include virtual="/api/seo/${kind}?p=${page}&l=$rh_lg" stub="${name}" -->`

const urls = []
for (const [slug, p] of Object.entries(seo.pages)) {
  const url = SITE + '/vi' + (slug ? '/' + slug : '')
  const enUrl = SITE + '/en' + (slug ? '/' + slug : '')
  const img = SITE + '/og/' + (slug || 'home') + '.png'
  const page = slug || 'home'
  let h = html
  h = set(h, /<title>[^<]*<\/title>\n?/, '')
  h = set(h, /<meta name="description" content="[^"]*">\n?/, '')
  h = set(h, /<meta property="og:title" content="[^"]*">\n?/, '')
  h = set(h, /<meta property="og:description" content="[^"]*">\n?/, '')
  h = set(h, /<meta property="og:url" content="[^"]*">\n?/, '')
  h = set(h, /<meta property="og:image" content="[^"]*">/, `<meta property="og:image" content="${img}">\n<meta property="og:image:alt" content="${esc(p.head)}">`)
  h = set(h, /<meta name="twitter:image" content="[^"]*">/, `<meta name="twitter:image" content="${img}">`)
  const t = esc(p.title), d = esc(p.desc)
  const head = [
    ssi('st', 't', page, `<title>${t}</title>\n<meta property="og:title" content="${t}">\n<meta name="twitter:title" content="${t}">`),
    ssi('sd', 'd', page, `<meta name="description" content="${d}">\n<meta property="og:description" content="${d}">\n<meta name="twitter:description" content="${d}">`),
    // địa chỉ chuẩn và ngôn ngữ: /en/... được máy chủ đổi sang bản tiếng Anh
    ssi('sc', 'c', page, `<link rel="canonical" href="${url}">\n<meta property="og:url" content="${url}">\n<meta property="og:locale" content="vi_VN">\n<meta property="og:locale:alternate" content="en_US">`),
    ssi('sv', 'v', page, ''),
    ssi('sl', 'l', page, ''),
    `<meta name="robots" content="index, follow, max-image-preview:large, max-snippet:-1">`,
    `<link rel="alternate" hreflang="vi" href="${url}">`,
    `<link rel="alternate" hreflang="en" href="${enUrl}">`,
    `<link rel="alternate" hreflang="x-default" href="${url}">`,
  ]
  const crumbs = [{ '@type': 'ListItem', position: 1, name: 'Trang chủ', item: SITE + '/' }]
  if (slug) crumbs.push({ '@type': 'ListItem', position: 2, name: p.title.replace(/ \| 3RDHub Vietnam$/, ''), item: url })
  const ld = { ...orgLd, '@graph': [...orgLd['@graph'],
    { '@type': 'WebPage', '@id': url + '#page', url, name: p.title, description: p.desc, inLanguage: 'vi', isPartOf: { '@id': SITE + '/#web' }, primaryImageOfPage: img, breadcrumb: { '@id': url + '#crumbs' } },
    { '@type': 'BreadcrumbList', '@id': url + '#crumbs', itemListElement: crumbs },
    ...(slug === 'san-pham' ? DEF.product.projects.map((pr) => ({ '@type': 'Service', name: pr.name.vi, description: pr.desc.vi, provider: { '@id': SITE + '/#org' }, areaServed: 'VN' })) : []),
  ] }
  h = h.replace('</head>', head.join('\n') + `\n<script type="application/ld+json">${JSON.stringify(ld).replace(/</g, '\\u003c')}</script>\n</head>`)
  h = set(h, /<div id="app">/, `<div id="app">${seedBody(slug, p)}`)
  writeFileSync(OUT + (slug ? slug + '.html' : 'index.html'), h)
  urls.push({ url, enUrl, img, alt: p.head, prio: PRIO[slug] || '0.3' })
}

/* Trang mẫu chi tiết một vị trí tuyển dụng (/vi/tuyen-dung/<địa-chỉ-bài>): nginx gửi địa chỉ bài qua $rh_job để máy chủ dựng
   tiêu đề, mô tả, địa chỉ chuẩn, ảnh chia sẻ và dữ liệu JobPosting theo đúng vị trí. Chưa có thì giữ nội dung chung của trang Tuyển dụng. */
{
  let h = readFileSync(OUT + 'tuyen-dung.html', 'utf8')
  h = h.replace(/\/api\/seo\/([a-z])\?p=tuyen-dung&l=\$rh_lg/g, '/api/seo/$1?p=tuyen-dung-ct&j=$rh_job&l=$rh_lg')
  const imgRe = /<meta property="og:image" content="([^"]*)">\n<meta property="og:image:alt" content="([^"]*)">/
  const m = imgRe.exec(h)
  const tw = /<meta name="twitter:image" content="[^"]*">/.exec(h)
  if (m && tw) {
    h = h.replace(imgRe, '').replace(tw[0], '')
    h = h.replace('</head>', ssi('sm', 'm', 'tuyen-dung', `<meta property="og:image" content="${m[1]}">\n<meta property="og:image:alt" content="${m[2]}">\n${tw[0]}`).replace('p=tuyen-dung&l=', 'p=tuyen-dung-ct&j=$rh_job&l=') + '\n</head>')
  }
  writeFileSync(OUT + 'tuyen-dung-ct.html', h)
}

const today = new Date().toISOString().slice(0, 10)
const alt = (u) => `<xhtml:link rel="alternate" hreflang="vi" href="${u.url}"/><xhtml:link rel="alternate" hreflang="en" href="${u.enUrl}"/><xhtml:link rel="alternate" hreflang="x-default" href="${u.url}"/>`
const entry = (loc, u) => `  <url><loc>${loc}</loc><lastmod>${today}</lastmod><changefreq>weekly</changefreq><priority>${u.prio}</priority>${alt(u)}<image:image><image:loc>${u.img}</image:loc></image:image></url>`
writeFileSync(OUT + 'sitemap.xml', `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">\n${urls.flatMap((u) => [entry(u.url, u), entry(u.enUrl, u)]).join('\n')}\n</urlset>\n`)
writeFileSync(OUT + 'robots.txt', `User-agent: *\nAllow: /\nAllow: /api/legal/\nDisallow: /api/\n\nSitemap: ${SITE}/sitemap.xml\n`)
console.log('prerender:', urls.length, 'trang,', 'sitemap.xml, robots.txt')

/* Trang tổng hợp tài liệu công khai /upload/document/: liệt kê mọi file trong web/public/upload/document, tên hiển thị lấy từ scripts/documents.json,
   ảnh bìa trong thumbs/<tên>.webp (tạo bằng tools/doc-thumbs.sh). Thêm file mới: bỏ vào thư mục đó rồi build lại. */
{
  const DIR = OUT + 'upload/document/'
  if (existsSync(DIR)) {
    const meta = JSON.parse(readFileSync(new URL('./documents.json', import.meta.url), 'utf8'))
    const size = (n) => (n >= 1048576 ? (n / 1048576).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB')
    const font = (lang) => readdirSync(OUT + 'assets').find((f) => f.startsWith('nunito-' + lang + '-wght-normal') && f.endsWith('.woff2'))
    const faces = [['vietnamese', 'U+0102-0103,U+0110-0111,U+0128-0129,U+0168-0169,U+01A0-01A1,U+01AF-01B0,U+0300-0301,U+0303-0304,U+0308-0309,U+0323,U+0329,U+1EA0-1EF9,U+20AB'],
      ['latin-ext', 'U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+0304,U+0308,U+0329,U+1D00-1DBF,U+1E00-1E9F,U+1EF2-1EFF,U+2020,U+20A0-20AB,U+20AD-20C0,U+2113,U+2C60-2C7F,U+A720-A7FF'],
      ['latin', 'U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD']]
      .filter(([l]) => font(l)).map(([l, r]) => `@font-face{font-family:Nunito;font-weight:200 1000;font-display:swap;src:url(/assets/${font(l)}) format("woff2");unicode-range:${r}}`).join('')
    const EXT = /\.(pdf|docx?|xlsx?|pptx?|zip|png|jpe?g)$/i
    const IGN = new Set(['thumbs', 'viewer'])
    const listFiles = (dir) => readdirSync(dir).filter((f) => EXT.test(f)).sort()
    const fileCards = (dir, urlPath) => listFiles(dir).map((f) => {
      const m = meta.files[f] || {}
      const base = f.replace(/\.[^.]+$/, '')
      const title = m.title || base.replace(/[-_]+/g, ' ')
      const ext = f.split('.').pop().toUpperCase()
      const u = urlPath + encodeURI(f)
      const th = existsSync(dir + 'thumbs/' + base + '.webp') ? `<img src="${urlPath}thumbs/${encodeURI(base)}.webp" alt="Trang đầu: ${esc(title)}" loading="lazy">` : `<span class="noth">${ext}</span>`
      return `<article class="card"><a class="cv" href="${u}" data-view="${u}" data-title="${esc(title)}" target="_blank" rel="noopener" aria-label="Mở ${esc(title)}">${th}<span class="badge">${ext}</span></a>
<div class="bd"><h2>${esc(title)}</h2>${m.desc ? `<p>${esc(m.desc)}</p>` : ''}<div class="meta"><span>${ext}</span><span>${size(statSync(dir + f).size)}</span></div>
<div class="act"><a class="btn pri" href="${u}" data-view="${u}" data-title="${esc(title)}" target="_blank" rel="noopener">Xem tài liệu</a><a class="btn" href="${u}" download>Tải về</a></div></div></article>`
    }).join('\n')
    const FOLDER_SVG = '<svg viewBox="0 0 64 52" aria-hidden="true"><path d="M4 8a4 4 0 0 1 4-4h14l6 7h28a4 4 0 0 1 4 4v29a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4z" fill="#fff" opacity=".95"/><path d="M4 18h56v23a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4z" fill="#FFB238"/></svg>'
    const folderCard = (slug, n) => {
      const m = meta.folders[slug] || {}
      const title = m.title || slug.replace(/[-_]+/g, ' ')
      return `<article class="card fold"><a class="cv" href="${slug}/" aria-label="Mở thư mục ${esc(title)}">${FOLDER_SVG}</a>
<div class="bd"><h2>${esc(title)}</h2>${m.desc ? `<p>${esc(m.desc)}</p>` : ''}<div class="meta"><span>Thư mục</span><span>${n} tài liệu</span></div>
<div class="act"><a class="btn pri" href="${slug}/">Mở thư mục</a></div></div></article>`
    }
    const render = (urlPath, heroTitle, intro, body, back) => `<!doctype html>
<html lang="vi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${esc(heroTitle)} | 3RDHub Vietnam</title><meta name="description" content="${esc(intro)}"><meta name="robots" content="noindex, follow">
<link rel="icon" href="/favicon.svg" type="image/svg+xml"><link rel="canonical" href="${SITE}${urlPath}"><meta name="theme-color" content="#0B2A6F">
<style>${faces}
:root{--bg:#F3F1EC;--card:#fff;--ink:#0B2A6F;--mut:#5B6279;--or:#FF6A2B;--line:#E6E1D6;--sh:0 8px 28px rgba(11,42,111,.1)}
@media(prefers-color-scheme:dark){:root{--bg:#0E1426;--card:#18213A;--ink:#EAF0FF;--mut:#A8B2D1;--line:#2A3556;--sh:0 8px 28px rgba(0,0,0,.35)}}
*{box-sizing:border-box}html{scroll-behavior:smooth}body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.55 Nunito,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;-webkit-font-smoothing:antialiased}
.nav{position:fixed;z-index:10;top:14px;left:50%;transform:translateX(-50%);width:min(1160px,calc(100% - 28px));display:flex;align-items:center;justify-content:space-between;gap:12px;background:var(--card);border-radius:99px;padding:10px 14px 10px 22px;box-shadow:var(--sh)}
.brand{display:inline-flex;align-items:center;gap:8px;font-weight:900;font-size:19px;color:var(--ink);text-decoration:none}.brand svg{height:24px;width:auto}.brand b{color:var(--or)}
.nav a.home{white-space:nowrap;font-weight:800;font-size:14px;color:#fff;background:var(--or);border-radius:99px;padding:9px 18px;text-decoration:none;box-shadow:0 6px 16px rgba(255,106,43,.35)}
.hero{position:relative;overflow:hidden;background:linear-gradient(120deg,#0B2A6F 0%,#143a8f 55%,#1d4db0 100%);color:#fff;padding:140px 16px 120px}
.hero::before{content:"";position:absolute;inset:0;background-image:radial-gradient(rgba(255,255,255,.13) 1.5px,transparent 1.6px);background-size:26px 26px;-webkit-mask-image:linear-gradient(90deg,transparent 20%,#000)}
.b1{position:absolute;right:-90px;top:-120px;width:420px;height:420px;border-radius:50%;background:#7B4DFF;opacity:.8}.b2{position:absolute;right:230px;bottom:-190px;width:300px;height:300px;border-radius:50%;background:var(--or);opacity:.92}
.wrap{position:relative;max-width:1160px;margin:0 auto}.hero .wrap{max-width:1160px}
.hero h1{font-size:clamp(32px,6vw,58px);line-height:1.08;font-weight:900;margin:0 0 14px;max-width:640px}.hero h1 span{color:#FF9B66}
.hero p{font-size:clamp(16px,2.2vw,20px);font-weight:700;opacity:.9;margin:0;max-width:560px}
.wave{position:absolute;left:0;right:0;bottom:-1px;height:70px;fill:var(--bg)}
main{max-width:1160px;margin:-10px auto 0;padding:10px 16px 70px}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:26px}
.card{background:var(--card);border-radius:26px;overflow:hidden;box-shadow:var(--sh);display:flex;flex-direction:column;transition:transform .25s,box-shadow .25s}
.card:hover{transform:translateY(-6px);box-shadow:0 18px 40px rgba(11,42,111,.18)}
.cv{position:relative;display:block;height:250px;overflow:hidden;background:linear-gradient(160deg,#E8ECF8,#D5DCF2)}
.cv img{width:100%;height:100%;object-fit:cover;object-position:top;display:block;transition:transform .5s}.card:hover .cv img{transform:scale(1.04)}
.cv::after{content:"";position:absolute;inset:auto 0 0;height:60px;background:linear-gradient(transparent,rgba(11,42,111,.18))}
.noth{display:grid;place-items:center;height:100%;font-weight:900;font-size:34px;color:var(--ink);opacity:.5}
.badge{position:absolute;z-index:2;top:14px;left:14px;background:var(--or);color:#fff;font-weight:900;font-size:12px;letter-spacing:.05em;border-radius:99px;padding:4px 12px}
.bd{display:flex;flex-direction:column;gap:10px;padding:20px 22px 22px;flex:1}
.bd h2{font-size:19px;line-height:1.3;margin:0}.bd p{margin:0;color:var(--mut);font-size:14.5px}
.meta{display:flex;gap:8px;flex-wrap:wrap}.meta span{font-size:12.5px;font-weight:800;color:var(--mut);background:var(--bg);border-radius:99px;padding:3px 11px}
.act{display:flex;gap:10px;margin-top:auto;padding-top:6px}
.btn{flex:1;text-align:center;font-weight:800;font-size:14.5px;border-radius:99px;padding:11px 14px;text-decoration:none;color:var(--ink);border:1.5px solid var(--line);transition:border-color .2s,color .2s,box-shadow .2s}
.btn:hover{border-color:var(--or);color:var(--or)}.btn.pri{background:var(--or);border-color:var(--or);color:#fff;box-shadow:0 8px 18px rgba(255,106,43,.3)}.btn.pri:hover{color:#fff;box-shadow:0 10px 24px rgba(255,106,43,.45)}
.back{display:inline-block;color:#fff;opacity:.85;font-weight:800;font-size:14px;text-decoration:none;margin-bottom:12px}.back:hover{opacity:1}
.fold .cv{display:grid;place-items:center;background:linear-gradient(135deg,#143a8f,#7B4DFF)}.fold .cv svg{width:150px;height:auto;filter:drop-shadow(0 12px 18px rgba(0,0,0,.3));transition:transform .3s}.fold:hover .cv svg{transform:scale(1.06) rotate(-2deg)}.fold .cv::after{display:none}
.empty{color:var(--mut);text-align:center;padding:40px 0}
footer{background:#0B2A6F;color:#C9D4F5;padding:34px 16px;font-size:14px;text-align:center}footer a{color:#fff}
@media(max-width:700px){.hero{padding:110px 16px 100px}.b2{display:none}.nav a.home{padding:8px 14px;white-space:nowrap}.brand{font-size:17px}.grid{grid-template-columns:1fr}.cv{height:220px}}

.vw{position:fixed;inset:0;z-index:50;display:none;flex-direction:column;background:#1b2238}.vw.on{display:flex}
.vt{flex:none;display:flex;align-items:center;gap:8px;padding:10px 14px;background:#0B2A6F;color:#fff}
.vt .tt{flex:1;min-width:0;font-weight:800;font-size:15px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.vt button,.vt a{flex:none;font:inherit;font-weight:800;font-size:14px;color:#fff;background:rgba(255,255,255,.14);border:0;border-radius:99px;padding:8px 14px;text-decoration:none;cursor:pointer}
.vt button:hover,.vt a:hover{background:rgba(255,255,255,.26)}.vt .pg{font-weight:800;font-size:14px;opacity:.9;min-width:64px;text-align:center}.vt .x{background:var(--or)}
.vb{flex:1;overflow:auto;padding:18px 12px 40px;display:flex;flex-direction:column;align-items:center;gap:14px;-webkit-overflow-scrolling:touch}
.vp{background:#fff;box-shadow:0 6px 24px rgba(0,0,0,.35);position:relative;flex:none}.vp canvas{display:block;width:100%;height:100%}
.sheet #vzi,.sheet #vzo,.sheet #vfit,.sheet #vpg{display:none}.xs{background:#fff;color:#0B2A6F;border-radius:14px;padding:12px;max-width:100%;overflow:auto;box-shadow:0 6px 24px rgba(0,0,0,.35)}.xs table{border-collapse:collapse;font-size:14px;line-height:1.5;table-layout:fixed}.xs th{background:#0B2A6F;color:#fff;position:sticky;top:0}.xs td,.xs th{border:1px solid #cfd6ea;padding:8px 10px;vertical-align:top;text-align:left;overflow-wrap:anywhere}.xs td.b{font-weight:800}.xs h3{margin:14px 0 6px}
.vm{color:#C9D4F5;font-weight:700;padding:40px 0}
@media(max-width:700px){.vt .hide{display:none}.vt{padding:8px 10px}}
</style></head><body>
<header class="nav"><a class="brand" href="/"><svg viewBox="0 1 64 34" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" aria-hidden="true"><rect x="5" y="3" width="54" height="30" rx="14"/><rect x="18" y="13.5" width="5" height="12" rx="2.5" fill="currentColor" stroke="none"/><path d="M37 23a5.5 5.5 0 0 1 10 0"/></svg>3RDHub <b>Vietnam</b></a><a class="home" href="/">Về trang chủ</a></header>
<section class="hero"><i class="b1"></i><i class="b2"></i>
<div class="wrap">${back || ''}<h1>${esc(heroTitle).replace(/(\S+)$/, '<span>$1</span>')}</h1><p>${esc(intro)}</p></div>
<svg class="wave" viewBox="0 0 1440 70" preserveAspectRatio="none" aria-hidden="true"><path d="M0 40C240 80 480 0 720 30s480 50 720 10V70H0z"/></svg></section>
<main>${body}</main>
<footer>Công ty TNHH Công nghệ 3RDVN · Hotline (+84) 398 192 414 · <a href="/">3rdhubvietnam.tech</a></footer>
${readFileSync(new URL('./doc-viewer.html', import.meta.url), 'utf8')}</body></html>
`
    const empty = '<p class="empty">Chưa có tài liệu nào.</p>'
    const grid = (html) => (html ? `<div class="grid">\n${html}\n</div>` : empty)
    const folders = readdirSync(DIR, { withFileTypes: true }).filter((d) => d.isDirectory() && !IGN.has(d.name)).map((d) => d.name).sort()
    let total = listFiles(DIR).length
    for (const slug of folders) {
      const fm = meta.folders[slug] || {}
      const n = listFiles(DIR + slug + '/').length
      total += n
      const back = '<a class="back" href="/upload/document/">← Tất cả thư mục</a>'
      writeFileSync(DIR + slug + '/index.html', render(`/upload/document/${slug}/`, fm.title || slug, fm.intro || fm.desc || meta.intro, grid(fileCards(DIR + slug + '/', `/upload/document/${slug}/`)), back))
    }
    const rootCards = folders.map((slug) => folderCard(slug, listFiles(DIR + slug + '/').length)).concat(fileCards(DIR, '/upload/document/')).join('\n')
    writeFileSync(DIR + 'index.html', render('/upload/document/', meta.title, meta.intro, grid(rootCards), ''))
    console.log('prerender: trang tài liệu', folders.length, 'thư mục,', total, 'file')
  }
}
