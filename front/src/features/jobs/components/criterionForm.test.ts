import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import CriterionForm from '@/features/jobs/components/CriterionForm.vue'

function mountCriterionForm() {
  return mount(CriterionForm, {
    props: { errorMessage: null, isSubmitting: false },
    global: { plugins: [i18n] },
  })
}

describe('CriterionForm', () => {
  it('emits the criterion with the default classification and importance', async () => {
    const wrapper = mountCriterionForm()

    await wrapper.find('#criterion-name').setValue('Experiência com Go')
    await wrapper.find('#criterion-description').setValue('Pelo menos 2 anos.')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([
      [
        {
          name: 'Experiência com Go',
          description: 'Pelo menos 2 anos.',
          classification: 'mandatory',
          importance: 3,
        },
      ],
    ])
  })

  it('does not emit and shows errors when the name and description are empty', async () => {
    const wrapper = mountCriterionForm()

    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
    expect(wrapper.text()).toContain('Informe o nome do critério.')
    expect(wrapper.text()).toContain('Descreva o critério.')
  })

  it('emits cancel', async () => {
    const wrapper = mountCriterionForm()

    await wrapper.find('[data-testid="cancel"]').trigger('click')

    expect(wrapper.emitted('cancel')).toHaveLength(1)
  })

  it('starts with the given values and keeps them when submitted unchanged', async () => {
    const initialValues = {
      name: 'PostgreSQL',
      description: 'Modelagem e tuning.',
      classification: 'desirable' as const,
      importance: 4,
    }
    const wrapper = mount(CriterionForm, {
      props: { errorMessage: null, initialValues, isSubmitting: false, mode: 'edit' },
      global: { plugins: [i18n] },
    })

    expect((wrapper.find('#criterion-name').element as HTMLInputElement).value).toBe('PostgreSQL')
    expect(wrapper.find('button[type="submit"]').text()).toBe('Salvar critério')

    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([[initialValues]])
  })

  it('labels the submit button as add by default', () => {
    expect(mountCriterionForm().find('button[type="submit"]').text()).toBe('Adicionar critério')
  })
})
