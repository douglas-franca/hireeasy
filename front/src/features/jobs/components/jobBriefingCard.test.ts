import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import JobBriefingCard from '@/features/jobs/components/JobBriefingCard.vue'

const validBriefing = 'Preciso de uma pessoa para o backend em Go.'

function mountCard(props: Record<string, unknown> = {}) {
  return mount(JobBriefingCard, {
    props: { errorMessage: null, hasDraft: false, isSuggesting: false, ...props },
    global: { plugins: [i18n] },
  })
}

describe('JobBriefingCard', () => {
  it('emits the trimmed briefing', async () => {
    const wrapper = mountCard()

    await wrapper.find('#job-briefing').setValue(`  ${validBriefing}  `)
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('suggest')).toEqual([[validBriefing]])
  })

  it('blocks a briefing that is too short and says why', async () => {
    const wrapper = mountCard()

    await wrapper.find('#job-briefing').setValue('curto demais')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('suggest')).toBeUndefined()
    expect(wrapper.text()).toContain('Descreva a vaga com pelo menos 20 caracteres.')
  })

  it('shows how many characters were typed', async () => {
    const wrapper = mountCard()

    await wrapper.find('#job-briefing').setValue('abcde')

    expect(wrapper.text()).toContain('5 / 4000')
  })

  it('offers to generate again and warns that the draft will be replaced', () => {
    const wrapper = mountCard({ hasDraft: true })

    expect(wrapper.find('[data-testid="suggest-submit"]').text()).toBe('Gerar novamente')
    expect(wrapper.text()).toContain('Gerar novamente substitui o rascunho abaixo')
    expect(mountCard().find('[data-testid="suggest-submit"]').text()).toBe('Gerar rascunho')
    expect(mountCard().text()).not.toContain('substitui o rascunho')
  })

  it('disables the button and sets expectations while the AI is working', () => {
    const wrapper = mountCard({ isSuggesting: true })

    expect(wrapper.find('[data-testid="suggest-submit"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="suggest-submit"]').text()).toContain('Gerando…')
    expect(wrapper.text()).toContain('Pode levar até 1 minuto.')
  })

  it('shows the error returned by the AI', () => {
    const wrapper = mountCard({ errorMessage: 'O assistente de IA está ocupado.' })

    expect(wrapper.text()).toContain('O assistente de IA está ocupado.')
  })
})
