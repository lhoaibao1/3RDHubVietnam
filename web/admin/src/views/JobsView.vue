<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useAdmin } from '../store'
import type { Job } from '@/lib/content'
import AutoTextarea from '../components/AutoTextarea.vue'

const a = useAdmin()
const jobs = computed(() => a.content!.jobs!)
const open = reactive<Record<string, boolean>>({})
const uid = () => 'j' + Math.random().toString(36).slice(2, 8)

function add() {
  const id = uid()
  jobs.value.push({ id, title: { vi: '', en: '' }, dept: { vi: '', en: '' }, loc: { vi: 'Đà Nẵng', en: 'Da Nang' }, kind: { vi: 'Toàn thời gian', en: 'Full-time' }, desc: { vi: '', en: '' }, reqs: { vi: '', en: '' }, open: true })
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
const en = (p: { vi: string; en?: string }) => p.en ?? ''
</script>

<template>
  <div class="bar">
    <button class="btn" type="button" @click="add">+ Thêm vị trí</button>
    <span class="sub" style="margin:0">{{ jobs.length }} vị trí. Vị trí bỏ dấu "Đang tuyển" sẽ ẩn khỏi website. Ứng viên gửi CV qua email liên hệ ở tab "Công ty, liên hệ, MXH". Bản tiếng Anh tự dịch khi lưu.</span>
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
        <label class="f">Hình thức (Tiếng Việt)<input v-model="j.kind.vi" type="text"></label>
        <label class="f">Hình thức (English)<input v-model="j.kind.en" type="text"></label>
      </div>
      <div class="row2">
        <label class="f">Mô tả công việc (Tiếng Việt)<AutoTextarea v-model="j.desc.vi" /></label>
        <label class="f">Mô tả công việc (English)<AutoTextarea :model-value="en(j.desc)" @update:model-value="j.desc.en = $event" /></label>
      </div>
      <div class="row2">
        <label class="f">Yêu cầu, quyền lợi (mỗi dòng một ý)<AutoTextarea v-model="j.reqs.vi" /></label>
        <label class="f">Requirements, benefits (one per line)<AutoTextarea :model-value="en(j.reqs)" @update:model-value="j.reqs.en = $event" /></label>
      </div>
      <label style="display:flex;gap:8px;align-items:center;font-weight:800"><input v-model="j.open" type="checkbox">Đang tuyển (hiện trên website)</label>
    </div>
  </div>
</template>
