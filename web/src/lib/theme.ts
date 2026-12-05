export type Theme = 'light' | 'dark'

const STORAGE_KEY = 'theme'

export function getStoredTheme(): Theme {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'dark' || saved === 'light') {
    return saved
  }
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

/**
 * 切换 shadcn 主题（.dark class）。
 */
export function applyTheme(theme: Theme) {
  const isDark = theme === 'dark'
  const root = document.documentElement

  root.classList.toggle('dark', isDark)
  document.body.classList.toggle('dark', isDark)
}

export function setTheme(theme: Theme) {
  localStorage.setItem(STORAGE_KEY, theme)
  applyTheme(theme)
}

export function initTheme() {
  applyTheme(getStoredTheme())
}
