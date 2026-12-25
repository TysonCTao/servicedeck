import { createContext, useContext, useEffect, useMemo, useState } from "react";
import zhCN from "./zh-CN";
import enUS from "./en-US";

// Language handling lives outside React so plain utility modules can call t()
// without a hook. Components subscribe through I18nProvider/useT so a language
// switch re-renders the whole tree.
const CATALOGS = { "zh-CN": zhCN, "en-US": enUS };
export const DEFAULT_LANGUAGE = "zh-CN";

let activeLanguage = DEFAULT_LANGUAGE;
let activeCatalog = CATALOGS[DEFAULT_LANGUAGE];
const listeners = new Set();

export function getLanguage() {
  return activeLanguage;
}

export function setLanguage(language) {
  if (!CATALOGS[language] || language === activeLanguage) return;
  activeLanguage = language;
  activeCatalog = CATALOGS[language];
  if (typeof document !== "undefined") {
    document.documentElement.lang = language;
  }
  listeners.forEach((listener) => listener(language));
}

function interpolate(template, vars) {
  if (!vars) return template;
  return template.replace(/\{\{(\w+)\}\}/g, (match, name) => {
    const value = vars[name];
    return value === undefined || value === null ? match : String(value);
  });
}

// t renders a catalog entry. A missing key returns the key itself so the gap is
// visible in the UI instead of rendering nothing.
export function t(key, vars) {
  const template = activeCatalog[key];
  if (template === undefined) {
    if (import.meta.env && import.meta.env.DEV) {
      console.warn(`[i18n] missing key: ${key}`);
    }
    return key;
  }
  return interpolate(template, vars);
}

const I18nContext = createContext({ language: activeLanguage, t });

export function I18nProvider({ children }) {
  const [language, setActiveLanguage] = useState(activeLanguage);

  useEffect(() => {
    const listener = (next) => setActiveLanguage(next);
    listeners.add(listener);
    return () => listeners.delete(listener);
  }, []);

  const value = useMemo(() => ({ language, t }), [language]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useT() {
  return useContext(I18nContext);
}
