import {test, expect} from '@playwright/test'

test('a seat needs explicit game consent and denied access never reconnects automatically',async({page})=>{
 await page.setViewportSize({width:750,height:580})
 await page.addInitScript(()=>{
   const active='b'.repeat(64)
   let count=0
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean; game:string})=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return {status:'available',stamp:'24',active,booking:count?'denied':'offer'}
     if(cmd==='installed_games')return {expires:Math.floor(Date.now()/1000)+90,games:[{game:'arena',version:'1.0',regions:'eu',id:active}]}
     if(cmd==='boost' && args?.enable && args.game===active){
       document.documentElement.dataset.bookings=String(++count)
       return true
     }
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 await expect(page.getByRole('button',{name:'رزرو و اتصال'})).toBeDisabled()
 await page.getByRole('button',{name:'arena 1.0 eu'}).click()
 await expect(page.locator('html')).not.toHaveAttribute('data-bookings',/.+/)
 await expect(page.getByRole('button',{name:'رزرو و اتصال'})).toBeEnabled()
 expect(await page.evaluate(()=>document.body.scrollWidth<=innerWidth)).toBe(true)
 await page.screenshot({path:'screenshots/booking-fa.png',fullPage:true})
 await page.getByText('English',{exact:true}).click()
 await page.getByRole('button',{name:'Book and boost'}).click()
 await expect(page.getByText(/Access denied/)).toBeVisible()
 await expect(page.locator('html')).toHaveAttribute('data-bookings','1')
 await expect(page.getByRole('button',{name:'Disconnect'})).toHaveCount(0)
 await page.screenshot({path:'screenshots/booking-denied-en.png',fullPage:true})
})

test('only the current signed build can be boosted, refresh and withdrawal clear selection',async({page})=>{
 await page.clock.install()
 await page.setViewportSize({width:750,height:580})
 await page.addInitScript(()=>{
   localStorage.auto='off'
   let reads=0
   const active='a'.repeat(64)
   const other='b'.repeat(64)
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean; game:string})=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return {status:'available',stamp:'9',active}
     if(cmd==='installed_games'){
       reads++
       const expires=Math.floor(Date.now()/1000)+60
       if(reads===3)return {expires,games:[]}
       if(reads===4)return null
       return {expires,games:[
         {game:'arena',version:'1.0',regions:'eu,me',id:active,search:'Arena بازی‌کوچک Battle Zone'},
         {game:'arena',version:'1.1',regions:'oce',id:other}
       ]}
     }
     if(cmd==='boost' && args?.enable){
       document.documentElement.dataset.requested=args.game
       return false
     }
     throw Error('unexpected command')
   }}})
 })
 await page.goto('/')
 const game=page.getByRole('button',{name:'arena 1.0 eu,me'})
 await expect(page.getByRole('region',{name:'بازی‌های نصب‌شده'})).toBeVisible()
 const filter=page.getByRole('searchbox',{name:'جست‌وجوی بازی، نسخه یا منطقه'})
 for(const query of ['بازي كوچك','BATTLE-ZONE']){
   await filter.fill(query)
   await expect(game).toBeVisible()
   await expect(page.getByRole('button',{name:'arena 1.1 oce'})).toHaveCount(0)
 }
 await filter.fill(' OCE ')
 await expect(game).toHaveCount(0)
 await expect(page.getByRole('button',{name:'arena 1.1 oce'})).toBeVisible()
 await filter.fill('missing')
 await expect(page.getByText('نتیجه‌ای پیدا نشد.')).toBeVisible()
 await filter.fill('۱.۰')
 await expect(game).toBeVisible()
 await expect(page.getByRole('button',{name:'اتصال بازی'})).toBeDisabled()
 await game.focus()
 await page.keyboard.press('Enter')
 await expect(game).toHaveAttribute('aria-pressed','true')
 await expect(page.getByRole('button',{name:'اتصال بازی'})).toBeEnabled()
 expect(await page.evaluate(()=>document.body.scrollWidth<=innerWidth)).toBe(true)
 await page.screenshot({path:'screenshots/library-fa.png',fullPage:true})
 await filter.clear()
 await expect(game).toHaveAttribute('aria-pressed','false')
 await expect(page.getByRole('button',{name:'اتصال بازی'})).toBeDisabled()
 await page.getByText('English',{exact:true}).click()
 const boost=page.getByRole('button',{name:'Boost game'})
 await page.getByRole('button',{name:'arena 1.1 oce'}).click()
 await expect(boost).toBeDisabled()
 await expect(page.locator('html')).not.toHaveAttribute('data-requested',/.+/)
 const refresh=page.getByRole('button',{name:'Refresh games'})
 await refresh.click()
 await expect(game).toHaveAttribute('aria-pressed','false')
 await game.click()
 await expect(boost).toBeEnabled()
 await page.screenshot({path:'screenshots/library-en.png',fullPage:true})
 await boost.click()
 await expect(page.locator('html')).toHaveAttribute('data-requested','a'.repeat(64))
 await expect(page.getByText('No approved builds found.')).toBeVisible()
 await expect(game).toHaveCount(0)
 await expect(boost).toBeDisabled()
 await refresh.click()
 await expect(page.getByText(/Game library unavailable/)).toBeVisible()
 await refresh.click()
 await game.click()
 await page.clock.fastForward(61000)
 await expect(game).toHaveCount(0)
 await expect(page.getByText(/Game library unavailable/)).toBeVisible()
})
