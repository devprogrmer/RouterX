import {mkdir,writeFile} from 'node:fs/promises'
import {join} from 'node:path'
import {createHash} from 'node:crypto'
import {test, expect} from '@playwright/test'

test('Signed regional choice sends only the menu epoch and selected slot',async({page})=>{
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',theme:'dark',auto:'off'})
   const active='a'.repeat(64),end=Math.floor(Date.now()/1000)+90
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args:unknown)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return {status:'available',stamp:'1',active,booking:'offer',regional:true,
       offers:['version-one',[[0,'eu','alpha',end],[2,'me','beta',end],[3,'eu','expired',1]]]}
     if(cmd==='installed_games')return {expires:end,games:[{game:'arena',version:'1.0',regions:'eu,me',id:active}]}
     if(cmd==='boost'){document.documentElement.dataset.request=JSON.stringify(args);return true}
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 const button=(name:string)=>page.getByRole('button',{name,exact:true})
 await button('arena 1.0 eu,me').click()
 await expect(button('eu expired')).toHaveCount(0)
 await expect(page.getByText(/Suggested region/)).toContainText('eu · first available')
 await button('me beta').click()
 await expect(button('me beta')).toHaveAttribute('aria-pressed','true')
 await button('Book and boost').click()
 await expect(page.locator('html')).toHaveAttribute('data-request',/version-one/)
 expect(JSON.parse((await page.locator('html').getAttribute('data-request'))!)).toEqual({
   enable:true,profile:0,compare:false,game:'a'.repeat(64),epoch:'version-one',slot:2
 })
})

