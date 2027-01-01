import {chromium,expect} from '@playwright/test'
import {readFileSync} from 'node:fs'
const [origin,raw,sale,attempt,paid]=JSON.parse(readFileSync(0,'utf8'))
const browser=await chromium.launch({channel:'chrome'})
const mark=()=>process.stdout.write('.')
try{
 const page=await browser.newPage({ignoreHTTPSErrors:true})
 page.setDefaultTimeout(8000)
 await page.context().addCookies([{name:'__Host-rx',value:raw,url:origin+'/',secure:true,httpOnly:true}])
 await page.route('**/*',route=>{
   const link=route.request().url()
   if(new URL(link).origin===origin)return route.continue()
   if(link==='https://gateway.invalid/pay/abcdef1234567890')return route.fulfill({contentType:'text/html',body:'<title>Fixture only</title>'})
   return route.abort()
 })
 await page.goto(origin+'/#'+attempt)
 await expect(page.getByText(sale,{exact:true}).first()).toBeVisible()
 mark()
 await page.getByRole('button',{name:'English',exact:true}).click()
 if(paid){
   await expect(page.getByText('zibal_314159',{exact:true}).first()).toBeVisible()
   await expect(page.getByRole('button',{name:'Continue to payment'})).toHaveCount(0)
 }else{
   const resume=page.getByRole('button',{name:'Continue to payment',exact:true})
   await expect(resume).toBeVisible()
   await page.reload()
   await resume.click()
   await page.waitForURL('https://gateway.invalid/**')
   mark()
   await page.goBack()
   await expect(resume).toBeVisible()
   const forged=await page.request.get(origin+'/return/'+attempt+'?success=1&trackId=999')
   if(forged.status()!==400)throw Error('accepted forged hint')
   await page.getByRole('button',{name:'Refresh payment status',exact:true}).click()
   await expect(resume).toBeVisible()
 }
 mark()
}finally{await browser.close()}
