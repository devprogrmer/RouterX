// Private tooling. Keep drafts, keys and approvals outside the public object root.
import {createHash,sign,verify,createPublicKey} from 'node:crypto'
import {readFileSync,writeFileSync,mkdirSync,renameSync,existsSync} from 'node:fs'
import {join} from 'node:path'
import {execFileSync} from 'node:child_process'
import {sources} from './sources.mjs'

const hash=b=>createHash('sha256').update(b).digest('hex')
const check=ok=>{if(!ok)throw Error('Artwork policy rejected')}
const slots=['portrait','landscape','background','logo','icon','cover','alternate']
const enc={dsaEncoding:'ieee-p1363'}
function stamp(body,key){
 return sign('sha256',Buffer.from(body),{key,...enc}).toString('base64')
}
function approveBody(body,signature,key){
 check(key.asymmetricKeyDetails?.namedCurve==='prime256v1'&&verify('sha256',Buffer.from(body),{key,...enc},Buffer.from(signature,'base64')))
}
function validate(g){
 check(sources.some(x=>x.id===g.id)&&slots.includes(g.slot))
 check(/^[A-Za-z0-9_-]{1,80}$/.test(g.reference)&&Number.isSafeInteger(g.until)&&g.until>Date.now())
 // Conservative first profile. Other grants need a separate delivery policy.
 check(['worldwide','commercial','nativeDisplay','redistribute','resize','noCreditRequired'].every(k=>g[k]===true))
 check(typeof g.cache==='boolean'&&(!['icon','logo'].includes(g.slot)||g.branding===true))
}
export function upload(input,grant,privateDir,operator){
 validate(grant)
 check(input.length>0&&input.length<=12000000)
 const png=input.subarray(0,8).toString('hex')==='89504e470d0a1a0a'
 check(png||input.subarray(0,3).toString('hex')==='ffd8ff')
 const variants=[]
 mkdirSync(privateDir,{recursive:true})
 for(const width of (grant.slot==='background'?[1280,2560]:grant.slot==='icon'?[128,256]:[480,960])){
  const bytes=execFileSync('convert',['-limit','memory','96MiB','-limit','map','128MiB','-limit','disk','0','-limit','width','8192','-limit','height','8192',png?'png:-[0]':'jpeg:-[0]','-auto-orient','-strip','-resize',width+'x'+width+'>','-quality','88','webp:-'],{input,timeout:12000,maxBuffer:4000000})
  const sha=hash(bytes)
  writeFileSync(join(privateDir,sha),bytes)
  variants.push({width,sha,size:bytes.length})
 }
 const body=JSON.stringify({grant,source:hash(input),variants})
 return {body,operator:stamp(body,operator)}
}
export function approve(draft,operatorPublic,reviewer){
 approveBody(draft.body,draft.operator,operatorPublic)
 check(!operatorPublic.equals(createPublicKey(reviewer)))
 validate(JSON.parse(draft.body).grant)
 return {...draft,reviewer:stamp(draft.body,reviewer)}
}
export function publish(records,version,until,privateDir,root,operatorPublic,reviewerPublic,release){
 check(!operatorPublic.equals(reviewerPublic)&&Number.isSafeInteger(version)&&version>0)
 check(Number.isSafeInteger(until)&&until>Date.now()&&until<=Date.now()+86400000)
 const pointer=join(root,'manifest.json')
 if(existsSync(pointer)){
  const old=JSON.parse(readFileSync(pointer))
  approveBody(old.body,old.signature,createPublicKey(release))
  check(JSON.parse(old.body).version<version)
 }
 const entries=[],seen=new Set()
 mkdirSync(join(root,'objects'),{recursive:true})
 for(const record of records){
  approveBody(record.body,record.operator,operatorPublic)
  approveBody(record.body,record.reviewer,reviewerPublic)
  const {grant,variants}=JSON.parse(record.body)
  validate(grant)
  const {id,slot,cache}=grant,key=id+'/'+slot
  check(!seen.has(key)&&grant.until>=until)
  seen.add(key)
  for(const {sha,size} of variants){
   check(/^[a-f0-9]{64}$/.test(sha))
   const bytes=readFileSync(join(privateDir,sha))
   check(hash(bytes)===sha&&bytes.length===size)
   const path=join(root,'objects',sha)
   if(!existsSync(path))writeFileSync(path,bytes,{flag:'wx'})
   else check(hash(readFileSync(path))===sha)
  }
  entries.push({id,slot,cache,bundle:grant.bundle===true&&cache,variants})
 }
 const body=JSON.stringify({version,until,entries})
 const signed={body,signature:stamp(body,release)}
 writeFileSync(pointer+'.next',JSON.stringify(signed))
 renameSync(pointer+'.next',pointer)
 return signed
}
