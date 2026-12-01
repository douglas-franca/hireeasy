import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import SuggestionNotes from '@/features/jobs/components/SuggestionNotes.vue'
import { type SuggestionWarning } from '@/features/jobs/services/api/jobs.types'

function mountNotes(assumptions: string[], warnings: SuggestionWarning[]) {
  return mount(SuggestionNotes, { props: { assumptions, warnings }, global: { plugins: [i18n] } })
}

describe('SuggestionNotes', () => {
  it('renders nothing when the AI had no assumptions or warnings', () => {
    expect(mountNotes([], []).text()).toBe('')
  })

  it('lists the assumptions', () => {
    const wrapper = mountNotes(['Trabalho remoto.', 'Contratação CLT.'], [])

    expect(wrapper.text()).toContain('Premissas da IA')
    expect(wrapper.text()).toContain('Trabalho remoto.')
    expect(wrapper.text()).toContain('Contratação CLT.')
    expect(wrapper.text()).not.toContain('Pontos de atenção')
  })

  it('labels each warning with its type', () => {
    const wrapper = mountNotes(
      [],
      [
        { type: 'discriminatory', message: 'Evite exigir idade máxima.' },
        { type: 'too_many_mandatory', message: 'Há mais de 3 obrigatórios.' },
      ],
    )

    expect(wrapper.text()).toContain('Pontos de atenção')
    expect(wrapper.text()).toContain('Possível discriminação')
    expect(wrapper.text()).toContain('Evite exigir idade máxima.')
    expect(wrapper.text()).toContain('Muitos obrigatórios')
    expect(wrapper.text()).toContain('Há mais de 3 obrigatórios.')
    expect(wrapper.text()).not.toContain('Premissas da IA')
  })
})
