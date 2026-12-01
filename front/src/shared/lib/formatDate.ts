const BRAZILIAN_DATE_FORMAT = new Intl.DateTimeFormat('pt-BR', {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
})

export function formatDate(value: string | null) {
  if (!value) return ''

  return BRAZILIAN_DATE_FORMAT.format(new Date(value))
}
