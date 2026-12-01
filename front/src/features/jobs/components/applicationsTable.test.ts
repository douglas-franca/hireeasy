import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ApplicationsTable from '@/features/jobs/components/ApplicationsTable.vue'
import { type Application } from '@/features/jobs/services/api/jobs.types'
import { makeApplication, makeEvaluation, makePendingEvaluation } from '@/test-utils/factories'

const first = makeApplication({
  id: 'a',
  name: 'Ana Souza',
  email: 'ana@example.com',
  evaluation: makeEvaluation({ overall_score: 91.5, meets_mandatory: true }),
})
const second = makeApplication({
  id: 'b',
  name: 'Bruno Costa',
  email: 'bruno@example.com',
  evaluation: makeEvaluation({ overall_score: 64, meets_mandatory: false }),
})
const waiting = makeApplication({ id: 'c', name: 'Carla Dias', email: 'carla@example.com' })
const running = makeApplication({
  id: 'd',
  name: 'Davi Lima',
  evaluation: makePendingEvaluation({ status: 'evaluating' }),
})

function mountTable(applications: Application[], props: Record<string, unknown> = {}) {
  return mount(ApplicationsTable, {
    props: { applications, canEvaluate: true, downloadingId: null, evaluatingId: null, ...props },
    global: { plugins: [i18n] },
  })
}

function rowTexts(wrapper: ReturnType<typeof mountTable>) {
  return wrapper.findAll('tbody tr').map((row) => row.text())
}

describe('ApplicationsTable', () => {
  it('lists the candidates in the order received with their ranking position', () => {
    const rows = rowTexts(mountTable([first, second, waiting]))

    expect(rows[0]).toContain('Ana Souza')
    expect(rows[0]?.startsWith('1')).toBe(true)
    expect(rows[1]).toContain('Bruno Costa')
    expect(rows[1]?.startsWith('2')).toBe(true)
    expect(rows[2]).toContain('Carla Dias')
    expect(rows[2]?.startsWith('—')).toBe(true)
  })

  it('shows score, mandatory result and evaluation status', () => {
    const rows = rowTexts(mountTable([first, second, waiting, running]))

    expect(rows[0]).toContain('91,5')
    expect(rows[0]).toContain('Atende')
    expect(rows[0]).toContain('Avaliada')
    expect(rows[1]).toContain('Não atende')
    expect(rows[2]).toContain('Pendente')
    expect(rows[3]).toContain('Avaliando')
  })

  it('emits the application when viewing the analysis', async () => {
    const wrapper = mountTable([first, second])

    await wrapper.findAll('[data-testid="view-analysis"]')[1]?.trigger('click')

    expect(wrapper.emitted('viewAnalysis')).toEqual([[second]])
  })

  it('offers re-evaluation for evaluated candidates and evaluation for the others', async () => {
    const wrapper = mountTable([first, waiting])
    const buttons = wrapper.findAll('[data-testid="evaluate"]')

    expect(buttons[0]?.text()).toBe('Reavaliar')
    expect(buttons[1]?.text()).toBe('Avaliar')

    await buttons[1]?.trigger('click')
    expect(wrapper.emitted('evaluate')).toEqual([[waiting]])
  })

  it('blocks the evaluation of a candidate that is already being evaluated', () => {
    const wrapper = mountTable([running])

    expect(wrapper.find('[data-testid="evaluate"]').attributes('disabled')).toBeDefined()
  })

  it('blocks every evaluation while another request is being sent or the job is a draft', () => {
    const sending = mountTable([waiting], { evaluatingId: 'other' })
    const draft = mountTable([waiting], { canEvaluate: false })

    expect(sending.find('[data-testid="evaluate"]').attributes('disabled')).toBeDefined()
    expect(draft.find('[data-testid="evaluate"]').attributes('disabled')).toBeDefined()
  })

  it('emits the application when downloading the resume', async () => {
    const wrapper = mountTable([first])

    await wrapper.find('[data-testid="download-resume"]').trigger('click')

    expect(wrapper.emitted('downloadResume')).toEqual([[first]])
  })
})
