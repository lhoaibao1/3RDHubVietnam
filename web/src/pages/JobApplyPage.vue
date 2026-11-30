<script setup lang="ts">
import { computed, ref } from 'vue'
import Icon from '@/components/Icon.vue'
import JobApply from '@/components/JobApply.vue'
import JobMeta from '@/components/JobMeta.vue'
import { usePageFx } from '@/composables/usePageFx'
import { isExpired, jobSlug } from '@/lib/jobs'
import { useSite } from '@/stores/site'

// Trang nộp hồ sơ: chỉ mở khi người xem bấm "Ứng tuyển" ở bài tuyển dụng (job trống = gửi hồ sơ chung, không theo vị trí).
const props = defineProps<{ job: string }>()
const site = useSite()
const root = ref<HTMLElement | null>(null)
usePageFx(root)
const general = computed(() => !props.job)
const j = computed(() => site.jobItems.find((x) => jobSlug(x) === props.job))
const expired = computed(() => !!j.value && isExpired(j.value))
const back = computed(() => (general.value || !j.value ? '/tuyen-dung' : '/tuyen-dung/' + props.job))
</script>

<template>
  <section ref="root" class="w pg jobpg" id="p-ung-tuyen">
    <RouterLink class="jback" :to="back"><Icon name="chevron-right" />{{ general || !j ? 'Tất cả vị trí tuyển dụng' : 'Quay lại bài tuyển dụng' }}</RouterLink>

    <div v-if="!general && !j" class="cd ch jnf"><h1>Không tìm thấy vị trí này</h1><p>Vị trí có thể đã đóng hoặc đường dẫn chưa đúng.</p><div class="acts"><RouterLink class="btn or" to="/tuyen-dung">Xem các vị trí đang mở</RouterLink></div></div>

    <template v-else>
      <div class="jhead">
        <div class="k2">Nộp hồ sơ</div>
        <h1 v-if="j">{{ site.pick(j.title) }}</h1>
        <h1 v-else>Gửi hồ sơ cho 3RDVN Technology</h1>
        <p v-if="!j" class="lead">Hiện chưa chọn vị trí cụ thể. Hãy giới thiệu ngắn về bạn, đội ngũ sẽ liên hệ khi có vị trí phù hợp.</p>
      </div>
      <div class="jcols">
        <article class="jmain">
          <p v-if="expired" class="jexp">{{ site.t('Vị trí này đã hết hạn nộp hồ sơ.') }}</p>
          <JobApply v-else :position="j ? j.title.vi : 'Ứng tuyển chung'" :uid="'ja-' + (j ? j.id : 'gen')" />
        </article>
        <aside v-if="j" class="jside">
          <div class="cd"><h3>Thông tin tuyển dụng</h3><JobMeta :job="j" full /></div>
        </aside>
      </div>
    </template>
  </section>
</template>
