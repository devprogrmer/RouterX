// Category metadata only. Unrelated names, derivatives and file rights need human review.
import {readFileSync} from 'node:fs'
const titles=JSON.parse(readFileSync(new URL('../../../control/registry/directory.json',import.meta.url)))
import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Registry names may include storefront editions, stylized case and platform suffixes.
// Every alias is discovery-only. Never infer that two editions share a license.
function aliasesFor(name){
 const base=name.replace(/’/g,"'").replace(/^Sid Meier's /,'')
  .replace(/( – | - |: )?(?:2026 Edition|40th Anniversary Edition|Anniversary Edition( \(Classic\))?|Definitive Edition|Reloaded Edition|Deluxe Edition|Gold Edition|The Complete Edition|Juggernaut Edition|Emperor Edition)$/i,'')
  .replace(/ (?:DIRECTOR'S CUT|Enhanced|Game of the Year|Remastered|\(\d{4}\))$/i,'').trim()
 const canonical={
  'PUBG: BATTLEGROUNDS':'PUBG: Battlegrounds','FINAL FANTASY XIV Online':'Final Fantasy XIV',
  'DARK SOULS: REMASTERED':'Dark Souls','NARAKA: BLADEPOINT':'Naraka: Bladepoint',
  'ARMORED CORE VI FIRES OF RUBICON':'Armored Core VI: Fires of Rubicon','Sons Of The Forest':'Sons of the Forest',
  'EA SPORTS FC Mobile':'EA Sports FC Mobile','EA SPORTS FC 25':'EA Sports FC 25','EA SPORTS FC 26':'EA Sports FC 26',
  'STAR WARS Battlefront II':'Star Wars Battlefront II (2017 video game)','STAR WARS Battlefront II (Classic, 2005)':'Star Wars Battlefront II (2005 video game)',
  'STAR WARS Battlefront':'Star Wars Battlefront (2015 video game)','STAR WARS Empire at War':'Star Wars: Empire at War',
  'NEW STATE':'New State Mobile','Injustice Mobile':'Injustice: Gods Among Us','Chess - Play and Learn Online':'Chess.com',
  'Garena AOV':'Arena of Valor','GUILTY GEAR -STRIVE-':'Guilty Gear Strive','Warface: Clutch':'Warface',
  'Attack on Titan 2 - A.O.T.2':'Attack on Titan 2','Microsoft Flight Simulator (2020)':'Microsoft Flight Simulator (2020 video game)'
 }[base]||base.replace(/\b[A-Z]{2,}\b/g,s=>/^(II|III|IV|VI|X|XV|EA|FC)$/.test(s)?s:s[0]+s.slice(1).toLowerCase())
 return [...new Set([name,name+' (video game)',canonical,canonical+' (video game)'])]
}

async function query(host,options){
 await wait(1350)
 const params=new URLSearchParams({action:'query',format:'json',formatversion:2,maxlag:5,...options})
 const response=await fetch('https://'+host+'/w/api.php?'+params,{headers:{'User-Agent':'RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)'},signal:AbortSignal.timeout(25000)})
 if(!response.ok)throw Error('HTTP '+response.status)
 const data=await response.json()
 if(data.error)throw Error(data.error.code)
 return data
}

const report={games:{},categories:{},files:{}}
const save=()=>writeFileSync('categories.json',JSON.stringify(report,null,2))
const api=options=>query('commons.wikimedia.org',options)
const all=new Map()
for(const {Name,Game} of titles){
 const names=aliasesFor(Name)
 const variants=[...new Set([...names,...names.map(s=>'Screenshots of '+s)])].map(s=>'Category:'+s)
 report.games[Game]=variants
 for(const name of variants)all.set(name,true)
}
const keys=[...all.keys()]
for(let i=0;i<keys.length;i+=40){
 const data=await api({titles:keys.slice(i,i+40).join('|'),prop:'categoryinfo'})
 for(const page of data.query.pages)if(page.categoryinfo?.files)report.categories[page.title]={count:page.categoryinfo.files}
 save()
}
const entries=Object.entries(report.categories).sort(([a],[b])=>Number(b.includes('Screenshots of'))-Number(a.includes('Screenshots of')))
console.log('Categories',entries.length)
for(const [title,group] of entries){
 let next
 group.files=[]
 do{
  const data=await api({list:'categorymembers',cmtitle:title,cmtype:'file',cmlimit:500,...next})
  for(const item of data.query.categorymembers){
   const f=item.title
   if(!/\.(png|jpe?g|svg|webp)$/i.test(f))continue
   if(!title.includes('Screenshots of')&&!/logo|screenshot|artwork|key art|gameplay|cover|icon|character|title screen|wallpaper|banner|screen shot|poster|loading screen|box art/i.test(f))continue
   group.files.push(f)
   report.files[f]=null
  }
  next=data.continue
 }while(next)
 save()
}
const files=Object.keys(report.files)
for(let i=0;i<files.length;i+=30){
 const data=await api({titles:files.slice(i,i+30).join('|'),prop:'imageinfo',iiprop:'extmetadata|url|size',iiextmetadatafilter:'LicenseShortName|LicenseUrl|Artist|Credit|Categories|Restrictions'})
 for(const page of data.query.pages){
  const f=page.imageinfo?.[0]
  if(f)report.files[page.title]={url:f.descriptionurl,width:f.width,height:f.height,...Object.fromEntries(Object.entries(f.extmetadata||{}).map(([k,v])=>[k,v.value.replace(/<[^>]*>/g,'').trim().slice(0,2000)]))}
 }
 save()
}
console.log('Category candidates',files.length)
