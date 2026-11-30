<script setup lang="ts">
import { computed, ref } from 'vue'
import Icon from '@/components/Icon.vue'
import JobBanner from '@/components/JobBanner.vue'
import JobApply from '@/components/JobApply.vue'
import JobMeta from '@/components/JobMeta.vue'
import { usePageFx } from '@/composables/usePageFx'
import { jobSlug, isExpired } from '@/lib/jobs'
import { renderRich } from '@/lib/markdown'
import { useSite } from '@/stores/site'

const props = defineProps<{ job: string }>()
const site = useSite()
const root = ref<HTMLElement | null>(null)
usePageFx(root)
const j = computed(() => site.jobItems.find((x) => jobSlug(x) === props.job))
const expired = computed(() => !!j.value && isExpired(j.value))

/** Nội dung viết bằng công cụ của CMS. Bài cũ viết mỗi dòng một ý, không dấu đầu dòng, thì vẫn hiện thành danh sách. */
const rich = (s?: string, bullets = false) => {
  const t = (s || '').trim()
  if (bullets && !/^(#|[-*]\s|\d+[.)]\s|!\[)/m.test(t)) return renderRich(t.split('\n').filter((x) => x.trim()).map((x) => '- ' + x.trim()).join('\n'))
  return renderRich(t)
}
const toForm = () => document.getElementById('ung-tuyen')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
</script>

<template>
  <section ref="root" class="w pg jobpg" id="p-tuyen-dung-ct">
    <RouterLink class="jback" to="/tuyen-dung"><Icon name="chevron-right" />Tất cả vị trí tuyển dụng</RouterLink>

    <div v-if="!j" class="cd ch jnf"><h1>Không tìm thấy vị trí này</h1><p>Vị trí có thể đã đóng hoặc đường dẫn chưa đúng.</p><div class="acts"><RouterLink class="btn or" to="/tuyen-dung">Xem các vị trí đang mở</RouterLink></div></div>

    <template v-else>
      <JobBanner :job="j" hero />
      <div class="jhead">
        <div class="k2">{{ site.pick(j.dept) || 'Tuyển dụng' }}</div>
        <h1>{{ site.pick(j.title) }}</h1>
        <p v-if="expired" class="jexp">{{ site.t('Vị trí này đã hết hạn nộp hồ sơ.') }}</p>
      </div>

      <div class="jcols">
        <article class="jmain">
          <div v-if="site.pick(j.desc)" class="jsec"><h2>Mô tả công việc</h2><!-- eslint-disable-next-line vue/no-v-html --><div class="lbody jobrt" v-html="rich(site.pick(j.desc))" /></div>
          <div v-if="site.pick(j.reqs)" class="jsec"><h2>Yêu cầu và quyền lợi</h2><!-- eslint-disable-next-line vue/no-v-html --><div class="lbody jobrt" v-html="rich(site.pick(j.reqs), true)" /></div>
          <div id="ung-tuyen" class="jsec">
            <h2>Nộp hồ sơ</h2>
            <p v-if="expired" class="sub">{{ site.t('Vị trí đã hết hạn nộp hồ sơ. Bạn có thể liên hệ trực tiếp để hỏi thêm.') }}</p>
            <JobApply v-else :position="j.title.vi" :uid="'ja-' + j.id" />
          </div>
        </article>

        <aside class="jside">
          <div class="cd">
            <h3>Thông tin tuyển dụng</h3>
            <JobMeta :job="j" full />
            <a v-if="!expired" class="btn or" href="#ung-tuyen" @click.prevent="toForm">Ứng tuyển ngay</a>
          </div>
          <div class="cd">
            <h3>Liên hệ</h3>
            <p v-if="site.pick(j.contact)" class="jct">{{ site.pick(j.contact) }}</p>
            <ul class="jmeta">
              <li><Icon name="mail" /><small>Email</small><b><a :href="'mailto:' + site.S('email')">{{ site.S('email') }}</a></b></li>
              <li><Icon name="phone" /><small>Hotline</small><b><a :href="'tel:' + site.S('hotline_tel')">{{ site.S('hotline') }}</a></b></li>
              <li><Icon name="map-pin" /><small>Địa chỉ</small><b>{{ site.SL('address') }}</b></li>
            </ul>
          </div>
        </aside>
      </div>
    </template>
  </section>
</template>
