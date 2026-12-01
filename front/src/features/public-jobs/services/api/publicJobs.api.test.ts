import { beforeEach, describe, expect, it, vi } from 'vitest'

import { publicJobsApi } from '@/features/public-jobs/services/api/publicJobs.api'
import { type ApplyToJobPayload } from '@/features/public-jobs/services/api/publicJobs.types'
import { http } from '@/shared/lib/http'
import { makeApplication, makeJobDetail } from '@/test-utils/factories'

vi.mock('@/shared/lib/http', () => ({
  http: { get: vi.fn(), post: vi.fn() },
}))

function makeResume() {
  return new File(['%PDF-1.4'], 'bruno.pdf', { type: 'application/pdf' })
}

describe('publicJobsApi', () => {
  beforeEach(() => {
    vi.mocked(http.get).mockReset()
    vi.mocked(http.post).mockReset()
  })

  it('gets a published job by id', async () => {
    const job = makeJobDetail({ status: 'published' })
    vi.mocked(http.get).mockResolvedValue({ data: job })

    const result = await publicJobsApi.get('job-1')

    expect(http.get).toHaveBeenCalledWith('/jobs/job-1')
    expect(result).toEqual(job)
  })

  it('applies with a multipart form containing the resume', async () => {
    const application = makeApplication()
    const resume = makeResume()
    const payload: ApplyToJobPayload = {
      name: 'Bruno Costa',
      email: 'bruno@example.com',
      phone: '11999999999',
      resume,
    }
    vi.mocked(http.post).mockResolvedValue({ data: application })

    const result = await publicJobsApi.apply('job-1', payload)

    const [path, body] = vi.mocked(http.post).mock.calls[0] as [string, FormData]
    expect(path).toBe('/jobs/job-1/applications')
    expect(body).toBeInstanceOf(FormData)
    expect(body.get('name')).toBe('Bruno Costa')
    expect(body.get('email')).toBe('bruno@example.com')
    expect(body.get('phone')).toBe('11999999999')
    expect(body.get('resume')).toBe(resume)
    expect(result).toEqual(application)
  })

  it('leaves the phone out when it was not provided', async () => {
    vi.mocked(http.post).mockResolvedValue({ data: makeApplication() })

    await publicJobsApi.apply('job-1', {
      name: 'Bruno Costa',
      email: 'bruno@example.com',
      phone: '',
      resume: makeResume(),
    })

    const [, body] = vi.mocked(http.post).mock.calls[0] as [string, FormData]
    expect(body.has('phone')).toBe(false)
  })
})
