import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import { formatEvidenceDuration } from '@/features/jobs/model/evidenceDuration'

const translate = (key: string, named: Record<string, number>, plural: number) =>
  i18n.global.t(key, named, plural)

describe('formatEvidenceDuration', () => {
  it('spells out years and months', () => {
    expect(formatEvidenceDuration(38, translate)).toBe('3 anos e 2 meses')
    expect(formatEvidenceDuration(13, translate)).toBe('1 ano e 1 mês')
  })

  it('shows only the non-zero part', () => {
    expect(formatEvidenceDuration(12, translate)).toBe('1 ano')
    expect(formatEvidenceDuration(24, translate)).toBe('2 anos')
    expect(formatEvidenceDuration(5, translate)).toBe('5 meses')
    expect(formatEvidenceDuration(1, translate)).toBe('1 mês')
  })

  it('has nothing to show without a usable duration', () => {
    expect(formatEvidenceDuration(null, translate)).toBe('')
    expect(formatEvidenceDuration(0, translate)).toBe('')
  })
})
