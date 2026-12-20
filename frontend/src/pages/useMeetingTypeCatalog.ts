import { useEffect, useState } from 'react'
import { ApiClientError, getMeetingTypeCatalog } from '../api/client'
import type { MeetingType } from '../api/generated'

type CatalogState = {
  status: 'loading' | 'error' | 'ready'
  items: MeetingType[]
  message: string
}

const initialState: CatalogState = {
  status: 'loading',
  items: [],
  message: '',
}

export function useMeetingTypeCatalog() {
  const [attempt, setAttempt] = useState(0)
  const [catalog, setCatalog] = useState<CatalogState>(initialState)

  useEffect(() => {
    let active = true

    getMeetingTypeCatalog()
      .then((result) => {
        if (active) {
          setCatalog({ status: 'ready', items: result.items, message: '' })
        }
      })
      .catch((error: unknown) => {
        if (active) {
          const message =
            error instanceof ApiClientError
              ? error.message
              : 'Не удалось загрузить типы встреч'
          setCatalog({ status: 'error', items: [], message })
        }
      })

    return () => {
      active = false
    }
  }, [attempt])

  function reloadCatalog() {
    setCatalog(initialState)
    setAttempt((value) => value + 1)
  }

  return { catalog, reloadCatalog }
}
