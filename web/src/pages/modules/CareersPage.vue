<script setup lang="ts">
import { ref } from 'vue'
import JobApply from '@/components/JobApply.vue'
import Icon from '@/components/Icon.vue'
import Page3D from '@/components/Page3D.vue'
import { usePageFx } from '@/composables/usePageFx'
import { useSite } from '@/stores/site'

const site = useSite()
const root = ref<HTMLElement | null>(null)
usePageFx(root)
const lines = (s?: string) => (s || '').split('\n').map((x) => x.replace(/^\s*[-•*]\s*/, '').trim()).filter(Boolean)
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
      <div class="k2">Vị trí đang mở</div>
      <h2>Ứng tuyển ngay</h2>
      <template v-if="site.jobItems.length">
        <div class="fq2"><details v-for="j in site.jobItems" :key="j.id" class="job">
          <summary><span>{{ site.pick(j.title) }}<small>{{ [site.pick(j.dept), site.pick(j.loc), site.pick(j.kind)].filter(Boolean).join(' · ') }}</small></span></summary>
          <div class="jobbd">
            <p v-if="j.desc.vi || j.desc.en" class="jobp">{{ site.pick(j.desc) }}</p>
            <ul v-if="lines(site.pick(j.reqs)).length" class="jobl"><li v-for="(l, i) in lines(site.pick(j.reqs))" :key="i">{{ l }}</li></ul>
            <JobApply :position="j.title.vi" :uid="'ja-' + j.id" />
          </div>
        </details></div>
      </template>
      <article v-else class="cd ch"><span class="ic"><Icon name="mail" /></span><h3>Hiện chưa có vị trí đang mở</h3><p>Bạn vẫn có thể gửi hồ sơ cho chúng tôi, đội ngũ sẽ liên hệ khi có vị trí phù hợp.</p><JobApply :position="'Ứng tuyển chung'" uid="ja-gen" /></article>
    </div>
  </section>
</template>
