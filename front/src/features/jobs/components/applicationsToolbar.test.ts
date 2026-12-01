import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ApplicationsToolbar from '@/features/jobs/components/ApplicationsToolbar.vue'

function mountToolbar(props: Record<string, unknown> = {}) {
  return mount(ApplicationsToolbar, {
    props: {
      evaluatedCount: 1,
      hasEvaluationInProgress: false,
      isEvaluatingAll: false,
      isJobPublished: true,
      pendingCount: 2,
      totalCount: 3,
      ...props,
    },
    global: { plugins: [i18n] },
  })
}

describe('ApplicationsToolbar', () => {
  it('summarizes how many candidates were evaluated', () => {
    expect(mountToolbar().text()).toContain('1 de 3 avaliadas')
  })

  it('evaluates everything that is waiting', async () => {
    const wrapper = mountToolbar()
    const button = wrapper.find('[data-testid="evaluate-all"]')

    expect(button.text()).toBe('Avaliar currículos (2)')
    expect(button.attributes('disabled')).toBeUndefined()

    await button.trigger('click')
    expect(wrapper.emitted('evaluateAll')).toHaveLength(1)
  })

  it('asks to publish the job first when it is still a draft', () => {
    const wrapper = mountToolbar({ isJobPublished: false })

    expect(wrapper.find('[data-testid="evaluate-all"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('Publique a vaga para poder avaliar as candidaturas.')
  })

  it('is disabled and explains the progress while an evaluation is running', () => {
    const wrapper = mountToolbar({ hasEvaluationInProgress: true })

    expect(wrapper.find('[data-testid="evaluate-all"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="evaluate-all"]').text()).toContain('Avaliando…')
    expect(wrapper.text()).toContain('Avaliação em andamento. A lista atualiza sozinha.')
  })

  it('is disabled while the request is being sent', () => {
    const wrapper = mountToolbar({ isEvaluatingAll: true })

    expect(wrapper.find('[data-testid="evaluate-all"]').attributes('disabled')).toBeDefined()
  })

  it('says when everything is already evaluated', () => {
    const wrapper = mountToolbar({ evaluatedCount: 3, pendingCount: 0 })

    expect(wrapper.find('[data-testid="evaluate-all"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('Todas as candidaturas já foram avaliadas.')
  })

  it('explains the ranking order once something was evaluated', () => {
    expect(mountToolbar().text()).toContain('Ordenadas por ranking')
    expect(mountToolbar({ evaluatedCount: 0 }).text()).not.toContain('Ordenadas por ranking')
  })
})
