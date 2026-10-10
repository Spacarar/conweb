// consider if there is a way to just define this once (in go?) then reuse it again in typescript

export interface ConwebRoot {
  hash: string
  rle: string
  period: number
  hits: number
  minSteps: number
  maxSteps: number
}

export interface ConwebSeed {
  hash: string
  rle: string
  rootHash: string
  stepsToRoot: number
}

export interface CursorPaginatedResponse<T> {
  result: T[]
  hasMore: boolean
  cursor: string | null | undefined
}
