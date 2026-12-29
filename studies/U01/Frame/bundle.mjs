import {readFileSync as read,writeFileSync as write} from 'node:fs'
import {createHash,verify} from 'node:crypto'
import {execFileSync as run} from 'node:child_process'
import {join} from 'node:path'
import {sources} from './sources.mjs'

const sha=bytes=>createHash('sha256').update(bytes).digest('hex')
const encode=(format,bytes)=>({format,bytes:bytes.toString('base64'),sha256:sha(bytes)})
const catalog=new Map(sources.map(t=>[t.id,t]))
const expiry=Number.MAX_SAFE_INTEGER
export function prepare(){
 const records=[]
 for(const {id,slot,file,author,license,url,path,digest} of JSON.parse(read('/tmp/acquired.json'))){
  const input=read(path)
  if(sha(input)!==digest||!catalog.has(id))throw Error('Source changed')
  if(id==='cossacks-3'){
   // An independent unmodified JPEG document. Its complete license travels with it.
   records.push({id,slot,version:1,expires:expiry,...encode('jpeg',input),credit:{file,author,license,url,digest,verbatim:true}})
   continue
  }
  const width=slot==='background'?2560:slot==='alternate'?1280:slot==='logo'?512:slot==='cover'?1024:680
  // The digest-pinned SVG is rasterized via stdin with no external base URI.
  const svg=file.endsWith('.svg')
  const raster=svg?run('rsvg-convert',['--width','512'],{input,timeout:5000,maxBuffer:3000000}):input
  function resize(w,format){
   return run('convert',['-limit','memory','160MiB','-limit','map','240MiB','-limit','disk','0','-limit','width','8192','-limit','height','8192',
    svg||file.endsWith('.png')?'png:-':'jpeg:-','-auto-orient','-strip','-resize',w+'x'+w+'>','-quality','86',format+':-'],
    {input:raster,timeout:45000,maxBuffer:18000000})
  }
  function add(role,w){
   const webp=encode('webp',resize(w,'webp'))
   const record={id,slot:role,version:1,expires:expiry,...webp,credit:{file,author,license,url,digest}}
   if(role==='background'){
    write(path+'.png',resize(w,'png24'))
    run('avifenc',['--speed','8','--jobs','2',path+'.png',path+'.avif'],{timeout:60000})
    const avif=read(path+'.avif')
    if(avif.toString('ascii',4,12)!=='ftypavif')throw Error('AVIF encoder missing')
    record.avif=encode('avif',avif)
   }
   records.push(record)
  }
  add(slot,width)
  if(id==='war-robots'&&slot==='cover')add('background',1920)
  if(slot==='background'&&(id==='minecraft'||id.startsWith('age-of-empires-iv-')))add('landscape',680)
 }
 return records
}

// Use the same signed release as incremental delivery. An explicit package grant
// is needed in addition to the device cache decision. Never read untrusted paths.
export function fromRelease(origin,key){
 const {body,signature}=JSON.parse(read(join(origin,'manifest.json')))
 if(!verify('sha256',Buffer.from(body),{key,dsaEncoding:'ieee-p1363'},Buffer.from(signature,'base64')))throw Error('Unsigned pack')
 const {entries,version,until}=JSON.parse(body)
 if(until<=Date.now()||!Number.isSafeInteger(until)||!Number.isSafeInteger(version)||version<1)throw Error('Invalid release')
 return entries.filter(item=>item.bundle===true&&item.cache===true).map(({id,slot,variants})=>{
  const {sha:hash,size}=variants[1]
  if(!catalog.has(id)||!/^[a-f0-9]{64}$/.test(hash))throw Error('Unknown asset')
  const bytes=read(join(origin,'objects',hash))
  if(sha(bytes)!==hash||bytes.length!==size)throw Error('Damaged pack')
  return {id,slot,version,expires:until,...encode('webp',bytes)}
 })
}
export function platform(records,os){
 const entries=records.filter(r=>os==='Android'?catalog.get(r.id).pkg:catalog.get(r.id).windows)
 const slots=new Map(entries.map(r=>[r.id+'/'+r.slot,r]))
 return [...slots.values()]
}
export function report(records,os,html){
 const bytes=records.flatMap(r=>[r,r.avif].filter(Boolean)).reduce((n,r)=>n+Buffer.byteLength(r.bytes,'base64'),0)
 const info={os,htmlBytes:Buffer.byteLength(html),htmlSHA256:sha(html),imageBytes:bytes,embeddedJSONBytes:Buffer.byteLength(JSON.stringify(records)),
  titles:new Set(records.map(r=>r.id)).size,uniqueSources:new Set(records.map(r=>r.credit?.digest||r.sha256)).size,
  images:records.map(({id,slot,sha256,credit,avif})=>({id,slot,sha256,credit,avif:avif?.sha256}))}
 write('out/'+os+'-package.json',JSON.stringify(info,null,2))
}
