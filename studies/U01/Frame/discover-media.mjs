// Public metadata discovery only. Never fetch image bytes or approve search hits.
import {titles} from './sources.mjs'
import {writeFileSync as write} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
const result=[]
let stopped=false
for(let offset=0;offset<titles.length;offset+=20){
 const batch=titles.slice(offset,offset+20)
 const names=batch.flatMap(g=>[g.Name,g.Name+' (video game)'])
 const query=new URLSearchParams({action:'query',format:'json',formatversion:2,redirects:1,maxlag:5,prop:'pageimages',piprop:'name',pilicense:'free',pilimit:50,titles:names.join('|')})
 const matches=new Map()
 let status='not checked'
 if(!stopped){
  await wait(1250)
  try{
   const response=await fetch('https://en.wikipedia.org/w/api.php?'+query,{headers:{'User-Agent':'RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)'},signal:AbortSignal.timeout(20000)})
   if(!response.ok)throw Error('HTTP '+response.status)
   const {query:data}=await response.json()
   const aliases=new Map([...(data.normalized||[]),...(data.redirects||[])].map(a=>[a.from,a.to]))
   for(let title of names){
    let target=title
    for(let n=0;n<4&&aliases.has(target);n++)target=aliases.get(target)
    const page=data.pages.find(p=>p.title===target)
    if(page?.pageimage)matches.set(title,{target,file:page.pageimage})
   }
   status='queried'
  }catch(e){stopped=true;status='unavailable';console.warn('Discovery interrupted',e.message)}
 }
 for(const game of batch){
  const hit=matches.get(game.Name+' (video game)')||matches.get(game.Name)
  result.push({id:game.Game,status,candidate:hit||null})
 }
}
write('out/open-leads.json',JSON.stringify(result,null,2))
console.log('Public metadata queries',result.filter(r=>r.status==='queried').length,'unverified leads',result.filter(r=>r.candidate).length)
