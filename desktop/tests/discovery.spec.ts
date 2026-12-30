import {test,expect} from '@playwright/test'
test('RTL, keyboard, preferences and offline handling',async({page})=>{
  await page.goto('/')
  await expect(page.locator('html')).toHaveAttribute('dir','rtl')
  await expect(page.locator('h2')).toHaveText('وضعیت نامشخص')
  await page.evaluate(()=>document.fonts.ready)
  await page.screenshot({path:'screenshots/fa.png',fullPage:true})
  await page.getByText('English').click()
  await expect(page.locator('html')).toHaveAttribute('dir','ltr')
  await page.getByRole('switch').press('Space')
  await page.getByLabel('Switch theme').click()
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme','light')
  await expect(page.getByRole('switch')).not.toBeChecked()
  await page.setViewportSize({width:750,height:580})
  await expect(page.getByText('Inactive',{exact:true}).first()).toBeVisible()
  expect(await page.evaluate(()=>document.body.scrollWidth<=innerWidth)).toBe(true)
  await page.screenshot({path:'screenshots/en.png',fullPage:true})
})
test('signed route states and button intent with an isolated IPC fixture',async({page})=>{
 await page.addInitScript(()=>{
    let state='available'
    Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean,profile:number})=>{
      if(cmd==='discovery')return state
      if(cmd==='metrics')return [[0,42300,2200,25],[1,51800,-1,0]]
      if(cmd==='interface_ready')return
      if(cmd==='boost' && args){
        if(args.profile!==4)throw Error("wrong optimization mode")
        if(args.enable!==(state==='available'))throw Error("wrong action")
        state=args.enable?'dual':'available'
        return true
      }
      throw Error("unexpected command")
    }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 const selector=page.getByRole('combobox',{name:/Multipath mode/})
 await expect(selector).toHaveValue('0')
 await expect(selector.locator('option')).toHaveText(['Automatic · 35%','Low data · 0%','Lowest latency · 5%','Maximum stability · 35%','Competitive · 25%','Balanced · 15%'])
 await selector.selectOption('4')
 await page.getByRole('button',{name:'Boost game'}).click()
 await expect(page.getByRole('heading',{name:'Two paths online'})).toBeVisible()
 await expect(page.getByText('42.3 ms',{exact:true})).toBeVisible()
 await expect(page.getByText('0.25%',{exact:true})).toBeVisible()
 await page.screenshot({path:'screenshots/dual.png',fullPage:true})
 await expect(page.locator('.sessions')).toHaveAccessibleName('Sessions · Active routes 1 · Library selection 0')
 const compact=page.getByRole('button',{name:'Compact view'})
 await compact.click()
 await expect(compact).toHaveAttribute('aria-pressed','true')
 await expect(page.locator('.scene .pathMap')).toHaveCount(0)
 await expect(page.getByRole('button',{name:'Disconnect'})).toBeEnabled()
 await page.locator('.sessions').click()
 await expect(page.getByRole('dialog')).toContainText('Active routes 1')
 await page.keyboard.press('Escape')
 await expect(page.locator('.sessions')).toBeFocused()
 await compact.click()
 await expect(page.locator('.scene .pathMap')).toBeVisible()
 await page.getByRole('button',{name:'Disconnect'}).click()
 await expect(page.getByRole('heading',{name:'Ready to boost'})).toBeVisible()
 await expect(page.getByText('42.3 ms',{exact:true})).toHaveCount(0)
})

