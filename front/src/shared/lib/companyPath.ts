export function companyPath(companyId: string, ...segments: string[]) {
  return ['/companies', companyId, ...segments].join('/')
}
