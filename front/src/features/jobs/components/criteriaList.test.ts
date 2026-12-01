import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import i18n from '@/app/i18n'
import CriteriaList from '@/features/jobs/components/CriteriaList.vue'
import { makeCriterion } from '@/test-utils/factories'

describe('CriteriaList', () => {
  const criteria = [makeCriterion({ id: 'a', name: 'Go' }), makeCriterion({ id: 'b', name: 'SQL' })]

  it('lists the criteria with classification and importance', () => {
    const wrapper = mount(CriteriaList, { props: { criteria }, global: { plugins: [i18n] } })

    expect(wrapper.text()).toContain('Go')
    expect(wrapper.text()).toContain('SQL')
    expect(wrapper.text()).toContain('Obrigatório')
    expect(wrapper.find('[aria-label="Importância 4 de 5"]').exists()).toBe(true)
  })

  it('renders per-criterion actions when a slot is given', () => {
    const wrapper = mount(CriteriaList, {
      props: { criteria },
      slots: { actions: '<button data-testid="row-action">{{ params.criterion.name }}</button>' },
      global: { plugins: [i18n] },
    })

    expect(wrapper.findAll('[data-testid="row-action"]').map((button) => button.text())).toEqual([
      'Go',
      'SQL',
    ])
  })
})
