// Hosted-only. Run after service removal and all timed launches. Capture the
// application WebView itself, never the runner desktop or the profile directory.
import {execFile, spawn} from 'node:child_process'
import {createHash} from 'node:crypto'
import {readFile, mkdir, writeFile} from 'node:fs/promises'
import {join} from 'node:path'
import {once} from 'node:events'
import {promisify} from 'node:util'
import {chromium, expect} from '@playwright/test'

if (process.platform !== 'win32' || process.env.GITHUB_ACTIONS !== 'true' ||
    process.env.RUNNER_ENVIRONMENT !== 'github-hosted') throw Error('Hosted Windows only')

const staging = join(process.env.RUNNER_TEMP, 'rx-ux1-capture')
const {port, directory, revision} = JSON.parse(await readFile(join(staging, 'launch.json'), 'utf8'))
if (!Number.isInteger(port) || port < 1024 || port > 65535 ||
    !/^rx-ux1-[a-f0-9]{32}$/.test(directory) || revision !== process.env.GITHUB_SHA)
  throw Error('Invalid capture launch record')
const profile = join(process.env.LOCALAPPDATA, 'main', directory)
const output = 'native-ux1'
await mkdir(output)
await mkdir('native-frame')
const endpoint = 'http://127.0.0.1:' + port
async function capture(mode,width,height,deviceScaleFactor) {
  const child = spawn(join(staging, 'target', 'release', 'routerx.exe'), [mode], {stdio:'ignore'})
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
      $views = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe' AND ParentProcessId=$($app.Id)")
      $withPort = @($views | Where-Object { $_.CommandLine.Contains("--remote-debugging-port=$env:RX_CAPTURE_PORT") })
      throw "No isolated listener, child count=$($views.Count), with configured port=$($withPort.Count)"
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
    // WebView2 can publish its target before Playwright has attached the
    // main frame. Wait for that attachment, never launch or navigate a tab.
    const attached = () => browser.contexts().flatMap(c => c.pages()).filter(p => local.test(p.url()))
    await expect.poll(() => {
      if (!browser.isConnected() || child.exitCode !== null) throw Error('Capture host disconnected')
      const count = attached().length
      if (count > 1) throw Error('Ambiguous Tauri page after attachment')
      return count
    }, {timeout:15000, message:'Expected Playwright to attach to the local WebView2 page'}).toBe(1)
    const pages = attached()
    expect(pages).toHaveLength(1)
    const [page] = pages
    await page.waitForLoadState('domcontentloaded')
    const geometry = () => page.evaluate(() => [innerWidth, innerHeight, devicePixelRatio])
    await expect.poll(geometry, {timeout:15000, message:'Native WebView2 layout and DPR'})
      .toEqual([width, height, deviceScaleFactor])
    console.log('Native rendering', await geometry())
    const root = page.locator('html')
    await expect(root).toHaveAttribute('lang','fa')
    await expect(root).toHaveAttribute('data-theme','dark')
    await expect(page.locator('h2')).toHaveText('سرویس در دسترس نیست', {timeout:15000})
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
      if (theme === 'dark') {
        // Measure the actual WebView2 computed style, including after the timer.
        const colors = () => root.evaluate(el => getComputedStyle(el).scrollbarColor)
        await page.mouse.move(110,150)
        await page.mouse.move(160,150)
        await expect(root).toHaveAttribute('data-scrolling','')
        const active = await colors()
        const clientWidth = await root.evaluate(el => el.clientWidth)
        await expect(root).not.toHaveAttribute('data-scrolling','')
        const idle = await colors()
        expect(idle).toBe('rgba(0, 0, 0, 0) rgba(0, 0, 0, 0)')
        expect(active).not.toBe(idle)
        expect(await root.evaluate(el => el.clientWidth)).toBe(clientWidth)
        console.log('Native scrollbar revealed and hidden without reflow',lang,width)
      }
      await page.mouse.move(1,1)
      const png = await page.screenshot({animations:'disabled',path:join(output,`${width}-${lang}-${theme}.png`),scale:'device'})
      expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([width*deviceScaleFactor,height*deviceScaleFactor])
      const nav = page.getByRole('navigation')
      const visit = async name => nav.getByRole('button',{name,exact:true}).click()
      const shot = async state => {
        await expect(page).toHaveURL(local)
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
        await page.mouse.move(1,1)
        const view = await page.screenshot({path:join('native-frame',`${width}-${lang}-${theme}-${state}.png`),animations:'disabled',scale:'device'})
        expect([view.readUInt32BE(16),view.readUInt32BE(20)]).toEqual([width*deviceScaleFactor,height*deviceScaleFactor])
        console.log('Frame view',width,lang,theme,state)
      }
      await visit(fa?'کتابخانه':'Library')
      await expect(page.getByRole('heading',{name:fa?'کتابخانه':'Library',exact:true})).toBeVisible()
      const first=page.locator('.directory .tile').first()
      await expect(first).toBeVisible()
      await expect.poll(()=>page.evaluate(()=>document.documentElement.scrollHeight<=innerHeight+1)).toBe(true)
      await shot('library')
      await page.locator('.filters button').click()
      await shot('list')
      await page.locator('.filters button').click()
      await first.click()
      await expect(page.getByRole('dialog')).toBeVisible()
      await shot('details')
      await page.keyboard.press('Escape')
      await expect(first).toBeFocused()
      await page.locator('.selection .primary').click()
      await shot('sessions')
      await page.keyboard.press('Escape')
      await visit(fa?'خانه':'Home')
      await visit(fa?'شبکه':'Network')
      await expect(page.getByRole('heading',{name:fa?'شبکه':'Network',exact:true})).toBeVisible()
      await shot('network')
      await page.getByRole('dialog').getByRole('button',{name:fa?'راهنمای اتصال':'Connection help',exact:true}).click()
      await shot('recovery')
      await page.keyboard.press('Escape')
      await expect(page.getByRole('dialog')).toHaveCount(0)
      for (const [state,name] of [['multipath',fa?'چندمسیری':'Multipath'],['menu',fa?'منو':'Menu']]) {
        await visit(name)
        await expect(page.getByRole('dialog',{name,exact:true})).toBeVisible()
        await shot(state)
        if (state==='menu') {
          const settings=fa?'تنظیمات':'Settings'
          await page.getByRole('dialog').getByRole('button',{name:settings,exact:true}).click()
          await expect(page.getByRole('dialog',{name:settings,exact:true})).toBeVisible()
          await shot('settings')
        }
        await page.keyboard.press('Escape')
        await expect(page.getByRole('dialog')).toHaveCount(0)
        await expect(nav.getByRole('button',{name,exact:true})).toBeFocused()
      }
      await page.getByRole('button',{name:fa?'شروع کار':'Getting started',exact:true}).click()
      await expect(page.getByRole('dialog')).toBeVisible()
      await shot('guide')
      await page.keyboard.press('Escape')
      await page.locator('.sceneTop button').first().click()
      await shot('account')
      await page.keyboard.press('Escape')
      await expect(page.getByRole('dialog')).toHaveCount(0)
    }
    if(mode==='--large'){
      // Disposable swatches cut from this host's own paper, never uploaded
      // private images. Use real WebView file inputs, storage and native IPC.
      const folder=join(staging,'games')
      await mkdir(join(folder,'sample','Windows'),{recursive:true})
      const media=[]
      for(const [i,slot] of ['portrait','logo','background','screen-03'].entries()){
        const bytes=await page.screenshot({clip:{x:0,y:0,width:40+i,height:32},scale:'css'})
        const key='sample/Windows/'+slot+'.png'
        await writeFile(join(folder,key),bytes)
        media.push({key,slot,hash:createHash('sha256').update(bytes).digest('hex')})
      }
      const index=join(staging,'offline.json')
      const rows=Array.from({length:3024},(_,i)=>({id:'s'+i,Windows:i<2967,Android:i>2852,cat:i%10,name:'Offline fixture '+i,alias:[]}))
      rows[0].media=media
      await writeFile(index,JSON.stringify(rows))
      await page.keyboard.press('Control+k')
      const shelf=page.locator('.directory')
      await shelf.locator('summary').click()
      const inputs=shelf.locator('input[type=file]')
      await inputs.first().setInputFiles(index)
      await expect(shelf.locator('li').first()).toHaveAttribute('aria-setsize','2967')
      await inputs.last().setInputFiles(folder)
      await expect(shelf.locator('.imports')).toContainText('4 images added')
      await inputs.last().setInputFiles(folder)
      await expect(shelf.locator('.imports')).toContainText('0 images added')
      await shelf.locator('summary').click()
      await shelf.locator('.filters select').nth(1).selectOption('illustrated')
      await expect(shelf.locator('li')).toHaveCount(1)
      await shelf.locator('.tile').click()
      await page.getByRole('button',{name:'Next image'}).click()
      await expect(shelf.locator('.gallery img')).toHaveJSProperty('naturalWidth',41)
      await page.getByRole('button',{name:'Show on Home'}).click()
      await expect(page.locator('.identity img')).toHaveJSProperty('naturalWidth',41)
      await expect(page.locator('.backdrop')).toHaveJSProperty('naturalWidth',42)
      await page.reload({waitUntil:'domcontentloaded'})
      await expect(page.locator('.backdrop')).toHaveJSProperty('naturalWidth',42)
      await expect(page.locator('h2')).toHaveText('Service offline')
      await expect(page.locator('.command .routeActions button')).toHaveText('Check again')
      await page.keyboard.press('Control+k')
      await shelf.locator('summary').click()
      delete rows[0].media
      await writeFile(index,JSON.stringify(rows))
      await inputs.first().setInputFiles(index)
      await expect(shelf.locator('.imports')).toContainText('Windows catalog updated')
      await expect(shelf.locator('li')).toHaveCount(0)
      await page.getByRole('navigation').getByRole('button',{name:'Home',exact:true}).click()
      await expect(page.locator('.scene img')).toHaveCount(0)
      console.log('Offline WebView2 folder, gallery, cache reuse, reload and withdrawal passed')
    }
    // The next process reuses only this job's private profile. Restore the
    // default via the application so each launch checks the same initial state.
    await page.getByRole('button',{name:'فارسی',exact:true}).click()
    await expect(root).toHaveAttribute('lang','fa')
  } finally {
    try {
      if (browser) await browser.close()
    } finally {
      if (child.exitCode === null && child.signalCode === null) {
        const stopped = once(child, 'exit')
        child.kill()
        await stopped
      }
    }
  }
}

await capture('--compact',750,580,1)
await promisify(execFile)('pwsh.exe', ['-NoProfile','-NonInteractive','-Command', `
  $deadline = [Diagnostics.Stopwatch]::StartNew()
  while (Get-NetTCPConnection -State Listen -LocalPort $env:RX_CAPTURE_PORT -ErrorAction SilentlyContinue) {
    if ($deadline.Elapsed.TotalSeconds -gt 15) { throw 'Previous WebView2 listener still open' }
    Start-Sleep -Milliseconds 150
  }
`], {windowsHide:true, timeout:20000, env:{...process.env,RX_CAPTURE_PORT:String(port)}})
await capture('--large',1440,900,1.5)
