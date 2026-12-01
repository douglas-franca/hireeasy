import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ApplicationDetailSheet from '@/features/jobs/components/ApplicationDetailSheet.vue'
import { type Application, type CriterionScore } from '@/features/jobs/services/api/jobs.types'
import {
  makeApplication,
  makeCriterionScore,
  makeEvaluation,
  makePendingEvaluation,
} from '@/test-utils/factories'

const evaluated = makeApplication({
  name: 'Ana Souza',
  email: 'ana@example.com',
  evaluation: makeEvaluation({
    overall_score: 82.5,
    summary: 'Boa aderência à vaga.',
    strengths: ['Go em produção'],
    gaps: ['Pouca experiência com filas'],
  }),
})

async function mountSheet(
  props: { application?: Application | null; criteria?: CriterionScore[] } = {},
) {
  const wrapper = mount(ApplicationDetailSheet, {
    attachTo: document.body,
    props: {
      application: evaluated,
      canEvaluate: true,
      criteria: [makeCriterionScore()],
      downloadingId: null,
      errorMessage: null,
      evaluatingId: null,
      isLoading: false,
      isOpen: true,
      ...props,
    },
    global: { plugins: [i18n] },
  })

  await flushPromises()

  return wrapper
}

function sheetText() {
  return document.body.textContent ?? ''
}

describe('ApplicationDetailSheet', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('shows the candidate, the overall score and the written analysis', async () => {
    await mountSheet()

    expect(sheetText()).toContain('Ana Souza')
    expect(sheetText()).toContain('ana@example.com')
    expect(sheetText()).toContain('82,5')
    expect(sheetText()).toContain('Boa aderência à vaga.')
    expect(sheetText()).toContain('Go em produção')
    expect(sheetText()).toContain('Pouca experiência com filas')
  })

  it('shows the score, evidence and reasoning of each criterion', async () => {
    await mountSheet({
      criteria: [
        makeCriterionScore({
          name: 'PostgreSQL',
          rating: 'medium',
          score: 2,
          evidence: 'Modelou o banco de pedidos.',
          reasoning: 'Experiência parcial.',
        }),
      ],
    })

    expect(sheetText()).toContain('PostgreSQL')
    expect(sheetText()).toContain('Modelou o banco de pedidos.')
    expect(sheetText()).toContain('Experiência parcial.')
    expect(document.body.querySelector('[aria-label="Nível: Médio"]')).not.toBeNull()
  })

  it('explains that an unevaluated resume has no analysis yet', async () => {
    await mountSheet({
      application: makeApplication({ evaluation: makePendingEvaluation() }),
      criteria: [],
    })

    expect(sheetText()).toContain('Este currículo ainda não foi avaliado.')
    expect(sheetText()).toContain('A análise por critério aparece depois que o currículo for avaliado.')
  })

  it('explains why an evaluation failed', async () => {
    const failed = makeApplication({
      evaluation: makePendingEvaluation({ status: 'failed', error_code: 'EVALUATION_RATE_LIMITED' }),
    })

    await mountSheet({ application: failed, criteria: [] })

    expect(sheetText()).toContain(
      'O limite de uso da IA foi atingido. Aguarde um pouco e tente de novo.',
    )
  })

  it('emits the application to re-evaluate or download', async () => {
    const wrapper = await mountSheet()

    document.body.querySelector<HTMLButtonElement>('[data-testid="sheet-evaluate"]')?.click()
    document.body.querySelector<HTMLButtonElement>('[data-testid="sheet-download"]')?.click()
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('evaluate')).toEqual([[evaluated]])
    expect(wrapper.emitted('downloadResume')).toEqual([[evaluated]])
    expect(document.body.querySelector('[data-testid="sheet-evaluate"]')?.textContent).toContain(
      'Reavaliar',
    )
  })

  it('renders nothing when there is no candidate selected', async () => {
    await mountSheet({ application: null })

    expect(sheetText()).not.toContain('Ana Souza')
  })
})
