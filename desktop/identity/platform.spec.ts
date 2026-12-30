import {expect,test} from '@playwright/test'
import {request} from 'node:https'
import {randomBytes} from 'node:crypto'

// Only the Tauri boundary is substituted in this browser test. No test
// credentials or recovery data are written to files or attached as artifacts.
test('Frame and the platform HTTPS account lifecycle',async({page})=>{
 const origin=process.env.RX_ACCOUNT_URL
 const ca=process.env.RX_ACCOUNT_CERT
 if(!origin||!/^https:\/\/127\.0\.0\.1:\d+$/.test(origin)||!ca)throw Error('Missing local TLS fixture')
 let session=''
 const host='accounts.example.test'
 const calls:string[]=[]
 const post=(path:string,data:object)=>new Promise<Record<string,unknown>>((resolve,reject)=>{
   calls.push(path)
   const req=request(origin+'/v1/'+path,{method:'POST',ca,agent:false,timeout:6000,
     headers:{'Content-Type':'application/json','X-RouterX':'1',...(session?{Cookie:session}:{})}},response=>{
     const status=response.statusCode
     if(status!==200){response.resume();reject(Error('HTTP '+status));return}
     if(path==='login')session=response.headers['set-cookie']?.[0]?.split(';')[0]??''
     let body=''
     response.setEncoding('utf8')
     response.on('data',part=>{body+=part;if(body.length>4096)response.destroy(Error('Unexpected body size'))})
     response.on('error',reject)
     response.on('end',()=>{try{resolve(JSON.parse(body))}catch{reject(Error('Invalid JSON'))}})
   })
   req.on('timeout',()=>req.destroy(Error('Timeout')))
   req.on('error',reject)
   req.end(JSON.stringify(data))
 })
 await page.exposeFunction('accountFixture',async(input:Record<string,string>)=>{
   const guest={state:'guest',host}
   const action=input.action
   if(action==='logout'){await post('logout',{});session='';return guest}
   if(action.endsWith('history')&&input.expected===host&&session){
     const op=action==='history'?'player-history':action==='enablehistory'?'history-enable':'history-erase'
     return {state:'history',data:await post(op,action==='history'?{}:{Consent:true})}
   }
   if(action==='summary'&&input.expected===host&&session){
     return {state:'overview',data:await post('player-summary',{})}
   }
   if(action==='inbox'&&input.expected===host&&session){
     return {state:'inbox',notices:await post('inbox',{})}
   }
   if(action==='ticket'&&input.expected===host&&session){
     if((await post('ticket',{Text:input.text}) as unknown)!==true)throw Error('Missing receipt')
     return {state:'sent'}
   }
   if(action!=='status'){
     if(!['register','recover','login'].includes(action)||input.expected!==host)throw Error('Bad action')
     const response=await post(action,{Name:input.name,Password:input.password,Recovery:input.recovery??''})
     if(action!=='login')return {state:'recovery',code:response.recovery}
   }
   if(!session)return guest
   return {state:'player',host,name:(await post('me',{})).Name}
 })
 await page.addInitScript(()=>{
   localStorage.language='en'
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args:any)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return 'offline'
     if(cmd==='account')return (window as any).accountFixture(args.input)
     document.documentElement.dataset.unexpected=cmd
     throw Error('Unexpected command')
   }}})
 })
 await page.goto('/')
 const press=(name:string)=>page.getByRole('button',{name,exact:true}).click()
 await press('Account')
 await press('Sign in or manage account')
 const user='frame-player'
 const first=randomBytes(18).toString('hex')
 const second=randomBytes(18).toString('hex')
 const enter=async(action:string,password:string)=>{
   await page.locator('[name=name]').fill(user)
   await page.locator('[name=password]').fill(password)
   await press(action)
 }
 await press('Create account')
 await enter('Create account',first)
 const code=await page.locator('code').innerText()
 if(!/^[0-9a-f]{64}$/.test(code))throw Error('Missing recovery')
 await press('I saved the code')
 await enter('Sign in',first)
 await expect(page.getByText(user,{exact:true})).toBeVisible()
 await press('Check session')
 await press('Game usage')
 await press('Enable usage history')
 await expect(page.getByText('No relay reports yet.')).toBeVisible()
 await press('Stop and erase usage history')
 await expect(page.getByRole('button',{name:'Enable usage history'})).toBeVisible()
 await press('Check notifications')
 await expect(page.getByText('No notifications ready for delivery.')).toBeVisible()
 await press('Subscription and devices')
 await expect(page.locator('.accountFacts dd')).toHaveText(['Inactive','0 / 1','0','0','0','0'])
 await page.getByText('Contact support',{exact:true}).click()
 await page.getByLabel('Describe the problem').fill('Hosted connection question')
 await press('Send to support')
 await expect(page.getByText('Ticket received')).toBeVisible()
 await press('Subscription and devices')
 await expect(page.locator('.accountFacts dd')).toHaveText(['Inactive','0 / 1','0','1','0','0'])
 await press('Sign out')
 await press('Reset password')
 await page.locator('[name=recovery]').fill(code)
 await enter('Reset password',second)
 const next=await page.locator('code').innerText()
 if(next===code||!/^[0-9a-f]{64}$/.test(next))throw Error('Recovery did not rotate')
 await press('I saved the code')
 await enter('Sign in',first)
 await expect(page.getByRole('alert')).toBeVisible()
 await enter('Sign in',second)
 await expect(page.getByText(user,{exact:true})).toBeVisible()
 await press('Sign out')
 await expect(page.getByRole('button',{name:'Sign in',exact:true})).toBeVisible()
 await expect(page.locator('html')).not.toHaveAttribute('data-unexpected',/.+/)
 expect(calls).toEqual(['register','login','me','me','player-history','history-enable','history-erase','inbox','player-summary','ticket','player-summary','logout','recover','login','login','me','logout'])
})
