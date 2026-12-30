import {test,expect,type Page} from '@playwright/test'

async function open(page:Page){
 await page.addInitScript(()=>{
   Object.assign(localStorage,{language:'en',auto:'off'})
   const active='a'.repeat(64)
   Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args:any)=>{
     if(cmd==='interface_ready')return
     if(cmd==='discovery')return {status:'available',stamp:'9',active}
     if(cmd==='installed_games')return {expires:Math.floor(Date.now()/1000)+180,games:[
       {id:active,game:'arena',version:'1.0',regions:'eu'},
       {id:'b'.repeat(64),game:'arena',version:'2.0',regions:'oce'}]}
     if(cmd==='boost'){
       if(args.game!==active||args.enable!==true)throw Error('Missing consent')
       document.documentElement.dataset.request=JSON.stringify(args)
       return false
     }
     throw Error(cmd)
   }}})
 })
 await page.goto('/')
}
test('An opt-in repair setting follows only the exact build, never consent',async({page})=>{
 await open(page)
 const press=(name:string)=>page.getByRole('button',{name,exact:true}).click()
 const policy=page.locator('.command .profile select')
 const compare=page.locator('.command .modes input')
 await press('arena 1.0 eu')
 await press('Multipath')
 const dialog=page.getByRole('dialog')
 await dialog.locator('select').selectOption('4')
 await dialog.locator('input').check()
 await press('Save mode for this build')
 await expect(dialog.getByRole('status')).toContainText('Competitive')
 await page.keyboard.press('Escape')
 await expect(compare).toBeChecked()
 await press('arena 2.0 oce')
 await expect(compare).not.toBeChecked()
 await expect(policy).toHaveValue('0')
 await page.reload()
 await expect(page.getByRole('button',{name:'Boost game',exact:true})).toBeDisabled()
 await press('arena 1.0 eu')
 await expect(policy).toHaveValue('4')
 await expect(compare).not.toBeChecked()
 await press('Multipath')
 await press('Forget saved mode')
 await page.keyboard.press('Escape')
 await page.reload()
 await press('arena 1.0 eu')
 await expect(policy).toHaveValue('0')
 await expect(page.locator('html')).not.toHaveAttribute('data-request',/.+/)
})

test('All six modes reach native admission only after confirmation',async({page})=>{
 await open(page)
 const button=page.getByRole('button',{name:'Boost game',exact:true})
 for(let mode=0;mode<6;mode++){
   await page.getByRole('button',{name:'arena 1.0 eu'}).click()
   await page.locator('.command .profile select').selectOption(String(mode))
   await button.click()
   await expect(page.locator('html')).toHaveAttribute('data-request',
     JSON.stringify({enable:true,profile:mode,compare:false,game:'a'.repeat(64)}))
   await expect(button).toBeDisabled()
   await expect(page.getByRole('button',{name:'arena 1.0 eu'})).toHaveAttribute('aria-pressed','false')
 }
})
