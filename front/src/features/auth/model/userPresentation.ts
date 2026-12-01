const WHITESPACE = /\s+/u

export function initialsFromName(name: string) {
  const words = name.trim().split(WHITESPACE).filter(Boolean)
  const [first] = words
  const last = words.at(-1)

  if (!(first && last)) return '?'

  if (words.length === 1) return first.charAt(0).toUpperCase()

  return `${first.charAt(0)}${last.charAt(0)}`.toUpperCase()
}
