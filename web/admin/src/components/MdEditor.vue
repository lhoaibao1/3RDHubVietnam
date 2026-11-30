<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '../api'
import { useAdmin } from '../store'
import { renderRich } from '@/lib/markdown'

// Công cụ viết: thanh nút chèn định dạng (đậm, nghiêng, tiêu đề, danh sách, liên kết, ảnh) vào ô văn bản, có xem trước.
const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()
const a = useAdmin()
const el = ref<HTMLTextAreaElement | null>(null)
const preview = ref(false)
const html = computed(() => renderRich(props.modelValue))

/** Ô viết tự giãn xuống theo nội dung, không có thanh cuộn trong ô nên không bị cắt đầu cắt đuôi. */
function grow() {
  const t = el.value
  if (!t) return
  t.style.height = 'auto'
  t.style.height = Math.max(160, t.scrollHeight + 4) + 'px'
}
// thẻ vị trí đang đóng (display:none) thì chưa đo được: đo lại khi ô hiện ra hoặc đổi độ rộng
let ro: ResizeObserver | null = null, lastW = 0
onMounted(() => {
  requestAnimationFrame(grow)
  if (window.ResizeObserver && el.value) {
    ro = new ResizeObserver(() => { const w = el.value?.offsetWidth ?? 0; if (w && w !== lastW) { lastW = w; grow() } })
    ro.observe(el.value)
  }
})
onBeforeUnmount(() => ro?.disconnect())
watch(() => props.modelValue, () => nextTick(grow))
watch(preview, (p) => { if (!p) nextTick(grow) })

function set(v: string, selStart?: number, selEnd?: number) {
  emit('update:modelValue', v)
  requestAnimationFrame(() => { const t = el.value; if (t && selStart !== undefined) { t.focus(); t.setSelectionRange(selStart, selEnd ?? selStart) } })
}
/** Bao đoạn đang chọn bằng trước/sau (đậm, nghiêng, liên kết). */
function wrap(before: string, after = before, ph = 'chữ') {
  const t = el.value!, v = props.modelValue, s = t.selectionStart, e = t.selectionEnd
  const mid = v.slice(s, e) || ph
  set(v.slice(0, s) + before + mid + after + v.slice(e), s + before.length, s + before.length + mid.length)
}
/** Thêm tiền tố vào đầu mỗi dòng đang chọn (tiêu đề, danh sách). */
function prefix(p: string | ((i: number) => string)) {
  const t = el.value!, v = props.modelValue
  const s = v.lastIndexOf('\n', t.selectionStart - 1) + 1
  let e = v.indexOf('\n', t.selectionEnd); if (e < 0) e = v.length
  const lines = v.slice(s, e).split('\n').map((l, i) => (typeof p === 'string' ? p : p(i)) + l.replace(/^(#{2,3}\s+|[-*]\s+|\d+[.)]\s+)/, ''))
  const out = lines.join('\n')
  set(v.slice(0, s) + out + v.slice(e), s, s + out.length)
}
function link() {
  const url = prompt('Địa chỉ liên kết (https://... hoặc /duong-dan):', 'https://')
  if (url) wrap('[', '](' + url + ')', 'chữ liên kết')
}
function insert(txt: string) {
  const t = el.value!, v = props.modelValue, s = t.selectionStart
  const pre = s > 0 && v[s - 1] !== '\n' ? '\n\n' : ''
  set(v.slice(0, s) + pre + txt + '\n\n' + v.slice(t.selectionEnd), s + pre.length + txt.length + 2)
}
async function image(e: Event) {
  const inp = e.target as HTMLInputElement, f = inp.files?.[0]
  inp.value = ''
  if (!f) return
  if (f.size > 2 * 1024 * 1024) { a.say('Ảnh tối đa 2MB. Nên dùng ảnh WEBP hoặc JPG rộng khoảng 1280px.', true); return }
  try {
    const r = await api<{ path: string }>('POST', 'upload', undefined, { body: f, headers: { 'X-Filename': encodeURIComponent(f.name), 'Content-Type': 'application/octet-stream' } })
    insert('![' + f.name.replace(/\.[^.]+$/, '').replace(/[\[\]()]/g, '') + '](' + r.path + ')')
  } catch (err) { a.say((err as Error).message, true) }
}
</script>

<template>
  <div class="mde">
    <div class="mdt" role="toolbar" aria-label="Công cụ viết">
      <button type="button" title="Chữ đậm" @click="wrap('**')"><b>B</b></button>
      <button type="button" title="Chữ nghiêng" @click="wrap('*')"><i>I</i></button>
      <button type="button" title="Tiêu đề lớn" @click="prefix('## ')">H2</button>
      <button type="button" title="Tiêu đề nhỏ" @click="prefix('### ')">H3</button>
      <button type="button" title="Danh sách gạch đầu dòng" @click="prefix('- ')">• Danh sách</button>
      <button type="button" title="Danh sách đánh số" @click="prefix((i) => i + 1 + '. ')">1. Số</button>
      <button type="button" title="Chèn liên kết" @click="link">Liên kết</button>
      <label class="mdi" title="Chèn ảnh (tối đa 2MB)">Ảnh<input type="file" accept="image/png,image/jpeg,image/webp,image/gif" style="display:none" @change="image"></label>
      <span style="flex:1" />
      <button type="button" :class="{ on: preview }" @click="preview = !preview">{{ preview ? 'Đang xem trước' : 'Xem trước' }}</button>
    </div>
    <div v-if="preview" class="mdp lbody" v-html="html || '<p style=&quot;opacity:.6&quot;>Chưa có nội dung.</p>'" />
    <textarea v-show="!preview" ref="el" :value="modelValue" :placeholder="placeholder" rows="6" @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value); grow()" />
    <small class="mdh">Xuống dòng bằng Enter, cách một dòng trống để sang đoạn mới. Ảnh chèn ở dòng riêng.</small>
  </div>
</template>

<style>
.mde{display:grid;gap:6px}
.mdt{display:flex;flex-wrap:wrap;gap:4px;align-items:center}
.mdt button,.mdt .mdi{border:1.5px solid var(--line,#ddd);background:var(--card,#fff);border-radius:10px;padding:5px 10px;font:inherit;font-size:13px;font-weight:800;cursor:pointer;color:inherit}
.mdt button:hover,.mdt .mdi:hover,.mdt button.on{border-color:var(--or,#FF6A2B);color:var(--or,#FF6A2B)}
.mde textarea{min-height:160px;resize:none;overflow:hidden;line-height:1.6}
.mdp{border:1.5px dashed var(--line,#ddd);border-radius:14px;padding:12px 16px;min-height:160px}
.mdp img{max-width:100%;border-radius:12px}
.mdh{opacity:.65;font-size:12px}
</style>
