// Trusted build inputs only. No local paths, network fetch, HTML or script from an adapter.
const localOnly=/*DEVICE*/false
const embeddedIcons=/*DEVICE_ICONS*/[]
const steamIds=new Map(/*STEAM*/[])
const approvedAssets=/*APPROVED*/[]
const nameIds=new Map(catalog.map(([name,,,,id])=>[name,id]))
class Artwork {
 constructor(ids){
  this.ids=new Set(ids)
  this.cache=new Map()
  this.revisions=new Map()
 }
 async put(record,origin){
  const {id,slot,version,sha256,bytes,expires}=record
  if(!this.ids.has(id)||!['icon','landscape','portrait','background','logo','alternate'].includes(slot))return false
  if(origin==='local'&&(!localOnly||slot!=='icon'))return false
  if(origin==='study'&&!approvedAssets.includes(record))return false
  if(!['local','study'].includes(origin)||!Number.isSafeInteger(version)||version<1)return false
  const key=origin+'/'+id+'/'+slot
  if(version<=(this.revisions.get(key)||0)||!Number.isSafeInteger(expires)||expires<=Date.now())return false
  if(typeof bytes!=='string'||bytes.length>(origin==='local'?131072:4000000))return false
  const format=origin==='local'?'png':'jpeg'
  try{
   const bin=Uint8Array.from(atob(bytes),c=>c.charCodeAt(0))
   if(origin==='local'){
    const view=new DataView(bin.buffer)
    if(view.getUint32(0)!==0x89504e47||view.getUint32(4)!==0x0d0a1a0a||view.getUint32(16)>128||view.getUint32(20)>128)return false
   }else if(bin[0]!==255||bin[1]!==216)return false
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
  for(const origin of ['local','study']){
   const key=origin+'/'+nameIds.get(name)+'/'+slot
   const entry=this.cache.get(key)
   if(entry?.expires>Date.now())return entry.url
   this.cache.delete(key)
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
   await artwork.put(item,approvedAssets.includes(item)?'study':'local')
  }
 }))
 draw()
 if(localOnly&&artwork.cache.size){
  const expire=()=>{
   let changed=false,delay=Infinity
   for(const [key,entry] of artwork.cache){
    const remaining=entry.expires-Date.now()
    if(remaining<=0){artwork.cache.delete(key);changed=true}
    else delay=Math.min(delay,remaining)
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
let storeView=false,storeTitle=''
function storeId(name){
 const id=steamIds.get(nameIds.get(name))
 return !android&&!localOnly&&!tog.noart&&/^[1-9]\d*$/.test(id)?id:''
}
function storeCard(name){
 const id=storeId(name)
 if(!id)return ''
 return '<div class="steamSlot"><iframe loading="lazy" referrerpolicy="no-referrer" title="Steam · '+esc(name).replaceAll('"','&quot;')+'" width="646" height="190" src="https://store.steampowered.com/widget/'+id+'/"></iframe></div>'+
 '<a target="_blank" rel="noopener noreferrer" href="https://store.steampowered.com/app/'+id+'/">'+t('Open on Steam','مشاهده در استیم')+'</a>'
}
function storeAction(name){
 if(localOnly||android||tog.noart||(name&&!storeId(name)))return ''
 const active=name?storeTitle===name:storeView
 const count=name?'':' · '+n(steamIds.size)
 return btn(name?'showStore':'storeView',active?t('Hide Steam','پنهان کردن استیم'):t('Show Steam artwork online','نمایش آنلاین تصاویر استیم')+count,'','aria-pressed="'+active+'"')+
 (active?'': '<small class="providerNotice">'+t('Loads official store panels. Steam receives your IP and the game IDs shown.','با بارگذاری پنل فروشگاه، استیم نشانی اینترنتی شما و شناسهٔ بازی‌های نمایش‌داده‌شده را دریافت می‌کند.')+'</small>')
}
