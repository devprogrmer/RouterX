import {test,expect} from '@playwright/test'

// Renderer contract only. The native tests check policy and session isolation.
for(const lang of ['en','fa'])test('Player identity, recovery and logout · '+lang,async({page})=>{
 const t=(en:string,fa:string)=>lang==='en'?en:fa
 await page.setViewportSize({width:750,height:580})
 await page.addInitScript(lang=>{
   Object.assign(localStorage,{language:lang,theme:lang==='fa'?'light':'dark'})
   let active=false
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args:any)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     if(cmd!=='account'){document.documentElement.dataset.unexpected=cmd;throw Error()}
     const {input}=args
     const host='accounts.example.test'
     if(input.action==='logout')active=false
     if(input.action==='login'||input.action==='register'||input.action==='recover'){
       if(input.expected!==host||input.name!=='player_1')throw 'invalid'
       if(input.password.length<12)throw 'invalid'
       if(input.action==='recover'&&input.recovery!=='b'.repeat(64))throw 'invalid'
       if(input.action!=='login')return {state:'recovery',code:'b'.repeat(64)}
       active=true
     }
     return active?{state:'player',host,name:'player_1'}:{state:'guest',host}
   }}})
 },lang)
 await page.goto('/')
 const button=(name:string)=>page.getByRole('button',{name,exact:true})
 const open=async()=>{
   await button(t('Account','حساب کاربری')).click()
   await button(t('Sign in or manage account','ورود و مدیریت حساب')).click()
 }
 const dialog=page.getByRole('dialog')
 await open()
 await expect(dialog.getByText('accounts.example.test')).toBeVisible()
 const submit=async(name:string,size=14)=>{
   await dialog.locator('[name=name]').fill('player_1')
   await dialog.locator('[name=password]').fill('x'.repeat(size))
   await button(name).click()
 }
 const login=t('Sign in','ورود')
 await submit(login,8)
 await expect(dialog.getByRole('alert')).toBeVisible()
 await expect(dialog.locator('[name=password]')).toHaveValue('')
 for(const name of [t('Create account','ساخت حساب'),t('Reset password','بازنشانی گذرواژه')]){
   await button(name).click()
   if(await dialog.locator('[name=recovery]').count())await dialog.locator('[name=recovery]').fill('b'.repeat(64))
   await submit(name)
   await expect(dialog.locator('code')).toHaveText('b'.repeat(64))
   await button(t('I saved the code','کد را ذخیره کردم')).click()
   await expect(dialog.locator('code')).toHaveCount(0)
 }
 await submit(login)
 await expect(dialog.getByText('player_1',{exact:true})).toBeVisible()
 await page.keyboard.press('Escape')
 await expect(dialog).not.toBeVisible()
 await open()
 await button(t('Sign out','خروج از حساب')).click()
 await expect(button(login)).toBeVisible()
 await expect(dialog.locator('[name=password]')).toHaveValue('')
 expect(await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage]))).not.toMatch(/player_1|b{64}|x{14}/)
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
})

test('Unconfigured installations never request credentials',async({page})=>{
 await page.addInitScript(()=>{
   localStorage.language='en'
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     if(cmd==='account')return {state:'unconfigured'}
     throw Error()
   }}})
 })
 await page.goto('/')
 await page.getByRole('button',{name:'Account',exact:true}).click()
 await page.getByRole('button',{name:'Sign in or manage account'}).click()
 await expect(page.getByText('No account server',{exact:false})).toBeVisible()
 await expect(page.getByRole('dialog').locator('input')).toHaveCount(0)
})

test('subscription resume reads the current player again without launching checkout',async({page})=>{
 await page.addInitScript(()=>{
   localStorage.language='en'
   localStorage.setItem('frame.account.section','plan')
   const host='accounts.example.test'
   const other=sessionStorage.getItem('switch-player')==='yes'
   const calls:string[]=[]
   Object.assign(window,{paymentCalls:calls})
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args:any)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     if(cmd!=='account')throw Error(cmd)
     const {input}=args
     calls.push(input.action)
     if(input.action==='status')return {state:'player',host,name:other?'second':'first'}
     if(input.expected!==host)throw 'changed'
     if(input.action==='center')return {state:'center',data:{orders:other?[]:[{id:'a'.repeat(64),state:'reserved'}]}}
     if(!other&&input.action==='payment'&&input.text==='a'.repeat(64))return {state:'payment',outcome:'successful'}
     throw 'denied'
   }}})
 })
 const open=async()=>{
   await page.getByRole('button',{name:'Account',exact:true}).click()
   await page.getByRole('button',{name:'Sign in or manage account',exact:true}).click()
   await expect(page.getByRole('button',{name:'Resume · Subscription'})).toBeVisible()
 }
 await page.goto('/')
 await open()
 await expect(page.getByText('Payment verified',{exact:true})).toBeVisible()
 const actions=()=>page.evaluate(()=>(window as any).paymentCalls.filter((x:string)=>x!=='status'))
 expect(await actions()).toEqual(['center','payment'])
 await page.evaluate(()=>sessionStorage.setItem('switch-player','yes'))
 await page.reload()
 await open()
 await expect.poll(actions).toEqual(['center'])
 await expect(page.getByText('Payment verified',{exact:true})).toHaveCount(0)
})
