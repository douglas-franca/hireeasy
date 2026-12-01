import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ApplicationForm from '@/features/public-jobs/components/ApplicationForm.vue'

function mountApplicationForm() {
  return mount(ApplicationForm, {
    props: { errorMessage: null, isSubmitting: false },
    global: { plugins: [i18n] },
  })
}

async function attachResume(wrapper: ReturnType<typeof mountApplicationForm>, file: File) {
  const input = wrapper.find('#application-resume')
  Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
  await input.trigger('change')
}

describe('ApplicationForm', () => {
  it('emits the candidate data with the selected resume', async () => {
    const wrapper = mountApplicationForm()
    const resume = new File(['%PDF-'], 'bruno.pdf', { type: 'application/pdf' })

    await wrapper.find('#application-name').setValue('Bruno Costa')
    await wrapper.find('#application-email').setValue('bruno@example.com')
    await wrapper.find('#application-phone').setValue('11999999999')
    await attachResume(wrapper, resume)
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([
      [{ name: 'Bruno Costa', email: 'bruno@example.com', phone: '11999999999', resume }],
    ])
    expect(wrapper.text()).toContain('bruno.pdf')
  })

  it('blocks the submission without a resume', async () => {
    const wrapper = mountApplicationForm()

    await wrapper.find('#application-name').setValue('Bruno Costa')
    await wrapper.find('#application-email').setValue('bruno@example.com')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
    expect(wrapper.text()).toContain('Anexe seu currículo em PDF.')
  })

  it('rejects a file that is not a PDF', async () => {
    const wrapper = mountApplicationForm()

    await wrapper.find('#application-name').setValue('Bruno Costa')
    await wrapper.find('#application-email').setValue('bruno@example.com')
    await attachResume(wrapper, new File(['hi'], 'cv.txt', { type: 'text/plain' }))
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
    expect(wrapper.text()).toContain('O currículo precisa ser um arquivo PDF.')
  })

  it('shows the error returned by the server', () => {
    const wrapper = mount(ApplicationForm, {
      props: { errorMessage: 'Você já se candidatou a esta vaga.', isSubmitting: false },
      global: { plugins: [i18n] },
    })

    expect(wrapper.text()).toContain('Você já se candidatou a esta vaga.')
  })
})
