import {test,expect} from '@playwright/test'
import {mkdir,writeFile} from 'node:fs/promises'

test('an unconfirmed request never lights a live route',async({page})=>{
 await page.emulateMedia({reducedMotion:'reduce'})
 await page.addInitScript(()=>{
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='discovery')return 'available'
     if(cmd==='boost')return new Promise<boolean>(resolve=>window.addEventListener('deny-test',()=>resolve(false),{once:true}))
     if(cmd==='interface_ready')return
     throw Error('unexpected operation')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 await page.getByRole('button',{name:'Boost game'}).click()
 await expect(page.getByRole('heading',{name:'Connection requested'})).toBeVisible()
 await expect(page.locator('.scene .pathMap,.signal.live')).toHaveCount(0)
 expect(await page.locator('.phaseTrace').evaluate(el=>el.getAnimations({subtree:true}).length)).toBe(0)
 await page.evaluate(()=>window.dispatchEvent(new Event('deny-test')))
 await expect(page.locator('.routePhase')).toHaveAttribute('data-phase','failed')
 await expect(page.getByRole('button',{name:'Boost game'})).toBeEnabled()
})

test('paired Frame inspection study on identical fixture data',async({page})=>{
 test.setTimeout(60000)
 await page.addInitScript(()=>{
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='discovery')return 'dual'
     if(cmd==='metrics')return [[0,11500,1200,0],[1,21500,3300,25]]
     if(cmd==='interface_ready')return
     throw Error('inspection must not invoke routing')
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 const map=page.locator('.scene .pathMap')
 await expect(map).toBeVisible()
 await page.evaluate(()=>document.fonts.ready)
 await mkdir('route-review',{recursive:true})
 // Only this test projects the measured topology in perspective. No WebGL,
 // geographic inference, additional data source or product feature flag.
 await page.addStyleTag({content:`
 .pathMap[data-study=static] *{animation:none!important;transition:none!important}
 .pathMap[data-study=depth] .mapNetwork{transform:perspective(580px) rotateX(22deg) rotateY(-16deg);transform-style:preserve-3d}
 .pathMap[data-study=depth] .relayList button{transform:translateZ(12px);box-shadow:0 8px 20px #0007}
 .pathMap[data-study=depth] .localPc{transform:translateZ(24px)}
 `})
 const samples:Record<string,number[]>={static:[],flat:[],depth:[]}
 for(const mode of ['static','flat','depth','depth','flat','static']){
   await map.evaluate((el,m)=>el.setAttribute('data-study',m),mode)
   const times=await map.evaluate(async el=>{
     const buttons=el.querySelectorAll('button')
     const next=()=>new Promise<number>(resolve=>requestAnimationFrame(resolve))
     const deltas:number[]=[]
     let then=await next()
     for(let i=0;i<52;i++){
       if(i%13===0)buttons[(i/13)%2].click()
       const now=await next()
       if(i>=4)deltas.push(now-then)
       then=now
     }
     return deltas
   })
   await expect(map.getByRole('button',{name:'Inspect Path B'})).toHaveAttribute('aria-pressed','true')
   await expect(map.getByText('Δ 3.3 ms')).toBeVisible()
   await expect(map.getByText('QUIC · 0.25% loss')).toBeVisible()
   if(!samples[mode].length)await map.screenshot({path:'route-review/'+mode+'.png',animations:'disabled'})
   samples[mode].push(...times)
 }
 for(const [mode,values] of Object.entries(samples)){
   expect(values).toHaveLength(96)
   const ordered=[...values].sort((a,b)=>a-b)
   console.log('Frame rAF ms',mode,'median',ordered[47],'p95',ordered[91],'over33',values.filter(n=>n>33).length)
 }
 await writeFile('route-review/intervals.json',JSON.stringify(samples))
 await map.evaluate(el=>el.removeAttribute('data-study'))
 await page.waitForTimeout(500)
 expect(await map.evaluate(el=>el.getAnimations({subtree:true}).length)).toBe(0)
})
