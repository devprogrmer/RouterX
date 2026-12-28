// Review metadata only. Never pass a candidate to the image decoder or package.
import {titles} from './sources.mjs'
import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
const records=titles.map(({Game,Name})=>({id:Game,name:Name,files:[],status:'pending'}))
const candidates=new Map()
async function query(host,options){
 await wait(1350)
 const params=new URLSearchParams({action:'query',format:'json',formatversion:2,maxlag:5,...options})
 const response=await fetch('https://'+host+'/w/api.php?'+params,{headers:{'User-Agent':'RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)'},signal:AbortSignal.timeout(25000)})
 if(!response.ok)throw Error('HTTP '+response.status)
 const data=await response.json()
 if(data.error)throw Error(data.error.code)
 return data
}
function checkpoint(){
 writeFileSync('out/file-review.json',JSON.stringify({records,files:Object.fromEntries(candidates)},null,2))
}
try{
 for(let i=0;i<records.length;i+=20){
  const group=records.slice(i,i+20)
  const names=g=>[g.name,g.name+' (video game)']
  let next
  do{
   const data=await query('en.wikipedia.org',{titles:group.flatMap(names).join('|'),redirects:1,prop:'images',imlimit:500,...next})
   const aliases=new Map([...(data.query.normalized||[]),...(data.query.redirects||[])].map(a=>[a.from,a.to]))
   for(const g of group){
    for(let name of names(g)){
     for(let j=0;j<5&&aliases.has(name);j++)name=aliases.get(name)
     const page=data.query.pages.find(p=>p.title===name)
     for(const {title} of page?.images||[]){
      if(!/\.(svg|png|jpe?g|webp)$/i.test(title)||/^(File:)(commons|wikipedia|wikidata|flag of|ambox|edit-|symbol |question book|wikiquote|OOjs|crystal |information |nuvola|text document|folder |padlock|portal-|speaker|increase|decrease|steady|p vip|video-games|red pog|wiki |globe |no image)/i.test(title))continue
      if(!g.files.includes(title))g.files.push(title)
      if(!candidates.has(title))candidates.set(title,null)
     }
     if(page&&!page.missing)g.status='article found, identity unconfirmed'
    }
    if(g.status==='pending')g.status='no matching article'
   }
   next=data.continue
  }while(next)
  checkpoint()
  console.log('Titles processed',i+group.length,candidates.size)
 }
 const keys=[...candidates.keys()].sort((a,b)=>Number(/logo|cover|screenshot|icon/i.test(b))-Number(/logo|cover|screenshot|icon/i.test(a)))
 for(let i=0;i<keys.length;i+=35){
  const data=await query('commons.wikimedia.org',{titles:keys.slice(i,i+35).join('|'),prop:'imageinfo',iiprop:'extmetadata|url|size|sha1',iiextmetadatafilter:'LicenseShortName|LicenseUrl|Artist|Credit|Restrictions|UsageTerms'})
  for(const page of data.query.pages){
   const f=page.imageinfo?.[0]
   if(!candidates.has(page.title))continue
   candidates.set(page.title,f?{url:f.descriptionurl,width:f.width,height:f.height,sha1:f.sha1,...Object.fromEntries(Object.entries(f.extmetadata||{}).map(([k,v])=>[k,v.value.replace(/<[^>]*>/g,'').trim().slice(0,350)]))}:'no Commons file confirmed')
  }
  checkpoint()
 }
}catch(e){console.warn('Incomplete source inventory',e.message);checkpoint();process.exitCode=1}