// The fixture exercises the shipped React build. Native offline captures are
// collected separately by capture-webview.mjs without any IPC replacement.
for(const lang of ['fa','en'])for(const theme of ['dark','light']){
 test(`Frame navigation, keyboard, filters and revoked selection · ${lang} ${theme}`,async({page})=>{
   const fa=lang==='fa'
   const t=(en:string,ir:string)=>fa?ir:en
   await page.setViewportSize({width:1440,height:900})
   await page.emulateMedia({reducedMotion:'reduce'})
   await page.addInitScript(({lang,theme})=>{
     Object.assign(localStorage,{language:lang,theme,auto:'off'})
     let reads=0
     const active='a'.repeat(64)
     Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
       if(cmd==='interface_ready')return
       if(cmd==='discovery')return {status:'available',stamp:'1',active}
       if(cmd==='installed_games')return ++reads===1?{expires:Math.floor(Date.now()/1000)+90,games:[
         {game:'arena',version:'1.0',regions:'eu',id:active},
         {game:'arena',version:'2.0',regions:'me',id:'b'.repeat(64)}
       ]}:null
       document.documentElement.dataset.unexpected=cmd
       throw Error(cmd)
     }}})
   },{lang,theme})
   await page.goto('/')
   const button=(name:string)=>page.getByRole('button',{name,exact:true})
   const game=button('arena 1.0 eu')
   const boost=button(t('Boost game','اتصال بازی'))
   await expect(game).toBeVisible()
   await page.keyboard.press('Control+k')
   const search=page.getByRole('searchbox')
   await expect(search).toBeFocused()
   await expect(search).toHaveAttribute('dir',fa?'rtl':'ltr')
   for(const width of [750,1440]){
     await page.setViewportSize({width,height:900})
     const input=await search.boundingBox()
     const count=await page.locator('.shelfSearch small').boundingBox()
     expect(input&&count&&(fa?count.x+count.width<=input.x:input.x+input.width<=count.x)).toBe(true)
   }
   await expect(page.getByRole('navigation').getByRole('button',{name:t('Library','کتابخانه')})).toHaveAttribute('aria-current','page')
   await page.keyboard.press('Tab')
   await expect(game).toBeFocused()
   await page.keyboard.press('Tab')
   await expect(button('arena 2.0 me')).toBeFocused()
   await page.keyboard.press('Tab')
   const favorite=button(t('Favorite','علاقه‌مندی')+' arena 1.0')
   await expect(favorite).toBeFocused()
   await page.keyboard.press('Space')
   await expect(favorite).toHaveAttribute('aria-pressed','true')
   await expect(page.locator('.shelfSearch small')).toHaveText(t('2 builds','۲ نسخه'))
   await button(t('Favorites','علاقه‌مندی‌ها')).click()
   await expect(page.locator('.shelfSearch small')).toHaveText(t('1 build','۱ نسخه'))
   await expect(button('arena 2.0 me')).toHaveCount(0)
   await expect(boost).toBeDisabled()
   await game.click()
   await expect(boost).toBeEnabled()
   await page.evaluate(()=>document.fonts.ready)
   await page.screenshot({path:`frame-edge/${lang}-${theme}-library.png`,fullPage:true})
   await page.locator('.moreTitles>summary').click()
   await page.locator('.directory .tile').first().click()
   await button(t('Add to selection','افزودن به انتخاب‌ها')).click()
   await expect(game).toHaveAttribute('aria-pressed','true')
   await expect(boost).toBeEnabled()
   await page.locator('.moreTitles>summary').click()
   await button(t('List view','نمای فهرست')).click()
   await button(t('Pin','سنجاق')+' arena 1.0').click()
   await button(t('Pinned','سنجاق‌شده‌ها')).click()
   await expect(game).toHaveAttribute('aria-pressed','true')
   await button(t('Menu','منو')).click()
   await page.getByRole('dialog').getByRole('button',{name:t('Settings','تنظیمات')}).click()
   await expect(page.getByRole('dialog',{name:t('Settings','تنظیمات')})).toBeVisible()
   await page.keyboard.press('Escape')
   await expect(button(t('Menu','منو'))).toBeFocused()
   await button(t('Refresh games','به‌روزرسانی فهرست')).click()
   await expect(game).toHaveCount(0)
   await expect(boost).toBeDisabled()
   await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
   await expect(page.locator('html')).toHaveAttribute('dir',fa?'rtl':'ltr')
   await expect(page.locator('html')).toHaveAttribute('data-theme',theme)
   const nav=page.locator('.mast nav button')
   await expect(nav).toHaveCount(5)
   const palette=await page.evaluate(()=>{
     const style=getComputedStyle(document.documentElement)
     function luminance(token:string){
       const raw=style.getPropertyValue('--'+token).trim()
       const hex=raw.length===4?'#'+raw.slice(1).split('').map(c=>c+c).join(''):raw
       if(!/^#[0-9a-f]{6}$/i.test(hex))throw Error('Expected opaque theme token '+token)
       const rgb=[1,3,5].map(i=>parseInt(hex.slice(i,i+2),16)/255)
         .map(c=>c<=.04045?c/12.92:((c+.055)/1.055)**2.4)
       return .2126*rgb[0]+.7152*rgb[1]+.0722*rgb[2]
     }
     return ['ink','muted','accent'].flatMap(ink=>['bg','panel'].map(surface=>{
       const a=luminance(ink),b=luminance(surface)
       return {ink,surface,ratio:(Math.max(a,b)+.05)/(Math.min(a,b)+.05)}
     }))
   })
   for(const pair of palette)expect(pair.ratio,JSON.stringify(pair)).toBeGreaterThanOrEqual(4.5)
   const evidence=[]
   for(let i=0;i<5;i++){
     const control=nav.nth(i)
     await expect(control).toHaveAccessibleName(/\S/)
     const box=await control.boundingBox()
     expect(box!.height).toBeGreaterThanOrEqual(44)
     expect(box!.width).toBeGreaterThanOrEqual(44)
     if(i>=2){
       await control.focus()
       await page.keyboard.press('Enter')
       const sheet=page.getByRole('dialog')
       await expect(sheet).toHaveAccessibleName(/\S/)
       await expect(sheet.locator('#sheetTitle')).toBeFocused()
       await expect(sheet).toHaveCSS('animation-name','none')
       await page.keyboard.press('Escape')
       await expect(control).toBeFocused()
     }
     evidence.push({name:await control.innerText(),box,dialog:i>=2})
   }
   await mkdir('frame-accessibility',{recursive:true})
   await writeFile(join('frame-accessibility',lang+'-'+theme+'.json'),JSON.stringify({palette,evidence}))
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)
 })
}

