<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useAdmin } from '../store'
import { api } from '../api'
import type { Job } from '@/lib/content'

// SEO riêng cho từng tin tuyển dụng: tiêu đề, mô tả, ảnh khi dán link vào Zalo/Facebook và khi hiện trên Google. Để trống = tự lấy theo bài.
const a = useAdmin()
const jobs = computed(() => a.content!.jobs!)
const open = reactive<Record<string, boolean>>({})
const upl = reactive<Record<string, boolean>>({})
const siteOrigin = location.origin.replace('//cms.', '//')
const imgSrc = (p: string) => (/^\/(img|hub|og)\//.test(p) ? siteOrigin + p : p)
const slug = (j: Job) => j.slug || j.id
const url = (j: Job, lg: 'vi' | 'en') => `${siteOrigin}/${lg}/tuyen-dung/${slug(j)}`
const SAMPLES: [string, string][] = [
  ['/og/tuyen-dung.png', 'Ảnh chung "Chúng tôi đang tuyển dụng" (1200×630)'],
  ['/img/banner-business-development-outsource.webp', 'Business Development (Out Source)'],
  ['/img/banner-tuyen-dung-chung.webp', 'Chung: Chúng tôi đang tuyển dụng'],
  ['/img/banner-tuyen-dung-fullstack.webp', 'Lập trình viên Fullstack'],
  ['/img/banner-tuyen-dung-doi-tac.webp', 'Phát triển đối tác'],
  ['/img/banner-tuyen-dung-ho-tro.webp', 'Hỗ trợ publisher'],
]
const plain = (md: string) => md.replace(/!\[[^\]]*\]\([^)]*\)/g, ' ').replace(/\[([^\]]+)\]\([^)]*\)/g, '$1').replace(/[#*_>`]|^\s*(?:-|\d+[.)])\s+/gm, ' ').replace(/\s+/g, ' ').trim()
const cut = (s: string, n: number) => (s.length > n ? s.slice(0, n - 1).trim() + '…' : s)
const autoTitle = (j: Job) => (j.title.vi || 'Tên vị trí') + ' | 3RDHub Vietnam'
const autoDesc = (j: Job) => cut(plain(j.desc.vi), 200) || 'Tuyển dụng ' + (j.title.vi || 'vị trí') + ' tại 3RDVN Technology.'
const autoImg = (j: Job) => j.banner || '/og/tuyen-dung.png'
const eTitle = (j: Job) => (j.seo_title?.vi || '').trim() || autoTitle(j)
const eDesc = (j: Job) => (j.seo_desc?.vi || '').trim() || autoDesc(j)
const eImg = (j: Job) => j.seo_image || autoImg(j)
const ensure = (j: Job) => { j.seo_title = j.seo_title || { vi: '', en: '' }; j.seo_desc = j.seo_desc || { vi: '', en: '' }; return j }
function toggle(j: Job) { ensure(j); open[j.id] = !open[j.id] }
async function copy(t: string) {
  try { await navigator.clipboard.writeText(t); a.say('Đã chép link: ' + t) } catch { a.say('Không chép được, hãy bôi đen link và Ctrl+C.', true) }
}
function pick(j: Job, e: Event) {
  const v = (e.target as HTMLSelectElement).value
  if (v) { j.seo_image = v; a.say('Đã chọn ảnh chia sẻ. Bấm "Lưu" ở góc trên để áp dụng.') }
  ;(e.target as HTMLSelectElement).value = ''
}
async function upload(j: Job, e: Event) {
  const inp = e.target as HTMLInputElement, f = inp.files?.[0]
  inp.value = ''
  if (!f) return
  if (f.size > 2 * 1024 * 1024) { a.say('Ảnh lớn hơn 2MB, hãy nén nhỏ lại. Ảnh chia sẻ chuẩn là 1200×630.', true); return }
  upl[j.id] = true
  try {
    const r = await api<{ path: string }>('POST', 'upload', undefined, { body: f, headers: { 'X-Filename': encodeURIComponent(f.name), 'Content-Type': 'application/octet-stream' } })
    j.seo_image = r.path
    a.say('Đã tải ảnh chia sẻ lên (' + f.name + '). Bấm "Lưu" ở góc trên để áp dụng.')
  } catch (err) { a.say('Tải ảnh lên thất bại: ' + (err as Error).message, true) } finally { upl[j.id] = false }
}
const host = siteOrigin.replace(/^https?:\/\//, '')
</script>

<template>
  <div class="bar"><span class="sub" style="margin:0">Mỗi tin tuyển dụng có SEO riêng: tiêu đề, mô tả và ảnh hiện khi dán link vào Zalo, Facebook, Telegram và trên Google. Để trống thì hệ thống tự lấy từ tên vị trí, mô tả công việc và banner. Chỉ tin đang tuyển mới có SEO riêng. Sửa xong bấm Lưu ở góc trên.</span></div>
  <div v-if="!jobs.length" class="empty">Chưa có vị trí nào. Hãy thêm ở tab "Tuyển dụng" trước.</div>
  <div v-for="j in jobs" :key="j.id" class="item" :class="{ open: open[j.id] }">
    <div class="hd" @click="toggle(j)">
      <span class="t">{{ j.title.vi || '(vị trí mới)' }}</span>
      <span v-if="j.seo_title?.vi || j.seo_desc?.vi || j.seo_image" class="tag or">Đã tuỳ chỉnh</span>
      <span v-else class="tag">Tự động</span>
      <span v-if="!j.open" class="tag">Ẩn</span>
    </div>
    <div class="bd jedit">
      <section class="jbox">
        <h3>Link của bài này</h3>
        <div class="jlink"><code>{{ url(j, 'vi') }}</code><button class="btn gh sm" type="button" @click="copy(url(j, 'vi'))">Chép link</button><a class="btn gh sm" :href="url(j, 'vi')" target="_blank" rel="noopener">Mở ↗</a></div>
        <div class="jlink"><code>{{ url(j, 'en') }}</code><button class="btn gh sm" type="button" @click="copy(url(j, 'en'))">Chép link bản English</button></div>
        <small class="jhint">Hãy dán đúng link này vào Zalo/Facebook (link khác thì ra thẻ chung của website). Đổi đường dẫn ở ô "Địa chỉ bài" trong tab Tuyển dụng. {{ j.open ? '' : 'Bài đang ẩn nên link chưa dùng được.' }}</small>
      </section>

      <section class="jbox">
        <h3>Nội dung SEO</h3>
        <label class="f">Tiêu đề (nên dưới 60 ký tự) <span class="cnt" :class="{ bad: eTitle(j).length > 60 }">{{ eTitle(j).length }}</span>
          <input v-model="ensure(j).seo_title!.vi" type="text" :placeholder="autoTitle(j)"></label>
        <label class="f">Mô tả (nên 120 - 160 ký tự) <span class="cnt" :class="{ bad: eDesc(j).length > 160 }">{{ eDesc(j).length }}</span>
          <textarea v-model="ensure(j).seo_desc!.vi" rows="3" :placeholder="autoDesc(j)" /></label>
        <div class="f">Ảnh khi chia sẻ (chuẩn 1200×630, tối đa 2MB)
          <div class="jbtns">
            <label class="btn sm" style="cursor:pointer">{{ upl[j.id] ? 'Đang tải lên…' : 'Tải ảnh từ máy' }}<input type="file" accept="image/png,image/jpeg,image/webp" style="display:none" :disabled="upl[j.id]" @change="upload(j, $event)"></label>
            <select aria-label="Chọn ảnh có sẵn" @change="pick(j, $event)"><option value="">Chọn ảnh có sẵn…</option><option v-for="s in SAMPLES" :key="s[0]" :value="s[0]">{{ s[1] }}</option></select>
            <button v-if="j.seo_image" class="btn gh sm" type="button" @click="j.seo_image = ''">Dùng ảnh tự động</button>
          </div>
          <small class="jhint">{{ j.seo_image ? 'Đang dùng ảnh riêng: ' + j.seo_image : 'Đang tự động: ' + (j.banner ? 'banner của bài' : 'ảnh chung của trang Tuyển dụng') }}</small>
        </div>
      </section>

      <section class="jbox">
        <h3>Xem trước</h3>
        <div class="jprevs">
          <div><small class="jhint">Zalo / Facebook</small>
            <div class="zprev"><img :src="imgSrc(eImg(j))" alt=""><div><b>{{ cut(eTitle(j), 70) }}</b><span>{{ cut(eDesc(j), 120) }}</span><em>{{ host }}</em></div></div>
          </div>
          <div><small class="jhint">Google</small>
            <div class="gprev"><em>{{ url(j, 'vi') }}</em><b>{{ cut(eTitle(j), 60) }}</b><span>{{ cut(eDesc(j), 160) }}</span></div>
          </div>
        </div>
        <small class="jhint">Zalo và Facebook lưu đệm thẻ cũ: sau khi đổi, dán link có thêm đuôi khác (ví dụ ?v=3) hoặc dùng công cụ quét lại của Facebook.</small>
      </section>

      <details class="jbox jen">
        <summary>Bản tiếng English (tự dịch khi bấm "Dịch sang English và lưu")</summary>
        <label class="f">Title<input v-model="ensure(j).seo_title!.en" type="text"></label>
        <label class="f">Description<textarea v-model="ensure(j).seo_desc!.en" rows="3" /></label>
      </details>
    </div>
  </div>
</template>

<style>
.jlink{display:flex;flex-wrap:wrap;gap:8px;align-items:center}.jlink code{flex:1;min-width:240px;background:var(--bg);border-radius:10px;padding:8px 10px;font-size:13px;overflow-wrap:anywhere}
.cnt{float:right;font-size:12px;opacity:.7}.cnt.bad{color:#D93A4A;opacity:1}
.jprevs{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:16px}
.zprev{display:grid;grid-template-columns:110px 1fr;background:#E5E7EE;border-radius:12px;overflow:hidden;margin-top:6px}
.zprev img{width:110px;height:100%;min-height:86px;object-fit:cover;background:#cfd3df}
.zprev div{display:grid;gap:3px;padding:10px 12px;align-content:center;min-width:0}.zprev b{font-size:14px}.zprev span{font-size:12.5px;opacity:.8}.zprev em{font-style:normal;color:#2563EB;font-size:12.5px}
.gprev{display:grid;gap:3px;background:#fff;border-radius:12px;padding:12px 14px;margin-top:6px}.gprev em{font-style:normal;color:#188038;font-size:12.5px;overflow-wrap:anywhere}.gprev b{color:#1a0dab;font-size:17px;font-weight:600}.gprev span{font-size:13px;color:#4d5156}
</style>
