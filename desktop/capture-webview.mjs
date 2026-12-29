// Hosted-only. Run after service removal and all timed launches. Capture the
// application WebView itself, never the runner desktop or the profile directory.
import {spawn} from 'node:child_process'
import {mkdtemp, readFile, mkdir} from 'node:fs/promises'
import {resolve, join} from 'node:path'
import {setTimeout as delay} from 'node:timers/promises'
import {chromium, expect} from '@playwright/test'

if (process.platform !== 'win32' || process.env.GITHUB_ACTIONS !== 'true' ||
    process.env.RUNNER_ENVIRONMENT !== 'github-hosted') throw Error('Hosted Windows only')

const profile = await mkdtemp(join(process.env.RUNNER_TEMP, 'rx-ux1-'))
const output = 'native-ux1'
await mkdir(output)
const child = spawn(resolve('src-tauri/target/release/routerx.exe'), [], {
  stdio: 'ignore',
  env: {...process.env, WEBVIEW2_USER_DATA_FOLDER: profile,
    WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS: '--remote-debugging-address=127.0.0.1 --remote-debugging-port=0'}
})
let browser
try {
  let port
  for (let attempt = 0; attempt < 150 && !port; attempt++) {
    if (child.exitCode !== null) throw Error('Desktop exited before capture')
    for (const dir of ['EBWebView', '']) {
      const file = join(profile, dir, 'DevToolsActivePort')
      try {
        const first = (await readFile(file, 'utf8')).split(/\r?\n/)[0]
        if (/^\d{1,5}$/.test(first)) { port = Number(first); break }
      } catch (e) { if (e.code !== 'ENOENT') throw e }
    }
    if (!port) await delay(100)
  }
  if (!port) throw Error('Missing isolated WebView2 endpoint')
  browser = await chromium.connectOverCDP('http://127.0.0.1:'+port, {timeout: 10000})
  const local = /^https?:\/\/tauri\.localhost\/(index\.html)?$/
  const find = () => browser.contexts().flatMap(c => c.pages()).find(p => local.test(p.url()))
  await expect.poll(() => !!find(), {timeout: 15000}).toBe(true)
  const page = find()
  const root = page.locator('html')
  const session = await page.context().newCDPSession(page)
  for (const [width,height,deviceScaleFactor] of [[750,580,1],[1440,900,1.5]]) {
    await session.send('Emulation.setDeviceMetricsOverride', {width,height,deviceScaleFactor,mobile:false})
    for (const [lang,theme] of [['fa','dark'],['fa','light'],['en','light'],['en','dark']]) {
      const fa = lang === 'fa'
      if (await root.getAttribute('lang') !== lang)
        await page.getByRole('button',{name:fa?'فارسی':'English', exact:true}).click()
      await expect(root).toHaveAttribute('dir',fa?'rtl':'ltr')
      if (await root.getAttribute('data-theme') !== theme)
        await page.getByRole('button',{name:fa?'تغییر پوسته':'Switch theme', exact:true}).click()
      await expect(root).toHaveAttribute('data-theme',theme)
      await expect(page.locator('h2')).toHaveText(fa?'سرویس در دسترس نیست':'Service offline')
      await page.evaluate(() => document.fonts.ready)
      expect(await page.evaluate(() => [innerWidth,innerHeight,devicePixelRatio])).toEqual([width,height,deviceScaleFactor])
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await expect(page).toHaveURL(local)
      await page.screenshot({path:join(output,`${width}-${lang}-${theme}.png`),scale:'device'})
    }
  }
} finally {
  if (browser) await browser.close()
  if (child.exitCode === null) child.kill()
}

