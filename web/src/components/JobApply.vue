<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useSite } from '@/stores/site'

// Nộp hồ sơ ngay trên web: gửi về /api/lead với nhu cầu "Ứng tuyển: <vị trí>", hiện trong CMS tab Yêu cầu khách và báo về email đội ngũ.
const props = defineProps<{ position: string; uid: string }>()
const site = useSite()
const f = reactive({ name: '', phone: '', email: '', cv: '', msg: '', website: '' })
const busy = ref(false)
const done = ref(false)
const msg = ref('')
const msgClass = ref('')
function say(text: string, cls = '') { msg.value = text; msgClass.value = cls }

async function submit() {
  say('')
  if (f.name.trim().length < 2) { say(site.t('Nhập họ và tên.'), 'err2'); return }
  if (f.phone.replace(/\D/g, '').length < 9) { say(site.t('Số điện thoại cần ít nhất 9 chữ số.'), 'err2'); return }
  if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(f.email.trim())) { say(site.t('Email không hợp lệ.'), 'err2'); return }
  if (f.cv.trim() && !/^https?:\/\/\S+$/i.test(f.cv.trim())) { say(site.t('Liên kết CV phải bắt đầu bằng http:// hoặc https://'), 'err2'); return }
  busy.value = true
  say(site.t('Đang gửi...'))
  try {
    const message = (f.cv.trim() ? 'CV: ' + f.cv.trim() + '\n\n' : '') + f.msg.trim()
    const r = await fetch('/api/lead', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: f.name.trim(), phone: f.phone.trim(), email: f.email.trim(), need: 'Ứng tuyển: ' + props.position, message, website: f.website, lang: site.lang }),
    })
    const j = await r.json().catch(() => ({}))
    if (r.ok && j.ok) { done.value = true; say('') } else say(j.error || site.t('Chưa gửi được, vui lòng thử lại.'), 'err2')
  } catch {
    say(site.t('Chưa gửi được, vui lòng thử lại.'), 'err2')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div v-if="done" class="jobok"><b>Đã nhận hồ sơ của bạn!</b><span>Cảm ơn bạn đã ứng tuyển. Chúng tôi sẽ xem hồ sơ và liên hệ nếu phù hợp, đồng thời gửi email xác nhận cho bạn.</span></div>
  <form v-else class="jobform" novalidate @submit.prevent="submit">
    <h4>Nộp hồ sơ ngay</h4>
    <div class="two">
      <label :for="uid + 'n'">Họ và tên<input :id="uid + 'n'" v-model="f.name" name="name" autocomplete="name"></label>
      <label :for="uid + 'p'">Số điện thoại<input :id="uid + 'p'" v-model="f.phone" name="phone" type="tel" autocomplete="tel"></label>
    </div>
    <label :for="uid + 'e'">Email<input :id="uid + 'e'" v-model="f.email" name="email" type="email" autocomplete="email" placeholder="ban@email.com"></label>
    <label :for="uid + 'c'">Liên kết CV (Google Drive, LinkedIn, GitHub...)<input :id="uid + 'c'" v-model="f.cv" name="cv" type="url" data-nl placeholder="https://"></label>
    <input v-model="f.website" name="website" tabindex="-1" autocomplete="off" aria-hidden="true" style="position:absolute;left:-9999px;width:1px;height:1px;opacity:0">
    <label :for="uid + 'm'">Giới thiệu ngắn<textarea :id="uid + 'm'" v-model="f.msg" name="msg" placeholder="Kinh nghiệm, điều bạn muốn làm cùng chúng tôi" /></label>
    <button class="btn or" type="submit" :disabled="busy">Gửi hồ sơ</button>
    <p class="msg" :class="msgClass" aria-live="polite">{{ msg }}</p>
  </form>
</template>