test('session report separates recovery gaps, computes percentiles and clears local history',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   let n=0
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery'){
       n++
       return n===11?'recovering':n<=21?'dual':'available'
     }
     if(cmd==='metrics')return [[0,(n>11?n-1:n)*1000,0,n],[1,40000,-1,0]]
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 await page.getByRole('button',{name:'Session reports'}).click()
 const content=page.locator('#reportContent')
 const first=content.locator('.path0')
 await expect(first.getByText('1 sample',{exact:true})).toBeVisible()
 await expect(first.getByText('—',{exact:true})).toBeVisible()
 for(let n=2;n<=22;n++){
   await page.clock.fastForward(5100)
   if(n===11)await expect(content.getByText(/Recovery observations 1/)).toBeVisible()
   else if(n===22)await expect(content.getByText(/Past connection/)).toBeVisible()
   else await expect(first.getByText((n>11?n-1:n)+' samples',{exact:true})).toBeVisible()
 }
 await expect(first.locator('circle')).toHaveCount(1)
 await expect(first.locator('dd')).toHaveText(['10.0 ms','19.0 ms','0.21%'])
 await expect(first.locator('svg rect')).toHaveCount(20)
 await expect(first.locator('svg rect').last()).toHaveAttribute('height','28')
 await expect(content.locator('.path1 svg rect').last()).toHaveAttribute('height','56')
 const timeline=page.getByRole('region',{name:'Route timeline'})
 await expect(timeline.getByText('State changes 2')).toBeVisible()
 await expect(timeline.getByRole('button',{name:'Next state'})).toBeDisabled()
 await timeline.getByRole('button',{name:'Previous state'}).click()
 await expect(timeline.getByText('Restoring paths')).toBeVisible()
 await expect(content.getByRole('slider')).toHaveValue('11')
 await timeline.getByRole('button',{name:'Previous state'}).click()
 await expect(content.getByRole('slider')).toHaveValue('1')
 await expect(timeline.getByRole('button',{name:'Previous state'})).toBeDisabled()
 await timeline.getByRole('button',{name:'Next state'}).click()
 await timeline.getByRole('button',{name:'Next state'}).click()
 await expect(content.getByRole('slider')).toHaveValue('12')
 await content.getByRole('button',{name:'Latest reading',exact:true}).click()
 await expect(page.getByRole('region',{name:'Relay measurements'})).toHaveCount(0)
 const compare=page.getByRole('region',{name:'Compare paths at one observation'})
 const slider=compare.getByRole('slider',{name:'Connection sample'})
 await expect(slider).toHaveValue('21')
 await expect(compare.getByText('20.0 ms',{exact:true})).toHaveCount(2)
 await slider.press('Home')
 await expect(slider).toHaveValue('1')
 await expect(compare.getByText('39.0 ms')).toBeVisible()
 await first.locator('svg circle').click()
 await expect(slider).toHaveValue('11')
 await expect(compare.getByText('No reading')).toHaveCount(2)
 await expect(compare.getByText('Recovering paths')).toBeVisible()
 await expect(compare.getByText('0.0 ms',{exact:true})).toHaveCount(0)
 await slider.press('ArrowRight')
 await expect(slider).toHaveValue('12')
 await expect(compare.getByText('29.0 ms')).toBeVisible()
 await page.screenshot({path:'screenshots/report.png',fullPage:true})
 await page.getByText('فارسی').click()
 await page.setViewportSize({width:750,height:580})
 await expect(page.getByText('گزارش اتصال‌ها')).toBeVisible()
 expect(await page.evaluate(()=>document.body.scrollWidth<=innerWidth)).toBe(true)
 await expect(page.getByRole('slider',{name:'نمونه اتصال'})).toHaveValue('12')
 await page.getByRole('button',{name:'آخرین نمونه',exact:true}).click()
 await expect(page.getByRole('slider')).toHaveValue('21')
 await page.screenshot({path:'screenshots/report-fa.png',fullPage:true})
 await page.getByText('پاک کردن گزارش‌ها').click()
 await expect(content).toHaveCount(0)
})

test('direct comparison is optional and separate from relay RTT',async({page})=>{
 await page.addInitScript(()=>{
   let state='available'
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean,compare:boolean})=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return state
     if(cmd==='metrics')return [[0,42300,2200,25]]
     if(cmd==='comparison')return [[0,20200,30200,-1,34000],10000]
     if(cmd==='boost' && args){
       if(args.enable&&!args.compare)return false
       state=args.enable?'ready':'available'
       return true
     }
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 const toggle=page.getByRole('checkbox',{name:/Compare with direct/})
 await expect(toggle).not.toBeChecked()
 await toggle.check()
 await page.getByRole('button',{name:'Boost game'}).click()
 await expect(page.getByText('Next match · Direct')).toBeVisible()
 for(const label of ['Relay RTT','42.3 ms','Direct game RTT','20.2 ms','Routed game RTT','30.2 ms','Session response','34.0 ms'])
   await expect(page.getByText(label,{exact:true}).first()).toBeVisible()
 await page.getByRole('button',{name:'Disconnect'}).click()
 await expect(page.getByText('Next match · Direct')).toHaveCount(0)
 await expect(toggle).not.toBeChecked()
})

