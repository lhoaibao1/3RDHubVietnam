<script setup lang="ts">
import Icon from '@/components/Icon.vue'
import type { Job } from '@/lib/content'
import { daysLeft, fmtDate, isExpired } from '@/lib/jobs'
import { useSite } from '@/stores/site'

// Các thông tin chính của một vị trí: bộ phận, địa điểm, hình thức, số lượng, lương, ngày đăng, hạn nộp.
defineProps<{ job: Job; full?: boolean }>()
const site = useSite()
</script>

<template>
  <ul class="jmeta">
    <li v-if="job.dept.vi"><Icon name="building" /><small>Bộ phận</small><b>{{ site.pick(job.dept) }}</b></li>
    <li v-if="job.loc.vi"><Icon name="map-pin" /><small>Địa điểm</small><b>{{ site.pick(job.loc) }}</b></li>
    <li v-if="job.kind.vi"><Icon name="clock" /><small>Hình thức</small><b>{{ site.pick(job.kind) }}</b></li>
    <li v-if="job.count"><Icon name="users" /><small>Số lượng tuyển</small><b>{{ job.count }}</b></li>
    <li v-if="full || job.salary?.vi"><Icon name="wallet" /><small>Mức lương</small><b>{{ site.pick(job.salary) || site.t('Thoả thuận') }}</b></li>
    <li v-if="job.posted"><Icon name="file-text" /><small>Ngày đăng</small><b>{{ fmtDate(job.posted) }}</b></li>
    <li v-if="full || job.deadline"><Icon name="target" /><small>Hạn nộp hồ sơ</small>
      <b>{{ job.deadline ? fmtDate(job.deadline) : site.t('Không giới hạn') }}</b>
      <em v-if="job.deadline && isExpired(job)" class="exp">{{ site.t('Đã hết hạn') }}</em>
      <em v-else-if="daysLeft(job) !== null && (daysLeft(job) as number) <= 14" class="soon">{{ site.t('Còn {n} ngày').replace('{n}', String(daysLeft(job))) }}</em>
    </li>
  </ul>
</template>
