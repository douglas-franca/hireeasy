import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import JobForm from '@/features/jobs/components/JobForm.vue'

function mountJobForm() {
  return mount(JobForm, {
    props: { errorMessage: null, isSubmitting: false },
    global: { plugins: [i18n] },
  })
}

describe('JobForm', () => {
  it('emits the normalized values when submitted', async () => {
    const wrapper = mountJobForm()

    await wrapper.find('#job-name').setValue('  Desenvolvedora Backend  ')
    await wrapper.find('#job-description').setValue('Construir APIs em Go.')
    await wrapper.find('[data-testid="responsibility-0"]').setValue('  Desenhar APIs  ')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([
      [
        {
          name: 'Desenvolvedora Backend',
          description: 'Construir APIs em Go.',
          seniority: '',
          responsibilities: ['Desenhar APIs'],
        },
      ],
    ])
  })

  it('lets the user add and remove responsibilities', async () => {
    const wrapper = mountJobForm()

    await wrapper.find('[data-testid="add-responsibility"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="responsibility-"]')).toHaveLength(2)

    await wrapper.find('[data-testid="remove-responsibility-1"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="responsibility-"]')).toHaveLength(1)
  })

  it('shows field errors and does not emit when required fields are missing', async () => {
    const wrapper = mountJobForm()

    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
    expect(wrapper.text()).toContain('Informe o nome da vaga.')
    expect(wrapper.text()).toContain('Descreva a vaga.')
  })

  it('emits cancel when the user gives up', async () => {
    const wrapper = mountJobForm()

    await wrapper.find('[data-testid="cancel"]').trigger('click')

    expect(wrapper.emitted('cancel')).toHaveLength(1)
  })

  it('shows the submit error returned by the API', () => {
    const wrapper = mount(JobForm, {
      props: { errorMessage: 'Empresa não encontrada.', isSubmitting: false },
      global: { plugins: [i18n] },
    })

    expect(wrapper.text()).toContain('Empresa não encontrada.')
  })

  it('starts with the suggested job and emits it when submitted', async () => {
    const wrapper = mount(JobForm, {
      props: {
        errorMessage: null,
        initialValues: {
          name: 'Desenvolvedora Backend Go',
          description: 'Construir APIs em Go.',
          seniority: 'senior',
          responsibilities: ['Desenhar APIs', 'Escrever testes'],
        },
        isSubmitting: false,
      },
      global: { plugins: [i18n] },
    })

    expect((wrapper.find('#job-name').element as HTMLInputElement).value).toBe(
      'Desenvolvedora Backend Go',
    )
    expect(wrapper.findAll('[data-testid^="responsibility-"]')).toHaveLength(2)

    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([
      [
        {
          name: 'Desenvolvedora Backend Go',
          description: 'Construir APIs em Go.',
          seniority: 'senior',
          responsibilities: ['Desenhar APIs', 'Escrever testes'],
        },
      ],
    ])
  })

  it('renders extra content right before the buttons', () => {
    const wrapper = mount(JobForm, {
      props: { errorMessage: null, isSubmitting: false },
      slots: { default: '<div data-testid="extra">Critérios sugeridos</div>' },
      global: { plugins: [i18n] },
    })
    const html = wrapper.html()

    expect(wrapper.find('[data-testid="extra"]').exists()).toBe(true)
    expect(html.indexOf('data-testid="extra"')).toBeLessThan(html.indexOf('data-testid="cancel"'))
  })
})
