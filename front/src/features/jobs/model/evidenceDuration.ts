const MONTHS_PER_YEAR = 12

type Translate = (key: string, named: Record<string, number>, plural: number) => string

export function formatEvidenceDuration(months: number | null, t: Translate) {
  if (!months) return ''

  const years = Math.floor(months / MONTHS_PER_YEAR)
  const remainingMonths = months % MONTHS_PER_YEAR
  const parts: string[] = []

  if (years > 0) parts.push(t('jobs.evaluation.detail.duration.years', { count: years }, years))

  if (remainingMonths > 0)
    parts.push(t('jobs.evaluation.detail.duration.months', { count: remainingMonths }, remainingMonths))

  return parts.join(` ${t('jobs.evaluation.detail.duration.and', { count: 0 }, 1)} `)
}