test('an incomplete signed sample never becomes a Direct win',async({page})=>{
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',auto:'off'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'ready'
     if(cmd==='metrics')return [[0,42000,1200,18]]
     if(cmd==='comparison')return [[0,-1,32000,-1,40000],10000,[-1,2,1500,0,-1,-1]]
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 await expect(page.getByText('Next match · Insufficient evidence')).toBeVisible()
 await expect(page.getByText('Next match · Direct')).toHaveCount(0)
 await page.getByRole('button',{name:'Network',exact:true}).click()
 const panel=page.getByRole('dialog')
 await expect(panel.getByText('Incomplete comparison. No route recommendation.')).toBeVisible()
 await expect(panel.getByText('2 / 8',{exact:true})).toBeVisible()
 await expect(panel.getByText('1.5 ms',{exact:true})).toBeVisible()
 await expect(panel.getByText(/QUIC loss observed/)).toBeVisible()
})

test('matched lobby results keep consent, localized quality and loss recovery separate',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   let n=0
   Object.assign(localStorage,{language:'fa',auto:'on'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery'){n++;return 'ready'}
     if(cmd==='metrics')return [[0,22500,1000,n===1?100:0]]
     if(cmd==='comparison')return [[1,60000,24000,-1,25000],10000,[1100,0,500,0,-1,-1]]
     if(cmd==='account')return {state:'player',name:'demo',host:'player.example'}
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 await page.getByRole('button',{name:'شبکه',exact:true}).click()
 const panel=page.getByRole('dialog')
 await expect(page.locator('html')).toHaveAttribute('dir','rtl')
 await expect(panel.getByText(/اطمینان محدود/)).toBeVisible()
 await expect(panel.getByText('۰ / ۸',{exact:true})).toHaveCount(2)
 await expect(panel.getByText(/در مسیر رله افت بسته/)).toBeVisible()
 await page.clock.fastForward(5100)
 await expect(panel.getByText(/آمار تازهٔ رله/)).toBeVisible()
 await expect(panel.getByText(/در مسیر رله افت بسته/)).toHaveCount(0)
 await panel.getByRole('button',{name:'تماس با پشتیبانی'}).click()
 await expect(panel.getByRole('textbox')).toBeVisible()
})

test('a pinned recommendation expires before its separate relay reading',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   localStorage.auto='off'
   localStorage.language='en'
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'ready'
     if(cmd==='metrics')return [[0,42300,2200,25]]
     if(cmd==='comparison')return [[1,80200,30200,-1,34000],4000]
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 const choice=page.getByText('Next match · Current relay')
 await expect(choice).toBeVisible()
 await page.clock.fastForward(4100)
 await expect(choice).toHaveCount(0)
 await expect(page.getByText('Direct game RTT')).toHaveCount(0)
 await expect(page.getByText('42.3 ms',{exact:true}).first()).toBeVisible()
 await expect(page.getByRole('button',{name:'Disconnect'})).toBeEnabled()
})

