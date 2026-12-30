const names = (() => {
  try {
    return new Intl.DisplayNames(undefined, { type: 'language' })
  } catch {
    return undefined
  }
})()

export const languageName = (code?: string) => (code ? (names?.of(code) ?? code) : '')