for(const lang of ['fa','en'])for(const theme of ['dark','light']){
 test(`Frame report and network drill-down · ${lang} ${theme}`,async({page})=>{
   const fa=lang==='fa'
   const t=(en:string,ir:string)=>fa?ir:en
   await page.setViewportSize({width:1440,height:900})
   await page.addInitScript(({lang,theme})=>{
     Object.assign(localStorage,{language:lang,theme,auto:'off'})
     Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
       if(cmd==='interface_ready')return
       if(cmd==='discovery')return 'dual'
       if(cmd==='metrics')return [[0,26000,1100,12],[1,42000,3100,31]]
       document.documentElement.dataset.unexpected=cmd
       throw Error(cmd)
     }}})
   },{lang,theme})
   await page.goto('/')
   const button=(name:string)=>page.getByRole('button',{name,exact:true})
   const reports=button(t('Session reports','گزارش اتصال‌ها'))
   await reports.click()
   await expect(page.locator('#reportTitle')).toBeFocused()
   await expect(page.locator('#reportContent')).toContainText(t('26.0 ms','۲۶٫۰ ms'))
   await expect(page.locator('#reportContent')).toContainText(t('0.12%','۰٫۱۲٪'))
   await expect(button(t('Disconnect','قطع اتصال'))).toBeEnabled()
   await page.evaluate(()=>document.fonts.ready)
   await page.screenshot({path:`frame-edge/${lang}-${theme}-report.png`})
   await page.keyboard.press('Escape')
   await expect(reports).toBeFocused()
   await button(t('Network','شبکه')).click()
   await expect(page.getByRole('dialog').getByText(t('26.0 ms RTT','۲۶٫۰ ms RTT'),{exact:true})).toBeVisible()
   await page.keyboard.press('Escape')
   await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
 })
}

