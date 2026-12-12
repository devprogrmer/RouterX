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
    Object.defineProperty(window,'__TAURI_INTERNALS__',{value:{invoke:async(cmd:string,args?:{enable:boolean})=>{
      if(cmd==='discovery')return state
      if(cmd==='boost' && args){
        if(args.enable!==(state==='available'))throw Error("wrong action")
        state=args.enable?'dual':'available'
        return true
      }
      throw Error("unexpected command")
    }}})
 })
 await page.goto('/')
 await page.getByText('English').click()
 await page.getByRole('button',{name:'Boost game'}).click()
 await expect(page.getByRole('heading',{name:'Two paths online'})).toBeVisible()
 await page.getByRole('button',{name:'Disconnect'}).click()
 await expect(page.getByRole('heading',{name:'Ready to boost'})).toBeVisible()
})
