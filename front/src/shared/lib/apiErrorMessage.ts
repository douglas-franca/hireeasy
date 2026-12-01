import i18n from '@/app/i18n'
import { toApiError } from '@/shared/lib/apiError'

const FALLBACK_CODE = 'UNKNOWN_ERROR'

export function getApiErrorMessage(error: unknown) {
  const { code } = toApiError(error)
  const key = `errors.${code}`
  const { t, te } = i18n.global

  if (te(key)) return t(key)

  return t(`errors.${FALLBACK_CODE}`)
}
