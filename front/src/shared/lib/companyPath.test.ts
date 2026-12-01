import { describe, expect, it } from 'vitest'

import { companyPath } from '@/shared/lib/companyPath'

describe('companyPath', () => {
  it('builds the company root path', () => {
    expect(companyPath('company-1')).toBe('/companies/company-1')
  })

  it('appends path segments under the company', () => {
    expect(companyPath('company-1', 'jobs', 'job-1', 'criteria')).toBe(
      '/companies/company-1/jobs/job-1/criteria',
    )
  })
})
