import { useEffect, useRef, useState, type DependencyList } from "react"

import { errorMessage } from "@/lib/utils"

/**
 * Loads RPC data and refreshes whenever one of `deps` changes (for example on
 * every one-second tick event). Stale responses are ignored so fast date or
 * search changes never flash out-of-order data.
 */
export function useBackendData<T>(
  loader: () => Promise<T>,
  deps: DependencyList,
) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const sequence = useRef(0)

  useEffect(() => {
    const current = ++sequence.current
    let cancelled = false
    loader()
      .then((result) => {
        if (!cancelled && current === sequence.current) {
          setData(result)
          setError(null)
        }
      })
      .catch((err) => {
        if (!cancelled && current === sequence.current) {
          setError(errorMessage(err))
        }
      })
    return () => {
      cancelled = true
    }
    // `loader` is intentionally captured from the render that changed `deps`.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, reloadKey])

  return {
    data,
    error,
    reload: () => setReloadKey((key) => key + 1),
  }
}
