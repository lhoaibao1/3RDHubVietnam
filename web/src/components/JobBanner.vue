<script setup lang="ts">
import BrandIcon from '@/components/BrandIcon.vue'
import type { Job } from '@/lib/content'
import { useSite } from '@/stores/site'

// Banner của một vị trí: ảnh do CMS tải lên, nếu chưa có thì tự dựng banner theo tên vị trí để trang luôn có banner.
defineProps<{ job: Job; hero?: boolean }>()
const site = useSite()
</script>

<template>
  <img v-if="job.banner" class="jimg" :class="{ hero }" :src="job.banner" :alt="site.pick(job.title)" :loading="hero ? 'eager' : 'lazy'">
  <span v-else class="jgen" :class="{ hero }" role="img" :aria-label="site.pick(job.title)">
    <i class="b1" /><i class="b2" />
    <span class="jgt">
      <span class="jgb"><BrandIcon /> 3RDHub <b>Vietnam</b></span>
      <small>{{ [site.pick(job.dept), site.pick(job.loc)].filter(Boolean).join(' · ') || '3RDVN Technology' }}</small>
      <strong>{{ site.pick(job.title) }}</strong>
    </span>
    <BrandIcon class="jgr" />
  </span>
</template>
