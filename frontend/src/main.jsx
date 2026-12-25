import React from 'react'
import {createRoot} from 'react-dom/client'
import './style.css'
import App from './App'
import { I18nProvider, setLanguage } from './i18n'
import { applyThemeSettings, getInitialThemeSettings } from './utils/theme'
import { installAutoHideScrollbars } from './utils/scrollbars'

// Apply the cached language before the first render so the UI does not flash
// the default catalogue before switching.
try {
    const cachedLanguage = window.localStorage.getItem('servicedeck.language')
    if (cachedLanguage === 'zh-CN' || cachedLanguage === 'en-US') {
        setLanguage(cachedLanguage)
    }
} catch (error) {
    // localStorage can be unavailable; the default language is a fine fallback.
}

applyThemeSettings(getInitialThemeSettings())
installAutoHideScrollbars()

const container = document.getElementById('root')

const root = createRoot(container)

root.render(
    <React.StrictMode>
        <I18nProvider>
            <App/>
        </I18nProvider>
    </React.StrictMode>
)
