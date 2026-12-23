import { useEffect, useRef } from "react";

// Runs callback on an interval while enabled. The latest callback is kept in a
// ref so that timer identity depends only on the delay and enabled flag.
export function useInterval(callback, delayMs, enabled = true) {
  const callbackRef = useRef(callback);

  useEffect(() => {
    callbackRef.current = callback;
  }, [callback]);

  useEffect(() => {
    if (!enabled || !delayMs || delayMs <= 0) return undefined;

    const timer = window.setInterval(() => callbackRef.current(), delayMs);
    return () => window.clearInterval(timer);
  }, [delayMs, enabled]);
}
