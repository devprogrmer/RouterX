import {chromium} from 'playwright'
import {readFileSync as read, writeFileSync as write,copyFileSync,readdirSync} from 'node:fs'
import {execFileSync as run} from 'node:child_process'
import {resolve} from 'node:path'
import assert from 'node:assert/strict'
const data=JSON.parse(read('../../control/registry/directory.json')).map(g=>[g.Name,!!g.Windows,!!g.Android,g.Persian+' '+g.Alias])
const fonts=['manrope','source-sans-3','source-serif-4','vazirmatn','barlow-condensed','ibm-plex-mono'].map((f,i)=>{
 const dir='node_modules/@fontsource'+(i<4?'-variable':'')+'/'+f
 const name=['Manrope','Source Sans 3','Source Serif 4','Vazirmatn','Barlow','IBM Plex Mono'][i]
 const fn=f+'-'+(i===3?'arabic':'latin')+'-'+(i<4?'wght':i===4?'800':'500')+'-normal.woff2'
 console.log(fn)
 copyFileSync(dir+'/'+readdirSync(dir).find(x=>x.startsWith('LICENSE')),'out/'+f+'-LICENSE.txt')
 return "@font-face{font-family:'"+name+"';font-weight:"+(i<4?'100 900':i===4?'800':'500')+";src:url(data:font/woff2;base64,"+read(dir+'/files/'+fn,'base64')+")}"
}).join('')
const html=read('study.html','utf8').replace('/*CATALOG*/[]',()=>JSON.stringify(data).replaceAll('<','\\u003c')).replace('/*FONTS*/',fonts).replace('ART_URL','data:image/jpeg;base64,'+read('/tmp/scene.jpg','base64'))
const browser=await chromium.launch()
copyFileSync('index.html','out/index.html');copyFileSync('README.md','out/README.md');copyFileSync('Skills.md','out/Skills.md')
const errors=[]
try{
await Promise.all([...'ABC'].map(async c=>{
 const path='out/'+c+'.html'
 write(path,html.replace("||'A',mobile","||'"+c+"',mobile"))
 for(const mobile of [false,true])for(const lang of ['en','fa'])for(const light of [false,true]){
 const key=[c,mobile?'Android':'Windows',lang,light?'light':'dark'].join('-')
 const page=await browser.newPage({viewport:mobile?{width:412,height:915}:{width:1440,height:940},deviceScaleFactor:mobile?3:1.5,hasTouch:mobile,reducedMotion:'reduce'})
 page.on('pageerror',e=>{errors.push(key+' '+e);console.error(e)})
 page.setDefaultTimeout(3500)
 await page.goto('file://'+resolve(path)+'?lang='+lang+(light?'&light':''))
 await page.evaluate(()=>document.fonts.ready)
 const click=async a=>page.locator('[data-a="'+a+'"]:visible:not([inert] *)').first().click()
 const snap=async (suffix='')=>{
 await page.evaluate(()=>document.fonts.ready);await page.mouse.move(0,0);await page.waitForTimeout(80)
 const overflow=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,...[...document.querySelectorAll('button,h1,h2,.sheet')].filter(x=>x.clientWidth&&x.scrollWidth>x.clientWidth+4).map(x=>x.textContent.slice(0,26))])
 if(overflow[0]>1||overflow.length>1) errors.push([key,suffix,overflow])
 await page.screenshot({path:'out/'+key+suffix+'.png',fullPage:true,animations:'disabled'})
 }
 await snap()
 assert.equal(await page.evaluate(()=>getComputedStyle(document.body).direction),lang==='fa'?'rtl':'ltr')
 assert.equal(await page.evaluate(()=>kind),c)
 console.log(key)
 try{
 await click('region');await click('region1');await click('route');await click('route4');await snap('-route');await click('mode');await click('mode5');await click('home');assert.deepEqual(await page.evaluate(()=>[region,mode,route]),[1,5,3])
 await click('connect');if(mobile)await click('allow')
 await page.waitForFunction(()=>phase===2);await snap('-connected')
 await click('connect');await click('stats');if(c==='B'){await click('metric1');assert.equal(await page.evaluate(()=>observation),1)}await snap('-network');await click('history');await click('report0');await click('home')
 await click('games');await snap('-library');await page.locator('#search').fill(mobile?'Albion':'Counter-Strike');await page.locator('#results button').first().click();await click('select')
 await click('connect');await click('deny');await click('connect');await click('check');await click('allow');await click('connect')
 await click('more');await click('account');await snap('-account');await click('sub');await click('plan1');await click('bill');await page.fill('#promo','DEMO');await click('apply');await click('decline');await click('pay');assert.equal(await page.evaluate(()=>days),102);await click('home')
 await click('more');await click('support');await page.fill('#question','Demo');await click('toggle-logs');await click('send');await click('home')
 await click('account');await click('devices');await click('confirm');await click('revoke');assert.equal(await page.evaluate(()=>other),false);await click('home')
 await click('scenario');await click('case3');await click('connect');await click('scenario');await click('case6');await click('connect');await snap('-recovery');await click('check');await click('home')
 await click('scenario');await click('case11');await click('connect');await snap('-subscription');await click('home')
 await click('scenario');await click('case12');await click('register');await click('auth');await page.keyboard.press('Escape')
 await click('stats');await click('analysis');await click('home')
 if(c==='C'){await page.keyboard.press('2');assert.equal(await page.evaluate(()=>page),'games');await page.keyboard.press('Escape')}
 await click('more');await click('settings');await click('toggle-lite');await click('home');await click('lang');await click('theme')
 }catch(e){errors.push(key+' '+e.message);console.error(key,e.message)}
 if(mobile){
 for(const width of [320,360,390,412]){
 await page.setViewportSize({width,height:800})
 await page.evaluate(()=>document.fonts.ready)
 const check=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,...[...document.querySelectorAll('button,h1,header,.ticket,.canvas')].filter(e=>e.clientWidth&&e.scrollWidth-e.clientWidth>4).map(e=>e.textContent.slice(0,30))])
 if(check[0]>1||check.length>1)errors.push([key,width,check])
 }
}
 await page.close()
 }
}))
const viewer=await browser.newPage({viewport:{width:1600,height:940}})
viewer.on('pageerror',e=>errors.push('viewer '+e))
await viewer.goto('file://'+resolve('out/index.html'))
assert.equal(viewer.frames().length,4)
await viewer.click('#gray')
assert.equal(await viewer.locator('main').evaluate(el=>getComputedStyle(el).filter),'grayscale(1)')
await viewer.selectOption('#device','Android')
await viewer.selectOption('#language','fa')
await viewer.selectOption('#choice','B')
await viewer.frameLocator('iframe').locator('html[dir=rtl] .map').waitFor()
await viewer.close()
for(const c of 'ABC'){
 const motion=await browser.newPage({viewport:{width:1280,height:840},reducedMotion:'no-preference'})
 await motion.goto('file://'+resolve('out/'+c+'.html'))
 await motion.locator('[data-a=games]:visible').first().click()
 assert.notEqual(await motion.locator('.sheet').evaluate(x=>getComputedStyle(x).animationName),'none')
 await motion.keyboard.press('Escape')
 await motion.locator('[data-a=connect]').first().click()
 await motion.locator('[data-a=connect]').first().click()
 await motion.waitForTimeout(1150)
 assert.equal(await motion.evaluate(()=>phase),0)
 await motion.close()
}
for(const os of ['Android','Windows'])for(const lang of ['en','fa'])for(const theme of ['dark','light']){
 const key=[os,lang,theme].join('-')
 const imgs=[...'ABC'].map(c=>'out/'+c+'-'+key+'.png')
 run('montage',[...imgs,'-tile','3x1','-geometry',os==='Android'?'390x920+6+6':'600x490+6+6','-background','#888','out/'+key+'.jpg'])
 if(lang==='fa'&&theme==='dark')for(const s of ['route','library','network','subscription','account']){
 const screens=imgs.map(x=>x.replace('.png','-'+s+'.png'))
 run('montage',[...screens,'-tile','3x1','-geometry',os==='Android'?'350x880+4+4':'550x450+4+4','-background','#888','out/'+key+'-'+s+'.jpg'])
 }
 run('convert',['out/'+key+'.jpg','-colorspace','Gray','out/'+key+'-gray.jpg'])
}
}finally{await browser.close()}
write('out/review.json',JSON.stringify({revision:process.env.GITHUB_SHA,errors},null,2))
assert.deepEqual(errors,[])
