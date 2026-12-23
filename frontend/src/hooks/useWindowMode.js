import { useEffect, useState } from "react";
import { getInitialWindowMode } from "../utils/windowMode";

export function useWindowMode() {
  const [windowMode] = useState(getInitialWindowMode);

  useEffect(() => {
    if (typeof document === "undefined") return;
    document.documentElement.setAttribute("data-window-mode", windowMode);
    document.body?.setAttribute("data-window-mode", windowMode);
  }, [windowMode]);

  return windowMode;
}
