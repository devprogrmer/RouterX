// Hosted-only. Run after service removal and all timed launches. Capture the
// application WebView itself, never the runner desktop or the profile directory.
import {execFile, spawn} from 'node:child_process'
import {mkdtemp, mkdir} from 'node:fs/promises'
import {resolve, join} from 'node:path'
import {createServer} from 'node:net'
import {once} from 'node:events'
import {promisify} from 'node:util'
import {chromium, expect} from '@playwright/test'

if (process.platform !== 'win32' || process.env.GITHUB_ACTIONS !== 'true' ||
    process.env.RUNNER_ENVIRONMENT !== 'github-hosted') throw Error('Hosted Windows only')

const profile = await mkdtemp(join(process.env.RUNNER_TEMP, 'rx-ux1-'))
const output = 'native-ux1'
await mkdir(output)
// WebView2 supports an explicit CDP port. Port zero and Chromium's
// DevToolsActivePort file are not a readiness contract for this host.
const host = '127.0.0.1'
const reservation = createServer()
reservation.listen({host, port: 0, exclusive: true})
await once(reservation, 'listening')
const {port} = reservation.address()
await new Promise((ok, fail) => reservation.close(e => e ? fail(e) : ok()))
const endpoint = 'http://' + host + ':' + port
const child = spawn(resolve('src-tauri/target/release/routerx.exe'), [], {
  stdio: 'ignore',
  env: {...process.env, WEBVIEW2_USER_DATA_FOLDER: profile,
    WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS:
      '--remote-debugging-address=' + host + ' --remote-debugging-port=' + port}
})
let browser
try {
  await once(child, 'spawn')
  // Releasing the reservation is not ownership proof. Check the actual Windows
  // listener, process relationship and fresh profile before making a CDP request.
  await promisify(execFile)('pwsh.exe', ['-NoProfile', '-NonInteractive', '-Command', `
    $ErrorActionPreference = 'Stop'
    $deadline = [Diagnostics.Stopwatch]::StartNew()
    do {
      $app = Get-Process -Id $env:RX_CAPTURE_PID -ErrorAction Stop
      $listeners = @(Get-NetTCPConnection -State Listen -LocalPort $env:RX_CAPTURE_PORT -ErrorAction SilentlyContinue)
      if ($listeners.Count) {
        if ($listeners.Count -ne 1 -or $listeners[0].LocalAddress -ne '127.0.0.1') { throw 'Unexpected listener' }
        $owner = $listeners[0].OwningProcess
        $web = Get-CimInstance Win32_Process -Filter "ProcessId=$owner"
        if ($web.Name -ne 'msedgewebview2.exe' -or $web.ParentProcessId -ne $app.Id) { throw 'Unexpected WebView2 owner' }
        $dir = [regex]::Match($web.CommandLine, '--user-data-dir=(?:"([^"]+)"|([^ ]+))')
        $path = $dir.Groups[1].Value + $dir.Groups[2].Value
        $profile = $env:RX_CAPTURE_PROFILE
        if (!$dir.Success -or $path -notin @($profile, (Join-Path $profile 'EBWebView')) -or
            !(Test-Path -LiteralPath $path -PathType Container)) { throw 'Unexpected WebView2 profile' }
        exit 0
      }
      Start-Sleep -Milliseconds 150
    } while ($deadline.Elapsed.TotalSeconds -lt 20)
    throw 'No isolated WebView2 listener before deadline'
  `], {windowsHide:true, timeout:30000, env:{...process.env,
    RX_CAPTURE_PID:String(child.pid), RX_CAPTURE_PORT:String(port), RX_CAPTURE_PROFILE:profile}})
  console.log('Verified WebView2 process, private profile and loopback listener')
  const local = /^https?:\/\/tauri\.localhost\/(index\.html)?$/
  await expect.poll(async () => {
    if (child.exitCode !== null) throw Error('Desktop exited during WebView2 initialization')
    const response = await fetch(endpoint + '/json/list', {redirect:'error', signal:AbortSignal.timeout(3000)})
    if (!response.ok) throw Error('Invalid WebView2 target response')
    const pages = (await response.json()).filter(t => t.type === 'page' && local.test(t.url))
    return pages.length
  }, {timeout:15000, message:'Expected one local Tauri page'}).toBe(1)
  browser = await chromium.connectOverCDP(endpoint, {timeout:10000})
  const pages = browser.contexts().flatMap(c => c.pages()).filter(p => local.test(p.url()))
  expect(pages).toHaveLength(1)
  const [page] = pages
  await page.waitForLoadState('domcontentloaded')
  const root = page.locator('html')
  await expect(root).toHaveAttribute('lang','fa')
  await expect(root).toHaveAttribute('data-theme','dark')
  await expect(page.locator('h2')).toHaveText('سرویس در دسترس نیست', {timeout:15000})
  const session = await page.context().newCDPSession(page)
  for (const [width,height,deviceScaleFactor] of [[750,580,1],[1440,900,1.5]]) {
    await session.send('Emulation.setDeviceMetricsOverride', {width,height,deviceScaleFactor,mobile:false})
    for (const [lang,theme] of [['fa','dark'],['fa','light'],['en','light'],['en','dark']]) {
      const fa = lang === 'fa'
      if (await root.getAttribute('lang') !== lang)
        await page.getByRole('button',{name:fa?'فارسی':'English', exact:true}).click()
      await expect(root).toHaveAttribute('lang',lang)
      await expect(root).toHaveAttribute('dir',fa?'rtl':'ltr')
      if (await root.getAttribute('data-theme') !== theme)
        await page.getByRole('button',{name:fa?'تغییر پوسته':'Switch theme', exact:true}).click()
      await expect(root).toHaveAttribute('data-theme',theme)
      await expect(page.locator('h2')).toHaveText(fa?'سرویس در دسترس نیست':'Service offline')
      await expect(page.getByRole('button',{name:fa?'اتصال بازی':'Boost game',exact:true})).toHaveCount(0)
      await page.evaluate(() => document.fonts.ready)
      expect(await page.evaluate(() => [innerWidth,innerHeight,devicePixelRatio])).toEqual([width,height,deviceScaleFactor])
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await expect(page).toHaveURL(local)
      await page.screenshot({path:join(output,`${width}-${lang}-${theme}.png`),scale:'device'})
    }
  }
} finally {
  try {
    if (browser) await browser.close()
  } finally {
    if (child.exitCode === null) child.kill()
  }
}
