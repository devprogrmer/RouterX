import {test,expect} from '@playwright/test'
import {mkdirSync} from 'node:fs'
mkdirSync('setup-review',{recursive:true})
for (const language of ['fa','en']) for (const theme of ['dark','light']) {
 test(language+' '+theme,async({page})=>{
  const errors=[]
  page.on('pageerror',e=>errors.push(e.message))
  page.on('console',message=>{if(message.type()==='error') console.error(message.text())})
  await page.goto(new URL('../setup-review/RouterX-Setup.html',import.meta.url).href)
  await expect(page.locator('#install')).toHaveAttribute('aria-pressed','true')
  if(language==='en') await page.locator('#language').click()
  if(theme==='light') await page.locator('#theme').click()
  await expect(page.locator('html')).toHaveAttribute('dir',language==='fa'?'rtl':'ltr')
  await expect(page.locator('html')).toHaveClass(theme==='light'?'light':'')
  for(const width of [860,360]){
   await page.setViewportSize({width,height:720})
   for(const action of ['install','update','repair','reset','remove']){
    const button=page.locator('#'+action)
    await button.focus()
    await page.keyboard.press('Enter')
    await expect(button).toHaveAttribute('aria-pressed','true')
    await expect(page.getByRole('heading')).toBeVisible()
    await expect(page.getByRole('heading')).toHaveText(language==='fa'?/[آ-ی]/:/[A-Za-z]/)
    if(action==='reset'){
     await expect(page.locator('#action')).toBeDisabled()
     await page.locator('#erase').check()
    }
    if(action==='remove') await expect(page.locator('#erase')).not.toBeChecked()
    await page.locator('summary').click()
    await page.locator('#action').click()
    await expect(page.getByRole('status')).not.toBeEmpty()
    if(action==='update') await expect(page.getByRole('status')).toHaveText(/deferred|تعویق/)
    if(action==='remove') await expect(page.getByRole('status')).toHaveText(/kept|حفظ/)
    expect(await page.evaluate(()=>[document.documentElement,document.querySelector('main'),document.querySelector('article')].every(e=>e.scrollWidth<=e.clientWidth+1))).toBeTruthy()
    await page.screenshot({path:'setup-review/'+[language,theme,width,action].join('-')+'.png',fullPage:true})
   }
  }
  expect(errors).toEqual([])
 })
}

test.afterAll(async()=>{
 const {readdirSync}=await import('node:fs')
 expect(readdirSync('setup-review').filter(name=>name.endsWith('.png'))).toHaveLength(40)
})
