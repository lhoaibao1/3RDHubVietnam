import type { Job } from './content'

export const jobSlug = (j: Job) => j.slug || j.id
const pad = (n: number) => String(n).padStart(2, '0')
/** Hôm nay theo giờ máy người xem, dạng YYYY-MM-DD (so sánh chữ với hạn nộp). */
export const todayISO = () => { const d = new Date(); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` }
/** 2026-12-31 -> 31/12/2026 */
export const fmtDate = (iso?: string) => { const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso || ''); return m ? `${m[3]}/${m[2]}/${m[1]}` : '' }
export const isExpired = (j: Job) => !!j.deadline && j.deadline < todayISO()
/** Số ngày còn lại tới hạn nộp (0 = hôm nay là ngày cuối); null nếu không có hạn. */
export const daysLeft = (j: Job): number | null => {
  if (!j.deadline) return null
  const a = new Date(todayISO() + 'T00:00:00').getTime(), b = new Date(j.deadline + 'T00:00:00').getTime()
  return Math.round((b - a) / 86400000)
}