test('a metrics outage does not report a path failure and pinned observations expire',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   let n=0
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return ++n<3?'dual':'single'
     if(cmd==='metrics')return n===2?null:n===1?[[0,12000,0,0],[1,20000,-1,0]]:[[1,20000,-1,0]]
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 await page.getByRole('button',{name:'Session reports'}).click()
 const content=page.locator('#reportContent')
 const timeline=page.getByRole('region',{name:'Route timeline'})
 const sample=content.getByRole('slider')
 await expect(timeline.getByText('Two paths online')).toBeVisible()
 await page.clock.fastForward(5100)
 await expect(timeline.getByText('Relay measurements unavailable.')).toBeVisible()
 await expect(page.getByText('No relay reading. Check again before changing paths.')).toBeVisible()
 await expect(timeline.getByText('State changes 0')).toBeVisible()
 await expect(content.getByText('No reading')).toHaveCount(2)
 await sample.press('Home')
 await page.clock.fastForward(5100)
 await expect(sample).toHaveValue('1')
 await timeline.getByRole('button',{name:'Next state'}).click()
 await expect(sample).toHaveValue('3')
 await expect(timeline.getByText('One path online')).toBeVisible()
 await expect(page.getByText('Fresh relay readings received.')).toBeVisible()
 await expect(content.getByText('No reading')).toHaveCount(1)
 await sample.press('Home')
 for(let n=4;n<=60;n++){
   await page.clock.fastForward(5100)
   await expect(sample).toHaveAttribute('max',String(n))
 }
 await expect(sample).toHaveValue('1')
 await page.clock.fastForward(5100)
 await expect(sample).toHaveValue('60')
 await expect(content.getByRole('button',{name:'Follow latest'})).toHaveAttribute('aria-pressed','true')
 await expect(content.locator('.path0')).toHaveCount(0)
 await expect(timeline.getByText('State changes 1')).toBeVisible()
 await page.clock.fastForward(5100)
 await expect(timeline.getByText('State changes 0')).toBeVisible()
 await expect(timeline.getByRole('button',{name:'Previous state'})).toBeDisabled()
})
test('manual status expires without hiding disconnect or inventing a route failure',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   let active=true
   let polls=0
   localStorage.auto='off'
   localStorage.language='en'
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean})=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery'){
       if(++polls===2)return new Promise(()=>{})
       return active?'dual':'available'
     }
     if(cmd==='metrics')return [[0,47300,0,20],[1,55200,0,0]]
     if(cmd==='boost'&&args?.enable===false){active=false;return true}
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 const button=(name:string)=>page.getByRole('button',{name,exact:true})
 await expect(page.getByRole('region',{name:'Relay measurements'}).getByText('47.3 ms',{exact:true})).toBeVisible()
 await expect(page.getByRole('region',{name:'Relay path explorer'}).getByText('47.3 ms RTT')).toBeVisible()
 await page.clock.fastForward(15100)
 await expect(page.getByRole('heading',{name:'Check status again'})).toBeVisible()
 await expect(page.getByRole('region',{name:'Relay measurements'})).toHaveCount(0)
 await expect(page.getByRole('region',{name:'Relay path explorer'})).toHaveCount(0)
 await expect(button('Disconnect')).toBeEnabled()
 await button('Check again').click()
 await page.clock.fastForward(4100)
 await expect(page.getByRole('heading',{name:'Status unavailable'})).toBeVisible()
 await expect(button('Disconnect')).toBeEnabled()
 await button('Session reports').click()
 await expect(page.getByText(/Last observed connection/)).toBeVisible()
 await button('Disconnect').click()
 await page.clock.fastForward(1500)
 await expect(button('Boost game')).toBeEnabled()
 await page.clock.fastForward(15100)
 await expect(button('Boost game')).toHaveCount(0)
 await button('فارسی').click()
 await expect(page.getByRole('heading',{name:'نیاز به بررسی دوباره'})).toBeVisible()
 await button('بررسی دوباره').click()
 await expect(button('اتصال بازی')).toBeEnabled()
})
test('relay explorer keeps the selected path distinct from service availability',async({page})=>{
 await page.clock.install()
 await page.addInitScript(()=>{
   let count=0
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return ++count===1?'dual':count===2?'single':'recovering'
     if(cmd==='metrics')return count===1?[[0,12000,0,10],[1,20000,-1,50]]:[[0,13000,1000,0]]
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 const map=page.getByRole('region',{name:'Relay path explorer'})
 await map.getByRole('button',{name:'Inspect Path B'}).press('Enter')
 await expect(map.getByText('QUIC · 0.50% loss')).toBeVisible()
 await page.getByText('فارسی').click()
 await page.setViewportSize({width:750,height:580})
 const rtl=page.getByRole('region',{name:'بررسی مسیر رله'})
 await expect(rtl.getByRole('button',{name:'بررسی مسیر B'})).toHaveAttribute('aria-pressed','true')
 await page.screenshot({path:'screenshots/relay-fa.png',fullPage:true,animations:'disabled'})
 await page.clock.fastForward(5100)
 await expect(rtl.getByText('بدون اندازه‌گیری')).toBeVisible()
 await expect(rtl.getByText('۲۰٫۰ ms RTT')).toHaveCount(0)
 await rtl.getByRole('button',{name:'بررسی مسیر A'}).click()
 await expect(rtl.getByText('۱۳٫۰ ms RTT')).toBeVisible()
 expect(await page.evaluate(()=>document.body.scrollWidth<=innerWidth)).toBe(true)
 await page.clock.fastForward(5100)
 await expect(rtl).toHaveCount(0)
 await expect(page.getByRole('button',{name:'قطع اتصال'})).toBeEnabled()
})
test('only the ready signal retries when the native window is temporarily unavailable', async({page})=>{
  await page.addInitScript(()=>{
    localStorage.auto='off'
    localStorage.language='en'
    const commands:string[]=[]
    Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
      commands.push(cmd)
      document.documentElement.dataset.commands=commands.join(',')
      if(cmd==='discovery')return 'idle'
      if(cmd==='interface_ready' && commands.filter(v=>v===cmd).length===3)return
      throw Error('native window unavailable')
    }}})
  })
  await page.goto('/')
  const expected='discovery,interface_ready,interface_ready,interface_ready'
  await expect(page.locator('html')).toHaveAttribute('data-commands',expected)
  await page.getByText('فارسی',{exact:true}).first().click()
  await expect(page.locator('html')).toHaveAttribute('dir','rtl')
  await expect(page.locator('html')).toHaveAttribute('data-commands',expected)
})
