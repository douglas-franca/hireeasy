import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import SuggestedCriteriaSection from '@/features/jobs/components/SuggestedCriteriaSection.vue'
import { type Criterion } from '@/features/jobs/services/api/jobs.types'
import { makeCriterion } from '@/test-utils/factories'

const first = makeCriterion({ id: 'draft-1', name: 'Go', position: 0 })
const second = makeCriterion({
  id: 'draft-2',
  name: 'PostgreSQL',
  classification: 'desirable',
  position: 1,
})

function mountSection(criteria: Criterion[], props: Record<string, unknown> = {}) {
  return mount(SuggestedCriteriaSection, {
    attachTo: document.body,
    props: { criteria, editingCriterion: null, isDialogOpen: false, ...props },
    global: { plugins: [i18n] },
  })
}

describe('SuggestedCriteriaSection', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('lists the suggested criteria and warns that they cannot be edited after the job is created', () => {
    const wrapper = mountSection([first, second])

    expect(wrapper.text()).toContain('Critérios sugeridos')
    expect(wrapper.text()).toContain('Go')
    expect(wrapper.text()).toContain('PostgreSQL')
    expect(wrapper.text()).toContain('depois de criada, a vaga não permite editar os critérios')
  })

  it('says when there are no criteria left', () => {
    expect(mountSection([]).text()).toContain('Nenhum critério. Adicione ao menos um')
  })

  it('emits add, edit and remove', async () => {
    const wrapper = mountSection([first, second])

    await wrapper.find('[data-testid="add-criterion"]').trigger('click')
    await wrapper.findAll('[data-testid="edit-criterion"]')[1]?.trigger('click')
    await wrapper.findAll('[data-testid="remove-criterion"]')[0]?.trigger('click')

    expect(wrapper.emitted('add')).toHaveLength(1)
    expect(wrapper.emitted('edit')).toEqual([[second]])
    expect(wrapper.emitted('remove')).toEqual([['draft-1']])
  })

  it('opens the dialog prefilled with the criterion being edited', async () => {
    mountSection([first], { isDialogOpen: true, editingCriterion: first })
    await flushPromises()

    expect(document.body.textContent).toContain('Editar critério')
    expect((document.body.querySelector('#criterion-name') as HTMLInputElement).value).toBe('Go')
  })

  it('opens an empty dialog when adding', async () => {
    mountSection([first], { isDialogOpen: true })
    await flushPromises()

    expect(document.body.textContent).toContain('Novo critério')
    expect((document.body.querySelector('#criterion-name') as HTMLInputElement).value).toBe('')
  })
})
