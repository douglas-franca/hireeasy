import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import ProfileForm from '@/features/auth/components/ProfileForm.vue'

function mountProfileForm() {
  return mount(ProfileForm, {
    props: { email: 'ana@example.com', errorMessage: null, initialName: 'Ana Silva', isSaving: false },
    global: { plugins: [i18n] },
  })
}

describe('ProfileForm', () => {
  it('starts with the current name and a read-only email', () => {
    const wrapper = mountProfileForm()

    expect((wrapper.find('#profile-name').element as HTMLInputElement).value).toBe('Ana Silva')
    const email = wrapper.find('#profile-email')
    expect((email.element as HTMLInputElement).value).toBe('ana@example.com')
    expect(email.attributes('readonly')).toBeDefined()
  })

  it('emits the trimmed name when submitted', async () => {
    const wrapper = mountProfileForm()

    await wrapper.find('#profile-name').setValue('  Ana Souza ')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([[{ name: 'Ana Souza' }]])
  })

  it('blocks an empty name', async () => {
    const wrapper = mountProfileForm()

    await wrapper.find('#profile-name').setValue('  ')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
    expect(wrapper.text()).toContain('Informe seu nome.')
  })
})
