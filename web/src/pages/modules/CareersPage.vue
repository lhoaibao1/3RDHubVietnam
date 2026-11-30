<script setup lang="ts">
import { computed, ref } from 'vue'
import JobBanner from '@/components/JobBanner.vue'
import Icon from '@/components/Icon.vue'
import Page3D from '@/components/Page3D.vue'
import { usePageFx } from '@/composables/usePageFx'
import { isExpired, jobSlug } from '@/lib/jobs'
import JobMeta from '@/components/JobMeta.vue'
import { useSite } from '@/stores/site'

const site = useSite()
const jobs = computed(() => [...site.jobItems].sort((a, b) => Number(isExpired(a)) - Number(isExpired(b)) || (b.posted || '').localeCompare(a.posted || '')))
const root = ref<HTMLElement | null>(null)
usePageFx(root)
</script>

<template>
  <section ref="root" class="w pg" id="p-tuyen-dung">
    <div class="pgh">
      <div>
        <h1>Cùng xây dựng <span class="o">3RDHub Vietnam.</span></h1>
        <p class="lead">3RDVN Technology đang tìm những người thích làm sản phẩm thật: nền tảng affiliate, tracking và hệ thống vận hành cho ngành tài chính.</p>
      </div>
      <Page3D id="tuyen-dung" tint="#7B4DFF">
        <div class="ft" style="left:18px;top:18px"><b>{{ site.jobItems.length ? site.t('{n} vị trí đang mở').replace('{n}', String(site.jobItems.length)) : site.t('Hãy gửi CV cho chúng tôi') }}</b><span>3RDVN Technology</span></div>
      </Page3D>
    </div>

    <div class="g3 ps0">
      <article class="cd"><span class="ic"><Icon name="rocket" /></span><h3>Sản phẩm thật</h3><p>Làm việc trên hệ thống đang chạy chiến dịch, không phải dự án trình diễn.</p></article>
      <article class="cd"><span class="ic"><Icon name="users" /></span><h3>Đội nhỏ, quyết định nhanh</h3><p>Mỗi người phụ trách trọn một mảng và thấy kết quả công việc của mình.</p></article>
      <article class="cd"><span class="ic"><Icon name="chart-column" /></span><h3>Cùng lớn lên</h3><p>Học hỏi liên tục từ sản phẩm, công nghệ và đối tác tài chính.</p></article>
    </div>

    <div class="ps" data-cms="jobs">
      <img class="jtop" src="/img/banner-tuyen-dung-chung.webp" alt="3RDHub Vietnam đang tuyển dụng" width="1600" height="500">
      <div class="k2">Vị trí đang mở</div>
      <h2>Ứng tuyển ngay</h2>
      <div v-if="jobs.length" class="jgrid">
        <RouterLink v-for="j in jobs" :key="j.id" class="jcard" :class="{ off: isExpired(j) }" :to="'/tuyen-dung/' + jobSlug(j)">
          <span class="jbn">
            <JobBanner :job="j" />
            <em v-if="isExpired(j)" class="exp">{{ site.t('Đã hết hạn') }}</em>
          </span>
          <span class="jb">
            <b class="jt">{{ site.pick(j.title) }}</b>
            <JobMeta :job="j" />
            <span class="jgo">Xem chi tiết và ứng tuyển <Icon name="chevron-right" /></span>
          </span>
        </RouterLink>
      </div>
      <article v-else class="cd ch"><span class="ic"><Icon name="mail" /></span><h3>Hiện chưa có vị trí đang mở</h3><p>Bạn vẫn có thể gửi hồ sơ cho chúng tôi, đội ngũ sẽ liên hệ khi có vị trí phù hợp.</p><div class="acts sm"><RouterLink class="btn or" to="/tuyen-dung/ung-tuyen">Gửi hồ sơ cho chúng tôi</RouterLink></div></article>
    </div>
  </section>
</template>
