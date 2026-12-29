// Trusted build inputs only. No local paths, network fetch, HTML or script from an adapter.
const localOnly=/*DEVICE*/false
const embeddedIcons=/*DEVICE_ICONS*/[]
const approvedAssets=/*APPROVED*/[]
const nameIds=new Map(catalog.map(([name,,,,id])=>[name,id]))
class Artwork {
 constructor(ids){
  this.ids=new Set(ids)
  this.cache=new Map()
  this.revisions=new Map()
 }
 async put(record,origin,variant=false){
  const {id,slot,version,expires}=record
  const {sha256,bytes,format:codec}=variant?record.avif:record
  const supplemental=origin==='study'&&/^extra-[1-9][0-9]?$/.test(slot)
  if(!this.ids.has(id)||!supplemental&&!['icon','landscape','portrait','background','logo','cover','alternate'].includes(slot))return false
  if(origin==='local'&&(!localOnly||slot!=='icon'))return false
  if(origin==='study'&&!approvedAssets.includes(record))return false
  if(!['local','study'].includes(origin)||!Number.isSafeInteger(version)||version<1)return false
  const key=origin+'/'+id+'/'+slot
  if(version<=(this.revisions.get(key)||0)||!Number.isSafeInteger(expires)||expires<=Date.now())return false
  if(typeof bytes!=='string'||bytes.length>(origin==='local'?131072:4000000))return false
  const format=origin==='local'?'png':codec||'jpeg'
  if(!['png','jpeg','webp','avif'].includes(format))return false
  try{
   const bin=Uint8Array.from(atob(bytes),c=>c.charCodeAt(0))
   if(origin==='local'){
    const view=new DataView(bin.buffer)
    if(view.getUint32(0)!==0x89504e47||view.getUint32(4)!==0x0d0a1a0a||view.getUint32(16)>128||view.getUint32(20)>128)return false
   }else if(format==='jpeg'&&(bin[0]!==255||bin[1]!==216))return false
   else if(format==='webp'&&String.fromCharCode(...bin.slice(8,12))!=='WEBP')return false
   else if(format==='avif'&&String.fromCharCode(...bin.slice(4,12))!=='ftypavif')return false
   const digest=await crypto.subtle.digest('SHA-256',bin)
   if(Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')!==sha256)return false
   const img=new Image()
   img.src='data:image/'+format+';base64,'+bytes
   await img.decode()
   if(!img.naturalWidth||img.naturalWidth*img.naturalHeight>12000000||expires<=Date.now()||version<=(this.revisions.get(key)||0))return false
   this.revisions.set(key,version)
   this.cache.set(key,{url:img.src,expires})
   return true
  }catch{return false}
 }
 get(name,slot){
  if(tog.noart)return ''
  for(const origin of ['local','managed','study']){
   const key=origin+'/'+nameIds.get(name)+'/'+slot
   const entry=this.cache.get(key)
   if(entry?.expires>Date.now())return entry.url
   this.cache.delete(key)
   if(origin==='managed')demandArt(key)
  }
  return ''
 }
 revoke(key,version){
  if(version<(this.revisions.get(key)||0))return
  this.cache.delete(key)
  this.revisions.set(key,version)
 }
}
const artwork=new Artwork(nameIds.values())
async function loadArtwork(){
 // Limit transient decoding memory. One local icon per eligible game.
 const queue=[...approvedAssets,...embeddedIcons.slice(0,catalog.length)]
 await Promise.all(Array.from({length:4},async()=>{
  while(queue.length){
   const item=queue.shift()
   if(item.avif&&await artwork.put(item,'study',true))continue
   await artwork.put(item,approvedAssets.includes(item)?'study':'local')
  }
 }))
 draw()
 if(!localOnly && deliveryConfig) startDelivery(deliveryConfig).catch(()=>{})
 if(artwork.cache.size){
  const expire=()=>{
   let changed=false,delay=Infinity
   for(const [key,entry] of artwork.cache){
    const remaining=entry.expires-Date.now()
    if(remaining<=0){artwork.cache.delete(key);changed=true}
    else if(entry.expires!==Number.MAX_SAFE_INTEGER)delay=Math.min(delay,remaining)
   }
   if(changed)draw()
   if(Number.isFinite(delay))setTimeout(expire,Math.min(delay,2147483647))
  }
  expire()
 }
}
const gameIcon=name=>{
 const url=artwork.get(name,'icon')
 return url?'<img class="deviceIcon" width="40" height="40" decoding="async" loading="lazy" alt="" src="'+url+'">':''
}

function cardArt(name){
 const slots=matchMedia('(max-width:540px)').matches?['portrait','landscape']:['landscape','portrait']
 return artwork.get(name,'cover')||artwork.get(name,slots[0])||artwork.get(name,slots[1])||artwork.get(name,'background')||artwork.get(name,'alternate')||artwork.get(name,'logo')
}
function gameMedia(name){
 const more=approvedAssets.filter(r=>r.id===nameIds.get(name)&&/^extra-[1-9][0-9]?$/.test(r.slot)).map(r=>r.slot)
 const images=['background','logo','cover','portrait','landscape','alternate',...more].map(slot=>{
  const url=artwork.get(name,slot)
  const backing=nameIds.get(name)==='pubg-mobile'&&slot==='logo'?' style="background:#eee;padding:8px"':''
  return url?'<img '+backing+' data-slot="'+slot+'" class="'+(slot==='cover'?'officialCover':slot)+'" decoding="async" loading="'+(slot==='background'?'eager':'lazy')+'" src="'+url+'" alt="">':''
 }).join('')
 const id=nameIds.get(name)
 const caption=id==='factorio'&&artwork.get(name,'alternate')?t('Additional screenshot · Space Age expansion','تصویر تکمیلی · بستهٔ الحاقی عصر فضا'):
  id==='age-of-empires-iv-anniversary-edition'?t('Concept art and content editor','طرح مفهومی و ویرایشگر محتوا'):
  id==='minecraft'?t('Xbox México · Minecraft','ایکس‌باکس مکزیک · ماینکرفت'):''
 return images?'<div class="gameMedia">'+images+'</div>'+(caption?para(caption):'')+artCredits(name):''
}
const gfdlText=/*LICENSE_TEXT*/null
function artCredits(name){
 const files=new Map()
 for(const {id,credit} of approvedAssets){
  if(credit&&(!name||nameIds.get(name)===id)&&artwork.ids.has(id))files.set(credit.digest,credit)
 }
 if(!files.size)return ''
 const link=url=>'<a target="_blank" rel="noopener noreferrer" href="'+url+'">'+esc(url)+'</a>'
 return '<details style="overflow-wrap:anywhere"><summary>'+t('Image credits and licenses','منابع و مجوز تصاویر')+'</summary>'+
 para(t('CC images resized and converted to WebP or AVIF. Each keeps its source license. No endorsement.','تصاویر کریتیو کامنز با تغییر اندازه و قالب، تحت مجوز اصلی خود نمایش داده می‌شوند.'))+
 ([...files.values()].some(c=>c.verbatim)?'<p dir="ltr">Unmodified Cossacks 3 screenshots © GSC Game World. Permission is granted to copy, distribute and/or modify these documents under the terms of the GNU Free Documentation License, Version 1.2 or any later version published by the Free Software Foundation, with no Invariant Sections, no Front-Cover Texts, and no Back-Cover Texts.</p><details><summary>GNU Free Documentation License 1.3</summary><pre dir="ltr" style="white-space:pre-wrap">'+esc(gfdlText)+'</pre></details>':'')+
 [...files.values()].map(c=>'<p dir="ltr">'+esc(c.file.replaceAll('_',' '))+' · © '+esc(c.author)+'<br>'+link(c.url)+'<br>'+link(c.license)+'</p>').join('')+'</details>'
}
