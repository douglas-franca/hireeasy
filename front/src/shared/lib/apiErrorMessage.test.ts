import { AxiosError, type AxiosResponse } from 'axios'
import { describe, expect, it } from 'vitest'

import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'Backend message.' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

describe('getApiErrorMessage', () => {
  it('translates known backend error codes to Portuguese', () => {
    const message = getApiErrorMessage(makeApiError(400, 'JOB_CRITERIA_REQUIRED'))

    expect(message).toBe('Adicione ao menos um critério antes de publicar a vaga.')
  })

  it('falls back to a generic message for unknown codes', () => {
    const message = getApiErrorMessage(makeApiError(500, 'SOMETHING_NEW'))

    expect(message).toBe('Não foi possível concluir a solicitação. Tente novamente.')
  })

  it('reports connectivity problems for errors without a response', () => {
    const message = getApiErrorMessage(new AxiosError('Network Error'))

    expect(message).toBe('Não foi possível conectar ao servidor. Verifique sua conexão.')
  })
})
