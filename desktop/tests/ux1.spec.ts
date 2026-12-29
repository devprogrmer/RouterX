import {expect, test} from '@playwright/test'

// Render the shipped frontend. These deterministic IPC replies exercise presentation
// and consent boundaries only. No booking or transport is available in this fixture.
for (const language of ['fa', 'en'] as const) {
  for (const theme of ['dark', 'light'] as const) {
    test(`UX1 ${language} ${theme} · keyboard, unsupported build and recovery`, async ({page}) => {
      const fa = language === 'fa'
      await page.setViewportSize({width: 750, height: 580})
      await page.emulateMedia({reducedMotion: 'reduce'})
      await page.addInitScript(({language, theme}) => {
        Object.assign(localStorage, {language, theme, auto: 'off'})
        let reads = 0
        const active = 'a'.repeat(64)
        Object.defineProperty(window, '__TAURI_INTERNALS__', {value: {
          invoke: async (cmd: string) => {
            if (cmd === 'interface_ready') return
            if (cmd === 'discovery') return {status: 'available', stamp: '9', active}
            if (cmd === 'installed_games') {
              if (++reads === 2) return null
              return {expires: Math.floor(Date.now()/1000)+90, games: [
                {game: 'arena', version: '1.0', regions: 'eu', id: active},
                {game: 'arena', version: '2.0', regions: 'me', id: 'b'.repeat(64)}
              ]}
            }
            document.documentElement.dataset.unexpected = cmd
            throw Error(cmd)
          }
        }})
      }, {language, theme})
      await page.goto('/')
      const root = page.locator('html')
      await expect(root).toHaveAttribute('lang', language)
      await expect(root).toHaveAttribute('dir', fa ? 'rtl' : 'ltr')
      await expect(root).toHaveAttribute('data-theme', theme)
      await expect(root).toHaveCSS('color-scheme', theme)
      const button = (name: string) => page.getByRole('button', {name, exact: true})
      const boost = button(fa ? 'اتصال بازی' : 'Boost game')
      const refresh = button(fa ? 'به‌روزرسانی فهرست' : 'Refresh games')
      const current = button('arena 1.0 eu')
      const other = button('arena 2.0 me')
      const capture = async (state: string) => {
        await page.evaluate(() => document.fonts.ready)
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
        await page.screenshot({path: `screenshots/ux1-${language}-${theme}-${state}.png`, fullPage: true})
      }
      const headline = page.locator('h2')
      await expect(current).toBeVisible()
      await expect(headline).toHaveText(fa ? 'یک بازی انتخاب کنید' : 'Choose a game')
      await expect(boost).toBeDisabled()
      await page.getByRole('searchbox').press('Tab')
      await expect(current).toBeFocused()
      await expect(current).toHaveCSS('outline-style', 'solid')
      await page.keyboard.press('Space')
      await expect(current).toHaveAttribute('aria-pressed', 'true')
      await expect(boost).toBeEnabled()
      await expect(headline).toHaveText(fa ? 'آماده اتصال' : 'Ready to boost')
      await capture('selected')
      await page.keyboard.press('Tab')
      await expect(other).toBeFocused()
      await page.keyboard.press('Enter')
      await expect(other).toHaveAttribute('aria-pressed', 'true')
      await expect(current).toHaveAttribute('aria-pressed', 'false')
      await expect(boost).toBeDisabled()
      await expect(headline).toHaveText(fa ? 'نسخهٔ بازی متفاوت است' : 'Build mismatch')
      await capture('mismatch')
      await refresh.click()
      await expect(page.getByRole('status').filter({hasText: fa ? 'در دسترس نیست' : 'Game library unavailable'})).toBeVisible()
      await expect(other).toHaveCount(0)
      await expect(boost).toBeDisabled()
      await expect(headline).toHaveText(fa ? 'فهرست در دسترس نیست' : 'Library unavailable')
      await capture('unavailable')
      await refresh.click()
      await expect(current).toHaveAttribute('aria-pressed', 'false')
      await expect(boost).toBeDisabled()
      await expect(headline).toHaveText(fa ? 'یک بازی انتخاب کنید' : 'Choose a game')
      await expect(root).not.toHaveAttribute('data-unexpected', /.+/)
    })
  }
}
