<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useAdmin } from '../store'
import type { Job } from '@/lib/content'
import MdEditor from '../components/MdEditor.vue'
import { api } from '../api'

const a = useAdmin()
const jobs = computed(() => a.content!.jobs!)
const open = reactive<Record<string, boolean>>({})
const today = () => { const d = new Date(); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0') }
const uid = () => 'j' + Math.random().toString(36).slice(2, 8)

function add() {
  const id = uid()
  jobs.value.push({ id, title: { vi: '', en: '' }, dept: { vi: '', en: '' }, loc: { vi: 'Đà Nẵng', en: 'Da Nang' }, kind: { vi: 'Toàn thời gian', en: 'Full-time' }, salary: { vi: '', en: '' }, contact: { vi: '', en: '' }, slug: '', posted: today(), deadline: '', count: '1', desc: { vi: '', en: '' }, reqs: { vi: '', en: '' }, open: true })
  open[id] = true
}
function move(i: number, d: number) {
  const j = i + d
  const arr = jobs.value
  if (j < 0 || j >= arr.length) return
  ;[arr[i], arr[j]] = [arr[j], arr[i]]
}
function remove(i: number) {
  if (confirm('Xoá vị trí này?')) jobs.value.splice(i, 1)
}
function pickSample(j: Job, e: Event) {
  const v = (e.target as HTMLSelectElement).value
  if (v) { j.banner = v; a.say('Đã chọn banner. Bấm "Lưu" ở góc trên để đăng lên website.') }
  ;(e.target as HTMLSelectElement).value = ''
}
function toggle(j: Job) { open[j.id] = !open[j.id] }
async function banner(j: Job, e: Event) {
  const inp = e.target as HTMLInputElement, f = inp.files?.[0]
  inp.value = ''
  if (!f) return
  if (f.size > 2 * 1024 * 1024) { a.say('Ảnh lớn hơn 2MB, hãy nén nhỏ lại (nên dùng WEBP hoặc JPG rộng 1280 - 1600px).', true); return }
  upl[j.id] = true
  try {
    const r = await api<{ path: string }>('POST', 'upload', undefined, { body: f, headers: { 'X-Filename': encodeURIComponent(f.name), 'Content-Type': 'application/octet-stream' } })
    j.banner = r.path
    a.say('Đã tải banner lên (' + f.name + '). Bấm "Lưu" ở góc trên để đăng lên website.')
  } catch (err) { a.say('Tải ảnh lên thất bại: ' + (err as Error).message, true) } finally { upl[j.id] = false }
}
const siteOrigin = location.origin.replace('//cms.', '//')
// ảnh mẫu (/img, /hub) nằm ở website chính, ảnh tải lên (/uploads) có ở cả hai tên miền
const imgSrc = (p: string) => (/^\/(img|hub)\//.test(p) ? siteOrigin + p : p)
const SAMPLES: [string, string][] = [
  ['/img/banner-business-development-outsource.webp', 'Business Development (Out Source)'],
  ['/img/banner-tuyen-dung-chung.webp', 'Chung: Chúng tôi đang tuyển dụng'],
  ['/img/banner-tuyen-dung-fullstack.webp', 'Lập trình viên Fullstack'],
  ['/img/banner-tuyen-dung-doi-tac.webp', 'Phát triển đối tác'],
  ['/img/banner-tuyen-dung-ho-tro.webp', 'Hỗ trợ publisher'],
]
const upl = reactive<Record<string, boolean>>({})
const pageUrl = (j: Job) => siteOrigin + '/vi/tuyen-dung/' + (j.slug || j.id)
const en = (p: { vi: string; en?: string }) => p.en ?? ''
</script>

<template>
  <div class="bar">
    <button class="btn" type="button" @click="add">+ Thêm vị trí</button>
    <span class="sub" style="margin:0">{{ jobs.length }} vị trí. Bấm vào một dòng để mở ra sửa ngay bên dưới. Mỗi vị trí có trang riêng trên website; bỏ dấu "Đang tuyển" thì ẩn; quá hạn nộp thì hiện "Đã hết hạn" và không nhận hồ sơ. Sửa xong bấm Lưu ở góc trên.</span>
  </div>
  <div v-if="!jobs.length" class="empty">Chưa có vị trí nào. Website đang hiện "chưa có vị trí đang mở" kèm form gửi hồ sơ chung.</div>
  <div v-for="(j, i) in jobs" :key="j.id" class="item" :class="{ open: open[j.id] }">
    <div class="hd" @click="(e) => { if (!(e.target as HTMLElement).closest('.acts')) toggle(j) }">
      <span class="tag">{{ j.dept.vi || '—' }}</span>
      <span class="t">{{ j.title.vi || '(vị trí mới)' }}</span>
      <span v-if="j.banner" class="tag" title="Có banner">🖼</span>
      <span v-if="j.open" class="tag or">Đang tuyển</span>
      <span v-else class="tag">Ẩn</span>
      <div class="acts">
        <button class="ib" type="button" title="Lên" :disabled="i === 0" @click="move(i, -1)">↑</button>
        <button class="ib" type="button" title="Xuống" :disabled="i === jobs.length - 1" @click="move(i, 1)">↓</button>
        <button class="ib" type="button" title="Xoá" @click="remove(i)">✕</button>
      </div>
    </div>
    <div class="bd jedit">
      <section class="jbox">
        <h3>Banner đầu bài</h3>
        <div class="jbanner">
          <div class="jprev">
            <img v-if="j.banner" :src="imgSrc(j.banner)" alt="">
            <span v-else>Chưa có banner. Website sẽ tự dựng một banner theo tên vị trí.</span>
          </div>
          <div class="jbtns">
            <label class="btn sm" style="cursor:pointer">{{ upl[j.id] ? 'Đang tải lên…' : 'Tải ảnh từ máy' }}<input type="file" accept="image/png,image/jpeg,image/webp" style="display:none" :disabled="upl[j.id]" @change="banner(j, $event)"></label>
            <select aria-label="Chọn banner có sẵn" @change="pickSample(j, $event)"><option value="">Chọn banner có sẵn…</option><option v-for="s in SAMPLES" :key="s[0]" :value="s[0]">{{ s[1] }}</option></select>
            <button v-if="j.banner" class="btn gh sm" type="button" @click="j.banner = ''">Gỡ banner</button>
          </div>
          <small v-if="j.banner" class="jhint">Đang dùng: {{ j.banner }}. Nhớ bấm Lưu ở góc trên.</small>
          <small v-else class="jhint">Ảnh WEBP/JPG/PNG, tỉ lệ rộng 16:5 (ví dụ 1600×500), tối đa 2MB.</small>
        </div>
      </section>

      <section class="jbox">
        <h3>Thông tin chính</h3>
        <div class="jgrid4">
          <label class="f" style="grid-column:1/-1">Tên vị trí<input v-model="j.title.vi" type="text" placeholder="Ví dụ: Business Development (Out Source)"></label>
          <label class="f">Bộ phận<input v-model="j.dept.vi" type="text" placeholder="Kinh doanh"></label>
          <label class="f">Địa điểm<input v-model="j.loc.vi" type="text" placeholder="Đà Nẵng / Online"></label>
          <label class="f">Hình thức<input v-model="j.kind.vi" type="text" placeholder="Toàn thời gian"></label>
          <label class="f">Số lượng tuyển<input v-model="j.count" type="text" placeholder="02"></label>
          <label class="f">Ngày đăng<input v-model="j.posted" type="date"></label>
          <label class="f">Hạn nộp hồ sơ<input v-model="j.deadline" type="date"></label>
          <label class="f">Mức lương<input v-model="j.salary!.vi" type="text" placeholder="Trống = Thoả thuận"></label>
          <label class="f">Địa chỉ bài<input v-model="j.slug" type="text" placeholder="tự tạo từ tên"></label>
        </div>
        <small class="jhint">Hạn nộp để trống = không giới hạn. Link bài: <a :href="pageUrl(j)" target="_blank" rel="noopener">{{ pageUrl(j) }} ↗</a> (hiện sau khi lưu và bật "Đang tuyển").</small>
      </section>

      <section class="jbox">
        <h3>Nội dung bài</h3>
        <div class="f">Mô tả công việc<MdEditor v-model="j.desc.vi" /></div>
        <div class="f">Yêu cầu và quyền lợi<MdEditor v-model="j.reqs.vi" /></div>
        <label class="f">Cách liên hệ riêng cho vị trí này (không bắt buộc; email và hotline công ty luôn được hiện)<textarea v-model="j.contact!.vi" rows="2" placeholder="Ví dụ: Zalo 0398 192 414 gặp anh Bảo" /></label>
      </section>

      <details class="jbox jen">
        <summary>Bản tiếng English (tự dịch khi bấm "Dịch sang English và lưu"; sửa tay ở đây nếu muốn)</summary>
        <div class="jgrid4">
          <label class="f" style="grid-column:1/-1">Position<input v-model="j.title.en" type="text"></label>
          <label class="f">Department<input v-model="j.dept.en" type="text"></label>
          <label class="f">Location<input v-model="j.loc.en" type="text"></label>
          <label class="f">Type<input v-model="j.kind.en" type="text"></label>
          <label class="f">Salary<input v-model="j.salary!.en" type="text"></label>
        </div>
        <div class="f">Job description<MdEditor :model-value="en(j.desc)" @update:model-value="j.desc.en = $event" /></div>
        <div class="f">Requirements and benefits<MdEditor :model-value="en(j.reqs)" @update:model-value="j.reqs.en = $event" /></div>
        <label class="f">Contact<textarea v-model="j.contact!.en" rows="2" /></label>
      </details>

      <label style="display:flex;gap:8px;align-items:center;font-weight:800"><input v-model="j.open" type="checkbox">Đang tuyển (hiện trên website)</label>
    </div>
  </div>
</template>

<style>
.jedit{gap:16px!important}
.jbox{display:grid;gap:12px;border:1.5px solid var(--line);border-radius:18px;padding:14px 16px}
.jbox>h3{margin:0;font-size:15px}
.jgrid4{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:12px}
.jbanner{display:grid;gap:10px}
.jprev{aspect-ratio:16/5;max-height:220px;border-radius:14px;background:var(--bg);border:1.5px dashed var(--line);display:grid;place-items:center;overflow:hidden;color:var(--ink2);font-weight:700;font-size:13px;text-align:center;padding:8px}
.jprev img{width:100%;height:100%;object-fit:cover;display:block}
.jbtns{display:flex;flex-wrap:wrap;gap:8px;align-items:center}.jbtns select{width:auto;max-width:280px}
.jhint{opacity:.7;font-size:12.5px;line-height:1.5}
.jen>summary{cursor:pointer;font-weight:800;font-size:14px}
.jen[open]>summary{margin-bottom:12px}
</style>
