import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ApplicationsSection from '@/features/jobs/components/ApplicationsSection.vue'
import { makeApplication, makeEvaluation } from '@/test-utils/factories'

function mountSection(props: Record<string, unknown> = {}) {
  return mount(ApplicationsSection, {
    props: {
      applications: [],
      downloadError: null,
      downloadingId: null,
      errorMessage: null,
      evaluatingId: null,
      evaluationError: null,
      hasEvaluationInProgress: false,
      isEvaluatingAll: false,
      isLoading: false,
      jobStatus: 'published',
      ...props,
    },
    global: { plugins: [i18n] },
  })
}

describe('ApplicationsSection', () => {
  it('asks to publish the job when a draft has no applications', () => {
    const wrapper = mountSection({ jobStatus: 'draft' })

    expect(wrapper.text()).toContain('Publique a vaga para começar a receber candidaturas.')
    expect(wrapper.find('[data-testid="evaluate-all"]').exists()).toBe(false)
  })

  it('tells a published job without applications that nobody applied yet', () => {
    expect(mountSection().text()).toContain('Ainda não há candidaturas para esta vaga.')
  })

  it('shows the ranking toolbar and table when there are applications', () => {
    const wrapper = mountSection({
      applications: [
        makeApplication({ id: 'a', evaluation: makeEvaluation() }),
        makeApplication({ id: 'b', name: 'Carla Dias' }),
      ],
    })

    expect(wrapper.text()).toContain('1 de 2 avaliadas')
    expect(wrapper.find('[data-testid="evaluate-all"]').text()).toBe('Avaliar currículos (1)')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
  })

  it('forwards the evaluate-all click and the row actions', async () => {
    const application = makeApplication()
    const wrapper = mountSection({ applications: [application] })

    await wrapper.find('[data-testid="evaluate-all"]').trigger('click')
    await wrapper.find('[data-testid="evaluate"]').trigger('click')
    await wrapper.find('[data-testid="view-analysis"]').trigger('click')
    await wrapper.find('[data-testid="download-resume"]').trigger('click')

    expect(wrapper.emitted('evaluateAll')).toHaveLength(1)
    expect(wrapper.emitted('evaluateOne')).toEqual([[application]])
    expect(wrapper.emitted('viewAnalysis')).toEqual([[application]])
    expect(wrapper.emitted('downloadResume')).toEqual([[application]])
  })

  it('shows loading, list and evaluation errors', () => {
    const wrapper = mountSection({
      applications: [makeApplication()],
      downloadError: 'Falha ao baixar.',
      evaluationError: 'Publique a vaga antes de avaliar as candidaturas.',
      errorMessage: 'Falha ao listar.',
    })

    expect(wrapper.text()).toContain('Falha ao baixar.')
    expect(wrapper.text()).toContain('Publique a vaga antes de avaliar as candidaturas.')
    expect(wrapper.text()).toContain('Falha ao listar.')
  })

  it('shows a skeleton instead of the table while loading', () => {
    const wrapper = mountSection({ isLoading: true })

    expect(wrapper.find('table').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Ainda não há candidaturas')
  })
})
