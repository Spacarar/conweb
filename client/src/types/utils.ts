export interface CursorPagination {
  page: number
  perPage: number
  nextCursor: string | null
}

export type PreviousPageCursors = Record<number, string>