test('Windows directory never grants consent and retains only eligible rows',async({page})=>{
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',auto:'off'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 const browse=async()=>{
   await expect(page.getByRole('heading',{name:'Service offline'})).toBeVisible()
   await page.keyboard.press('Control+k')
   await expect(page.locator('.find input')).toBeFocused()
 }
 await browse()
 await expect(page.getByText('415 on Windows')).toBeVisible()
 await expect(page.locator('.directory li').first()).toHaveAttribute('aria-setsize','415')
 expect(await page.locator('.directory li').count()).toBeLessThan(40)
 await page.getByLabel('Show titles').selectOption('apps')
 await expect(page.getByText('No matching titles.')).toBeVisible()
 await expect(page.locator('.noResults [role=status]')).toBeVisible()
 await page.getByRole('button',{name:'Clear filters'}).click()
 await expect(page.locator('.find input')).toBeFocused()
 await expect(page.getByText('415 on Windows')).toBeVisible()
 await page.getByLabel('Show titles').selectOption('apps')
 await page.getByLabel('Show titles').selectOption('all')
 await page.locator('.directory summary').click()
 const file=page.locator('.directory input[type=file]').first()
 const entry={id:'g',name:'Sample',cat:0,alias:['یک'],Windows:true}
 const send=async(rows:unknown[])=>file.setInputFiles({name:'index.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(rows))})
 const full=Array.from({length:2967},(_,i)=>({...entry,id:'sample-'+i,name:'Fixture '+i,alias:[]}))
 await send(full)
 await expect(page.getByText('2,967 on Windows')).toBeVisible()
 await expect(page.locator('.directory li').first()).toHaveAttribute('aria-setsize','2967')
 expect(await page.locator('.directory li').count()).toBeLessThan(40)
 await page.reload()
 await browse()
 await expect(page.getByText('2,967 on Windows')).toBeVisible()
 await page.getByRole('searchbox').fill('Fixture 2966')
 await expect(page.locator('.directory li bdi')).toHaveText('Fixture 2966')
 await expect(page.getByRole('combobox',{name:'Search titles'})).toHaveValue('Fixture 2966')
 await page.getByLabel('Search titles',{exact:true}).fill('')
 await page.locator('.directory summary').click()
 await send([entry,{...entry,id:'a',name:'Mobile',Windows:false},{...entry,id:'b',name:'Invalid',Windows:'true'}])
 await expect(page.getByText('1 on Windows')).toBeVisible()
 await expect(page.locator('.directory li')).toHaveCount(1)
 await page.getByRole('searchbox').fill('يك')
 await expect(page.locator('.directory li bdi')).toHaveText('Sample')
 const image=await page.screenshot({clip:{x:0,y:0,width:16,height:16}})
 const hash=createHash('sha256').update(image).digest('hex')
 const illustrated={...entry,art:{key:'g/Windows/cover.png',hash,slot:'cover'}}
 // Older private indexes included mobile icons on cross-platform rows.
 // Retain the title and Windows art, even when both OS entries are present.
 await send([{...entry,media:['x0663-mobile/icon.png','g/ANDROID/cover.png'].map(key=>({...illustrated.art,key}))}])
 await expect(page.getByText('Windows catalog updated.')).toBeVisible()
 await expect(page.locator('.directory li bdi')).toHaveText('Sample')
 await expect(page.locator('.imports')).toContainText('0 linked images')
 await send([illustrated])
 await expect(page.getByText('Windows catalog updated.')).toBeVisible()
 await expect(page.locator('.imports')).toContainText('1 linked image')
 const folder=page.locator('.directory input[type=file]').last()
 const importArt=async(bytes:number[])=>folder.evaluate((input,bytes)=>{
   const file=new File([new Uint8Array(bytes)],'cover.png',{type:'image/png'})
   Object.defineProperty(file,'webkitRelativePath',{value:'games/g/Windows/cover.png'})
   const list=new DataTransfer()
   list.items.add(file)
   const other=new File([new Uint8Array([0])],'cover.png',{type:'image/png'})
   Object.defineProperty(other,'webkitRelativePath',{value:'games/other/Windows/cover.png'})
   list.items.add(other)
   ;(input as HTMLInputElement).files=list.files
   input.dispatchEvent(new Event('change',{bubbles:true}))
 },bytes)
 await importArt([0])
 await expect(page.getByText('0 images added · 1 rejected')).toBeVisible()
 await expect(page.locator('.directory img')).toHaveCount(0)
 await importArt([...image])
 await expect(page.getByText('1 images added · 0 rejected')).toBeVisible()
 await expect(page.locator('.directory img')).toHaveJSProperty('naturalWidth',16)
 await importArt([...image])
 await expect(page.getByText('0 images added · 0 rejected')).toBeVisible()
 await page.reload()
 await browse()
 await expect(page.locator('.directory img')).toHaveJSProperty('naturalWidth',16)
 await page.locator('.directory summary').click()
 await send([entry])
 await expect(page.getByText('Windows catalog updated.')).toBeVisible()
 await expect(page.locator('.directory img')).toHaveCount(0)
 await send([illustrated])
 await expect(page.getByText('Windows catalog updated.')).toBeVisible()
 await expect(page.locator('.directory img')).toHaveCount(0)
 await importArt([...image])
 await expect(page.getByText('1 images added · 0 rejected')).toBeVisible()
 await send([entry])
 await expect(page.getByText('Windows catalog updated.')).toBeVisible()
 await send([entry,entry])
 await expect(page.getByText(/Import failed/)).toBeVisible()
 await page.reload()
 await browse()
 await expect(page.getByText('1 on Windows')).toBeVisible()
 await page.locator('.directory summary').click()
 await page.locator('.directory .tile').click()
 await expect(page.getByRole('dialog')).toContainText('Connecting requires an approved build')
 await page.getByRole('button',{name:'Show on Home'}).click()
 await expect(page.locator('.identity')).toContainText('Sample')
 await expect(page.locator('.build,.directory a')).toHaveCount(0)
 await expect(page.getByRole('button',{name:/boost|disconnect|book and boost/i})).toHaveCount(0)
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})


for(const lang of ['en','fa'])test('Windows shelf at catalog scale · '+lang,async({page})=>{
 await page.addInitScript(lang=>{
   Object.assign(localStorage,{language:lang,auto:'off'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 },lang)
 await page.goto('/')
 await expect(page.locator('h2')).toBeVisible()
 await page.keyboard.press('Control+k')
 const root=page.locator('.directory')
 await root.locator('summary').click()
 const rows=Array.from({length:3024},(_,i)=>({id:'s'+i,Windows:i<2967,Android:i>2852,cat:i%10,name:'Title '+i,alias:['نشان '+i]}))
 await root.locator('input[type=file]').first().setInputFiles({name:'index.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(rows))})
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','2967')
 await root.locator('summary').click()
 const tile=(i:number)=>root.locator('[data-item="'+i+'"]')
 const perf=await page.evaluate(async()=>{
   const q=document.querySelector<HTMLInputElement>('.find input')!
   const set=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!
   const samples:number[]=[]
   for(let i=0;i<40;i++){
     const start=performance.now()
     set.call(q,i%2?'':'Title 27')
     q.dispatchEvent(new Event('input',{bubbles:true}))
     await new Promise(requestAnimationFrame)
     document.querySelector('.tile')!.getBoundingClientRect()
     samples.push(performance.now()-start)
   }
   return {count:samples.length,p95:samples.sort((a,b)=>a-b)[37],rendered:document.querySelectorAll('.tile').length}
 })
 console.log('Frame search and layout',lang,perf)
 expect(perf.rendered).toBeLessThan(40)
 await tile(0).focus()
 await page.keyboard.press(lang==='en'?'ArrowRight':'ArrowLeft')
 await expect(tile(1)).toBeFocused()
 await page.keyboard.press('End')
 await expect(tile(2966)).toBeFocused()
 expect(await root.locator('li').count()).toBeLessThan(40)
 await page.keyboard.press('Enter')
 const detail=page.getByRole('dialog')
 await expect(detail).toContainText('Title 2966')
 const heading=detail.locator('#detailTitle')
 await expect(heading).toBeFocused()
 await expect(heading).toHaveCSS('outline-style','solid')
 await expect(heading).toHaveCSS('outline-width','3px')
 await detail.locator('.detailActions button').first().click()
 await detail.locator('.detailActions button').nth(1).click()
 await page.keyboard.press('Escape')
 await expect(tile(2966)).toBeFocused()
 await root.locator('.scopes button').nth(3).click()
 await expect(root.locator('li')).toHaveCount(1)
 await page.reload()
 await expect(page.locator('h2')).toBeVisible()
 await page.keyboard.press('Control+k')
 await root.locator('.scopes button').nth(4).click()
 await expect(tile(0)).toHaveAccessibleName('Title 2966')
 await root.locator('.scopes button').first().click()
 await root.locator('.filters select').first().selectOption('0')
 await root.locator('.filters select').last().selectOption('2')
 await expect(tile(0)).toHaveAccessibleName('Title 2960')
 await root.locator('.filters button').click()
 await expect(root.locator('ul')).toHaveClass('compact')
 for(const width of [1440,750,550,375]){
   await page.setViewportSize({width,height:640})
   await expect.poll(()=>page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)
 }
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})

test('Multi-slot folder import, Home, gallery, withdrawal and offline relaunch',async({page},info)=>{
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',auto:'off'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 await expect(page.getByRole('heading',{name:'Service offline'})).toBeVisible()
 await page.keyboard.press('Control+k')
 const root=page.locator('.directory')
 await root.locator('summary').click()
 const folder=info.outputPath('games')
 await mkdir(join(folder,'sample','Windows'),{recursive:true})
 const media=[]
 for(const [i,slot] of ['portrait','logo','background','screen-02'].entries()){
   const bytes=await page.screenshot({clip:{x:0,y:0,width:40+i,height:32}})
   const key='sample/Windows/'+slot+'.png'
   await writeFile(join(folder,key),bytes)
   media.push({key,slot,hash:createHash('sha256').update(bytes).digest('hex')})
 }
 const entry={id:'sample',name:'Sample',cat:0,Windows:true,alias:[]}
 const send=async(row:unknown)=>root.locator('input[type=file]').first().setInputFiles({name:'index.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify([row]))})
 await send({...entry,media})
 await expect(root.locator('li')).toHaveCount(1)
 await root.locator('input[type=file]').last().setInputFiles(folder)
 await expect(root.locator('.imports')).toContainText('4 images added')
 await root.locator('summary').click()
 await root.locator('.filters select').nth(1).selectOption('plain')
 await expect(root.locator('li')).toHaveCount(0)
 await root.locator('.filters select').nth(1).selectOption('illustrated')
 await expect(root.locator('.tile img')).toHaveJSProperty('naturalWidth',40)
 await root.locator('.tile').click()
 await page.getByRole('button',{name:'Next image'}).click()
 await expect(root.locator('.gallery img')).toHaveJSProperty('naturalWidth',41)
 await page.keyboard.press('ArrowLeft')
 await expect(root.locator('.gallery img')).toHaveJSProperty('naturalWidth',40)
 await page.keyboard.press('ArrowLeft')
 await expect(root.locator('.gallery img')).toHaveJSProperty('naturalWidth',43)
 await page.keyboard.press('ArrowRight')
 await expect(root.locator('.gallery img')).toHaveJSProperty('naturalWidth',40)
 await page.getByRole('button',{name:'Show on Home'}).click()
 await expect(page.locator('.scene .backdrop')).toHaveJSProperty('naturalWidth',42)
 await expect(page.locator('.scene .identity img')).toHaveJSProperty('naturalWidth',41)
 const settings=async()=>{
   await page.getByRole('button',{name:'Menu',exact:true}).click()
   await page.getByRole('button',{name:'Settings',exact:true}).click()
 }
 const motion=page.getByRole('switch',{name:'Reduce motion'})
 const plain=page.getByRole('switch',{name:'Text only'})
 await settings()
 await motion.click()
 await plain.click()
 await expect(page.locator('dialog[open]')).toHaveCSS('animation-name','none')
 await page.reload()
 await expect(page.locator('.scene .identity')).toContainText('Sample')
 await expect(page.locator('.scene img')).toHaveCount(0)
 await settings()
 await expect(motion).toBeChecked()
 await expect(plain).toBeChecked()
 await plain.click()
 await page.keyboard.press('Escape')
 await expect(page.locator('.scene .backdrop')).toHaveCSS('animation-name','none')
 await page.reload()
 await expect(page.locator('.scene .backdrop')).toHaveJSProperty('naturalWidth',42)
 await page.locator('.sessions').click()
 await expect(page.getByRole('dialog')).toContainText('Sample')
 await page.keyboard.press('Escape')
 await page.keyboard.press('Control+k')
 await root.locator('summary').click()
 await send(entry)
 await expect(root.locator('.imports')).toContainText('Windows catalog updated')
 await page.getByRole('navigation').getByRole('button',{name:'Home'}).click()
 await expect(page.locator('.scene img')).toHaveCount(0)
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})

test('Denied preference storage, guide and account recovery never request a connection',async({page})=>{
 await page.addInitScript(()=>{
   Object.defineProperty(window,'localStorage',{get:()=>{throw new DOMException('Denied','SecurityError')}})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 await page.getByRole('button',{name:'Account'}).click()
 const dialog=page.getByRole('dialog')
 await dialog.getByRole('button',{name:'Connection help'}).click()
 await expect(dialog.locator('h3')).toBeFocused()
 await dialog.getByRole('button',{name:'Back'}).click()
 await expect(dialog.locator('h3')).toHaveText('Account')
 await page.keyboard.press('Escape')
 await page.getByRole('button',{name:'Getting started'}).click()
 await dialog.getByRole('button',{name:'Library'}).click()
 await expect(page.getByRole('alert')).toHaveText('Preferences could not be saved.')
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})

for(const language of ['en','fa'])test('Home keeps consent visible after keyboard selection · '+language,async({page})=>{
 await page.addInitScript(language=>{
   localStorage.language=language
   const active='a'.repeat(64)
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return {status:'available',stamp:'1',active}
     if(cmd==='installed_games')return {expires:Math.floor(Date.now()/1000)+120,games:[
       {game:'arena',version:'1.0',regions:'eu,oce',id:active}]}
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 },language)
 await page.setViewportSize({width:1028,height:720})
 await page.goto('/')
 const game=page.getByRole('button',{name:'arena 1.0 eu,oce',exact:true})
 await game.focus()
 await page.keyboard.press('Space')
 const action=page.locator('.command .routeActions .primary')
 await expect(action).toBeEnabled()
 for(const [width,height] of [[1028,720],[750,580]]){
   await page.setViewportSize({width,height})
   await page.evaluate(()=>window.scrollTo(0,document.documentElement.scrollHeight))
   await expect(page.locator('.command[data-follow]')).toBeVisible()
   await expect(action).toBeInViewport({ratio:1})
   await expect(game).toBeFocused()
   await expect.poll(()=>game.evaluate(el=>{
     const box=el.getBoundingClientRect()
     const bar=document.querySelector('.command')!.getBoundingClientRect()
     return box.top>=bar.bottom&&box.bottom<=innerHeight+1
   })).toBe(true)
 }
 await page.setViewportSize({width:500,height:400})
 await expect(page.locator('.command[data-follow]')).toHaveCount(0)
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})

// Render the actual caption component with a local-only IPC adapter. This
// checks layout before packaging. Native window state is asserted separately.
for(const language of ['fa','en'])test('Caption and Library fit compact Windows · '+language,async({page,baseURL})=>{
 await page.route('http://tauri.localhost/**',async route=>{
   const url=new URL(route.request().url())
   const response=await page.request.get(new URL(url.pathname+url.search,baseURL).href)
   await route.fulfill({response})
 })
 await page.addInitScript(lang=>{
   localStorage.language=lang
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{
     metadata:{currentWindow:{label:'main'},currentWebview:{label:'main'}},
     invoke:async(cmd:string)=>{
       if(cmd==='interface_ready')return
       if(cmd==='discovery')return 'offline'
       if(cmd==='plugin:window|is_maximized')return false
       if(cmd==='plugin:window|start_dragging'||cmd==='plugin:window|toggle_maximize'){
         document.documentElement.dataset.captionAction=cmd
         return
       }
       throw Error(cmd)
     }
   }})
 },language)
 await page.setViewportSize({width:750,height:580})
 await page.goto('http://tauri.localhost/')
 await expect(page.locator('.caption button')).toHaveCount(3)
 await page.keyboard.press('Control+k')
 await expect(page.locator('.directory .tile').first()).toBeVisible()
 await page.evaluate(()=>document.fonts.ready)
 await expect.poll(()=>page.evaluate(()=>document.documentElement.scrollHeight<=innerHeight+1&&document.documentElement.scrollWidth<=innerWidth)).toBe(true)
 await expect(page.locator('.selection .primary')).toBeInViewport({ratio:1})
 await expect(page.locator('.caption button').last()).toBeInViewport({ratio:1})
 const mast=page.locator('.mast')
 await mast.dispatchEvent('mousedown',{button:0,detail:1})
 await expect(page.locator('html')).toHaveAttribute('data-caption-action','plugin:window|start_dragging')
 await mast.dispatchEvent('mousedown',{button:0,detail:2})
 await expect(page.locator('html')).toHaveAttribute('data-caption-action','plugin:window|toggle_maximize')
 await page.locator('.brand').first().dispatchEvent('mousedown',{button:0,detail:1})
 await expect(page.locator('html')).toHaveAttribute('data-caption-action','plugin:window|toggle_maximize')
})

for(const lang of ['fa','en'])test('Signed shelf clears the caption and consent bar · '+lang,async({page,baseURL})=>{
 await page.route('http://tauri.localhost/**',async route=>{
   const url=new URL(route.request().url())
   const response=await page.request.get(new URL(url.pathname+url.search,baseURL).href)
   await route.fulfill({response})
 })
 await page.addInitScript(language=>{
   localStorage.language=language
   const active='b'.repeat(64)
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{
     metadata:{currentWindow:{label:'main'},currentWebview:{label:'main'}},
     invoke:async(cmd:string)=>{
       if(cmd==='interface_ready')return
       if(cmd==='plugin:window|is_maximized')return false
       if(cmd==='discovery')return {status:'available',stamp:'1',active}
       if(cmd==='installed_games')return {expires:Math.floor(Date.now()/1000)+120,games:[
         {game:'arena',version:'1.0',regions:'eu,oce',id:active}]}
       throw Error(cmd)
     }
   }})
 },lang)
 await page.setViewportSize({width:1028,height:720})
 await page.goto('http://tauri.localhost/')
 await page.getByRole('button',{name:'arena 1.0 eu,oce',exact:true}).click()
 await expect(page.locator('.command[data-follow]')).toBeVisible()
 await page.evaluate(async()=>{await document.fonts.ready;scrollTo(0,document.documentElement.scrollHeight)})
 await expect.poll(()=>page.evaluate(()=>{
   const bounds=(selector:string)=>document.querySelector(selector)!.getBoundingClientRect()
   return bounds('.mast').top===0&&bounds('.mast').bottom<=bounds('.command').top+1&&
     bounds('.command').bottom<=bounds('.shelfTools').top+1&&bounds('.build').bottom<=innerHeight+1
 })).toBe(true)
})

for(const language of ['fa','en'])test('Scrollbar follows input without moving content · '+language,async({page})=>{
 await page.addInitScript(lang=>{localStorage.language=lang},language)
 await page.setViewportSize({width:750,height:580})
 await page.goto('/')
 const root=page.locator('html')
 await expect(root).toHaveAttribute('lang',language)
 await page.evaluate(()=>document.fonts.ready)
 const idle='rgba(0, 0, 0, 0) rgba(0, 0, 0, 0)'
 const width=await root.evaluate(el=>el.clientWidth)
 await page.mouse.move(180,220)
 await page.mouse.wheel(0,240)
 await expect.poll(()=>page.evaluate(()=>scrollY)).toBeGreaterThan(0)
 await expect(root).toHaveAttribute('data-scrolling','')
 await expect(root).not.toHaveCSS('scrollbar-color',idle)
 await expect(root).not.toHaveAttribute('data-scrolling','')
 await expect(root).toHaveCSS('scrollbar-color',idle)
 expect(await root.evaluate(el=>el.clientWidth)).toBe(width)
 await page.keyboard.press('Tab')
 await expect(page.locator(':focus-visible')).toHaveCount(1)
 await expect(root).not.toHaveCSS('scrollbar-color',idle)
 await page.emulateMedia({forcedColors:'active'})
 await expect(root).toHaveCSS('scrollbar-color','auto')
 await expect(root).toHaveCSS('scrollbar-width','auto')
})

test('Full offline Windows inventory across two artwork folders',async({page},info)=>{
 test.setTimeout(180_000)
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',auto:'off'})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     document.documentElement.dataset.unexpected=cmd
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
 const ready=page.getByRole('heading',{name:'Service offline'})
 await expect(ready).toBeVisible()
 await page.keyboard.press('Control+k')
 const root=page.locator('.directory')
 await expect(root.locator('summary')).toBeVisible()
 await root.locator('summary').click()
 const inputs=root.locator('input[type=file]')
 // Match the audited cardinalities with unique tiny swatches. No private
 // filenames, title list, publisher art or authorized builds are involved.
 const swatches=await page.evaluate(()=>{
   const c=document.createElement('canvas')
   c.width=4;c.height=6
   const ctx=c.getContext('2d')!
   return Array.from({length:5425},(_,i)=>{
     ctx.fillStyle='rgb('+(i%256)+','+Math.floor(i/256)+',80)'
     ctx.fillRect(0,0,4,6)
     return c.toDataURL().split(',')[1]
   })
 })
 const folders=[info.outputPath('part-a'),info.outputPath('part-b')]
 for(const folder of folders)await mkdir(folder,{recursive:true})
 const rows=Array.from({length:3024},(_,i)=>({id:'s'+i,Windows:i<2967,Android:i>2852,cat:i%10,
   name:'Fixture '+i,alias:[],media:[] as {key:string,hash:string,slot:string}[]}))
 rows[2900].id='cs2'
 rows[2900].name='Unrelated display label'
 for(let n=0;n<swatches.length;n+=32){
   await Promise.all(swatches.slice(n,n+32).map(async(data,k)=>{
     const i=n+k,key='art-'+i+'.png',bytes=Buffer.from(data,'base64')
     const hash=createHash('sha256').update(bytes).digest('hex')
     const slot=i<829?'portrait':'screen-'+Math.floor(i/829)
     rows[i%829].media.push({key,hash,slot})
     await writeFile(join(folders[i%2],key),bytes)
   }))
 }
 for(let i=0;i<3;i++)rows[i+10].media.push({...rows[i].media[0],slot:'preview'})
 const index=()=>inputs.first().setInputFiles({name:'index.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(rows))})
 await index()
 const coverage=root.locator('.artCoverage')
 await expect(coverage).toContainText('5,425 linked images')
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','2967')
 for(const [folder,added] of [[folders[0],'2,713'],[folders[1],'2,712'],[folders[0],'0']]){
   await inputs.last().setInputFiles(folder)
   await expect(root.locator('.imports')).toContainText(added+' images added · 0 rejected',{timeout:65_000})
 }
 await expect(coverage).toContainText('829 titles with saved artwork')
 await expect(root.locator('.registryCoverage')).toContainText('Windows reference matches 0 / 415')
 await expect(root.locator('.registryCoverage')).toContainText('1 name conflict')
 await expect(root.locator('.imports')).toContainText('All linked images saved')
 await page.reload()
 await expect(ready).toBeVisible()
 await page.keyboard.press('Control+k')
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','2967')
 const scope=root.locator('.filters select').nth(1)
 await scope.selectOption('illustrated')
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','829')
 await expect(root.locator('.tile img').first()).toHaveJSProperty('naturalWidth',4)
 await scope.selectOption('plain')
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','2138')
 await root.locator('summary').click()
 for(const row of rows)row.media=[]
 await index()
 await expect(coverage).toContainText('0 linked images')
 await expect(root.locator('li').first()).toHaveAttribute('aria-setsize','2967')
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})
