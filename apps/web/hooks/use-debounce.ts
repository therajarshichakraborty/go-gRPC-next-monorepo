/*
 * Returns a value that only updates after it stops changing for the given delay.
 * Used to avoid sending a request on every keystroke in search inputs.
 */
"use client"

import { useEffect, useState } from "react"

export function useDebounce<TValue>(value: TValue, delay = 300): TValue {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(timer)
  }, [value, delay])

  return debounced
}
