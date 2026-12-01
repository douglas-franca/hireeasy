import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import CriterionScoreList from '@/features/jobs/components/CriterionScoreList.vue'
import { makeCriterionScore } from '@/test-utils/factories'

function mountList(props: Record<string, unknown> = {}) {
  return mount(CriterionScoreList, {
    props: { criteria: [], errorMessage: null, isLoading: false, ...props },
    global: { plugins: [i18n] },
  })
}

describe('CriterionScoreList', () => {
  it('lists each criterion with its classification, importance and rating level', () => {
    const wrapper = mountList({
      criteria: [
        makeCriterionScore({
          criterion_id: 'a',
          name: 'Go',
          classification: 'mandatory',
          rating: 'strong',
          score: 3,
        }),
        makeCriterionScore({
          criterion_id: 'b',
          name: 'Inglês',
          classification: 'desirable',
          rating: 'weak',
          score: 1,
        }),
      ],
    })

    expect(wrapper.text()).toContain('Go')
    expect(wrapper.text()).toContain('Obrigatório')
    expect(wrapper.text()).toContain('Inglês')
    expect(wrapper.text()).toContain('Desejável')
    expect(wrapper.text()).toContain('Importância 4 de 5')
    expect(wrapper.find('[aria-label="Nível: Forte"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="Nível: Fraco"]').exists()).toBe(true)
  })

  it('draws the rating meter with 3 steps, not 5', () => {
    const wrapper = mountList({ criteria: [makeCriterionScore({ rating: 'strong', score: 3 })] })
    const meter = wrapper.find('[aria-label="Nível: Forte"]')

    expect(meter.findAll('span')).toHaveLength(3)
    expect(meter.findAll('.bg-primary')).toHaveLength(3)
  })

  it('fills only the steps reached by the rating', () => {
    const wrapper = mountList({ criteria: [makeCriterionScore({ rating: 'medium', score: 2 })] })
    const meter = wrapper.find('[aria-label="Nível: Médio"]')

    expect(meter.findAll('.bg-primary')).toHaveLength(2)
  })

  it('names the level in words next to the meter', () => {
    const wrapper = mountList({
      criteria: [
        makeCriterionScore({
          criterion_id: 'a',
          rating: 'none',
          score: 0,
          evidence: '',
          entry_ids: [],
          evidence_months: null,
        }),
      ],
    })

    expect(wrapper.text()).toContain('Nenhum')
    expect(wrapper.find('[aria-label="Nível: Nenhum"]').findAll('.bg-primary')).toHaveLength(0)
  })

  it('presents the evidence as a fact, not as a quote', () => {
    const wrapper = mountList({
      criteria: [
        makeCriterionScore({ evidence: 'Atuou por 3 anos e 2 meses como engenheira Go na Acme.' }),
      ],
    })

    expect(wrapper.find('blockquote').exists()).toBe(false)
    expect(wrapper.find('[data-testid="evidence"]').text()).toContain('O que o currículo mostra')
    expect(wrapper.find('[data-testid="evidence"]').text()).toContain('Atuou por 3 anos e 2 meses')
    expect(wrapper.text()).not.toContain('Trecho do currículo')
  })

  it('omits the evidence block when there is no evidence', () => {
    const wrapper = mountList({ criteria: [makeCriterionScore({ evidence: '' })] })

    expect(wrapper.find('[data-testid="evidence"]').exists()).toBe(false)
  })

  it('marks inferred ratings and explains what that means', () => {
    const inferred = mountList({ criteria: [makeCriterionScore({ inferred: true })] })
    const explicit = mountList({ criteria: [makeCriterionScore({ inferred: false })] })

    expect(inferred.find('[data-testid="inferred-badge"]').text()).toBe('Inferido')
    expect(inferred.find('[data-testid="inferred-badge"]').attributes('title')).toContain(
      'não está explícito',
    )
    expect(explicit.find('[data-testid="inferred-badge"]').exists()).toBe(false)
  })

  it('shows how long the cited experience lasted when known', () => {
    const known = mountList({ criteria: [makeCriterionScore({ evidence_months: 38 })] })
    const unknown = mountList({ criteria: [makeCriterionScore({ evidence_months: null })] })

    expect(known.find('[data-testid="evidence-months"]').text()).toBe(
      '≈ 3 anos e 2 meses nos cargos citados',
    )
    expect(unknown.find('[data-testid="evidence-months"]').exists()).toBe(false)
  })

  it('shows the empty hint only when nothing is loading or failed', () => {
    expect(mountList().text()).toContain('A análise por critério aparece depois')
    expect(mountList({ isLoading: true }).text()).not.toContain('A análise por critério aparece depois')
    expect(mountList({ errorMessage: 'Falhou' }).text()).not.toContain(
      'A análise por critério aparece depois',
    )
    expect(mountList({ errorMessage: 'Falhou' }).text()).toContain('Falhou')
  })
})
