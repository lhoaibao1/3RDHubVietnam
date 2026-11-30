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
function toggle(j: Job) { open[j.id] = !open[j.id] }
async function banner(j: Job, e: Event) {
  const inp = e.target as HTMLInputElement, f = inp.files?.[0]
  inp.value = ''
  if (!f) return
  if (f.size > 2 * 1024 * 1024) { a.say('Ảnh tối đa 2MB.', true); return }
  try {
    const r = await api<{ path: string }>('POST', 'upload', undefined, { body: f, headers: { 'X-Filename': encodeURIComponent(f.name), 'Content-Type': 'application/octet-stream' } })
    j.banner = r.path
  } catch (err) { a.say((err as Error).message, true) }
}
const en = (p: { vi: string; en?: string }) => p.en ?? ''
</script>

<template>
  <div class="bar">
    <button class="btn" type="button" @click="add">+ Thêm vị trí</button>
    <span class="sub" style="margin:0">{{ jobs.length }} vị trí. Mỗi vị trí có trang riêng /tuyen-dung/địa-chỉ-bài. Bỏ dấu "Đang tuyển" thì ẩn khỏi website; quá hạn nộp thì hiện "Đã hết hạn" và không nhận hồ sơ. Email và hotline ở bài lấy từ tab "Công ty, liên hệ, MXH". Mô tả có công cụ viết: đậm, tiêu đề, danh sách, liên kết, ảnh. Bấm "Lưu, không dịch" nếu không muốn tự dịch.</span>
  </div>
  <div v-if="!jobs.length" class="empty">Chưa có vị trí nào. Website đang hiện "chưa có vị trí đang mở" kèm email để gửi CV.</div>
  <div v-for="(j, i) in jobs" :key="j.id" class="item" :class="{ open: open[j.id] }">
    <div class="hd" @click="(e) => { if (!(e.target as HTMLElement).closest('.acts')) toggle(j) }">
      <span class="tag">{{ j.dept.vi || '—' }}</span>
      <span class="t">{{ j.title.vi || '(vị trí mới)' }}</span>
      <span v-if="j.open" class="tag or">Đang tuyển</span>
      <span v-else class="tag">Ẩn</span>
      <div class="acts">
        <button class="ib" type="button" title="Lên" :disabled="i === 0" @click="move(i, -1)">↑</button>
        <button class="ib" type="button" title="Xuống" :disabled="i === jobs.length - 1" @click="move(i, 1)">↓</button>
        <button class="ib" type="button" title="Xoá" @click="remove(i)">✕</button>
      </div>
    </div>
    <div class="bd">
      <div class="row2">
        <label class="f">Vị trí (Tiếng Việt)<input v-model="j.title.vi" type="text"></label>
        <label class="f">Vị trí (English)<input v-model="j.title.en" type="text"></label>
      </div>
      <div class="row2">
        <label class="f">Bộ phận (Tiếng Việt)<input v-model="j.dept.vi" type="text"></label>
        <label class="f">Bộ phận (English)<input v-model="j.dept.en" type="text"></label>
      </div>
      <div class="row2">
        <label class="f">Địa điểm (Tiếng Việt)<input v-model="j.loc.vi" type="text"></label>
        <label class="f">Địa điểm (English)<input v-model="j.loc.en" type="text"></label>
      </div>
      <div class="row2">
        <label class="f">Ngày đăng<input v-model="j.posted" type="date"></label>
        <label class="f">Hạn nộp hồ sơ (để trống = không giới hạn)<input v-model="j.deadline" type="date"></label>
      </div>
      <div class="row2">
        <label class="f">Số lượng tuyển<input v-model="j.count" type="text" placeholder="Ví dụ: 02"></label>
        <label class="f">Địa chỉ bài (tự tạo từ tên vị trí nếu để trống)<input v-model="j.slug" type="text" placeholder="lap-trinh-vien-go"></label>
      </div>
      <div class="row2">
        <label class="f">Mức lương (Tiếng Việt, trống = Thoả thuận)<input v-model="j.salary!.vi" type="text" placeholder="Ví dụ: 15 - 25 triệu"></label>
        <label class="f">Salary (English)<input v-model="j.salary!.en" type="text"></label>
      </div>
      <div class="row2">
        <label class="f">Cách liên hệ riêng cho vị trí này (Tiếng Việt, không bắt buộc)<textarea v-model="j.contact!.vi" rows="2" placeholder="Ví dụ: Zalo 0398 192 414 gặp anh Bảo" /></label>
        <label class="f">Contact (English)<textarea v-model="j.contact!.en" rows="2" /></label>
      </div>
      <div class="row2">
        <label class="f">Hình thức (Tiếng Việt)<input v-model="j.kind.vi" type="text"></label>
        <label class="f">Hình thức (English)<input v-model="j.kind.en" type="text"></label>
      </div>
      <div class="row2">
        <div class="f">Mô tả công việc (Tiếng Việt)<MdEditor v-model="j.desc.vi" /></div>
        <div class="f">Mô tả công việc (English)<MdEditor :model-value="en(j.desc)" @update:model-value="j.desc.en = $event" /></div>
      </div>
      <div class="row2">
        <div class="f">Yêu cầu, quyền lợi (Tiếng Việt)<MdEditor v-model="j.reqs.vi" /></div>
        <div class="f">Requirements, benefits (English)<MdEditor :model-value="en(j.reqs)" @update:model-value="j.reqs.en = $event" /></div>
      </div>
      <div class="f">Ảnh banner đầu bài (không bắt buộc, nên rộng 1280px, tối đa 2MB)
        <div v-if="j.banner" style="display:flex;gap:10px;align-items:center;margin:6px 0"><img :src="j.banner" alt="" style="height:70px;border-radius:10px"><button class="btn gh sm" type="button" @click="j.banner = ''">Gỡ ảnh</button></div>
        <label class="btn gh sm" style="cursor:pointer;width:max-content">{{ j.banner ? 'Đổi ảnh' : 'Tải ảnh banner' }}<input type="file" accept="image/png,image/jpeg,image/webp" style="display:none" @change="banner(j, $event)"></label>
      </div>
      <label style="display:flex;gap:8px;align-items:center;font-weight:800"><input v-model="j.open" type="checkbox">Đang tuyển (hiện trên website)</label>
    </div>
  </div>
</template>
