import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {writeFileSync,mkdirSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Only Commons-generated JPEG poster stills. Never retrieve a media stream.
const sources=[
 [
  "age-of-empires-iii-definitive-edition",
  "Age_of_Empires_III-_Definitive_Edition_-_Overview.webm",
  "Age of Empires"
 ],
 [
  "age-of-empires-ii-definitive-edition",
  "Age_of_Empires_II-_Definitive_Edition_-_Available_Now.webm",
  "Age of Empires"
 ],
 [
  "world-of-tanks",
  "World_of_Tanks_-_\"I_AM\"_Light_Tank.webm",
  "World of Tanks North America"
 ],
 [
  "pubg-mobile",
  "PUBG_MOBILE_-_Erangel's_New_Imagination_Plaza.webm",
  "PUBG MOBILE"
 ]
]
mkdirSync('stills',{recursive:true})
const results={}
const headers={'User-Agent':'RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)'}
for(const [id,file,author] of sources){
 await wait(1600)
 try{
  const params=new URLSearchParams({action:'query',format:'json',formatversion:2,prop:'imageinfo',iiprop:'url|extmetadata',iiextmetadatafilter:'LicenseShortName|LicenseUrl|Categories',iiurlwidth:1280,titles:'File:'+file})
  const response=await fetch('https://commons.wikimedia.org/w/api.php?'+params,{headers,signal:AbortSignal.timeout(20000)})
  if(!response.ok)throw Error('Metadata HTTP '+response.status)
  const data=await response.json()
  const info=data.query.pages[0].imageinfo?.[0]
  if(!info)throw Error('No metadata')
  const meta=info.extmetadata
  const url=new URL(info.thumburl)
  if(url.origin!=='https://thumb.wikimedia.org'||!url.pathname.startsWith('/wikipedia/commons/thumb/')||!url.pathname.endsWith('.jpg'))throw Error('No JPEG still')
  if(meta.LicenseShortName.value!=='CC BY 3.0'||!/reviewed licenses/i.test(meta.Categories.value)||/deletion requests|license review needed/i.test(meta.Categories.value))throw Error('Review status uncertain')
  url.search=''
  const bytes=execFileSync('curl',['--max-filesize','3000000','-fsS','--max-time','35','--retry','2','-A',headers['User-Agent'],url.href],{maxBuffer:3000000})
  if(bytes[0]!==255||bytes[1]!==216)throw Error('Unexpected image')
  const digest=createHash('sha256').update(bytes).digest('hex')
  results[id]={file,author,source:info.descriptionurl,license:meta.LicenseUrl.value,still:url.href,digest}
  writeFileSync('stills/'+id+'.jpg',bytes)
 }catch(e){results[id]={file,reason:e.message.slice(0,200)}}
 writeFileSync('stills/posters.json',JSON.stringify(results,null,2))
}
