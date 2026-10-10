// I wonder if there is a better way to define string-like things but these all work with String()
type RawParamRecord = Record<string, string | number | boolean | Date | null | undefined>

// remove null | undefined query params and empty strings
export function queryParams(rawParams: RawParamRecord): URLSearchParams {
  const params = Object.entries(rawParams).reduce(
    (params, [key, value]) => {
      if (value != null && value != undefined && value != '') {
        params[key] = String(value)
      }
      return params
    },
    {} as Record<string, string>,
  )

  console.table(rawParams)
  console.table(params)
  console.log('\n')
  return new URLSearchParams(params)
}

export async function fetchJSON<T>(baseUrl: string, params?: RawParamRecord | URLSearchParams) {
  const url = params
    ? params instanceof URLSearchParams
      ? `${baseUrl}?${params}`
      : `${baseUrl}?${queryParams(params)}`
    : baseUrl
  const response = await fetch(url)
  return (await response.json()) as T
}
