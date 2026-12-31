import {useEffect,useLayoutEffect,useMemo,useRef,useState} from 'react'
import {Check,ChevronLeft,ChevronRight,LayoutGrid,List,Pin,Search,Star,X} from 'lucide-react'
import {fold,Plate,preferred,sound,tone,type DirectoryData,type Title} from './catalog'

const groups=['all','games','apps','favorites','pinned','recent','selected'] as const
const filters=[...groups,'illustrated','plain'] as const
const categories=['Games','Launchers and stores','Browsers','Voice and messaging','Streaming and media','Social applications','AI applications','Emulators','Cloud gaming','Gaming services and utilities']
const persian=['بازی‌ها','لانچرها و فروشگاه‌ها','مرورگرها','گفت‌وگو و پیام‌رسان‌ها','پخش و رسانه','شبکه‌های اجتماعی','هوش مصنوعی','شبیه‌سازها','بازی ابری','ابزارها و خدمات بازی']
type Marks='favorites'|'pinned'|'recent'|'selected'
const empty={favorites:[] as string[],pinned:[] as string[],recent:[] as string[],selected:[] as string[],list:false,scope:'all',category:'',sort:'0',query:''}
function restore(){
 try{
   const value=JSON.parse(localStorage.getItem('frame.windows')??'null')
   const out={...empty}
   if(!value)return out
   for(const name of ['favorites','pinned','recent','selected'] as const)
     if(Array.isArray(value[name]))out[name]=value[name].filter((s:unknown)=>typeof s==='string').slice(0,5000)
   if(filters.includes(value.scope))out.scope=value.scope
   if(typeof value.category==='string'&&/^\d?$/.test(value.category))out.category=value.category
   if(['0','1','2','3'].includes(value.sort))out.sort=value.sort
   if(typeof value.query==='string')out.query=value.query.slice(0,96)
   out.list=value.list===true
   return out
 }catch{return empty}
}
export function useShelf(){
 const [prefs,set]=useState(restore)
 const [volatile,warn]=useState(false)
 useEffect(()=>{
   try{localStorage.setItem('frame.windows',JSON.stringify(prefs));warn(false)}catch{warn(true)}
 },[prefs])
 function update(changes:Partial<typeof empty>){set(p=>({...p,...changes}))}
 function mark(name:Marks,id:string){
   set(p=>({...p,[name]:name!=='recent'&&p[name].includes(id)?p[name].filter(k=>k!==id):[id,...p[name].filter(k=>k!==id)].slice(0,name==='recent'?32:5000)}))
 }
 return {prefs,volatile,update,mark}
}
type Props={fa:boolean;data:DirectoryData;shelf:ReturnType<typeof useShelf>;home?:()=>void;sessions:()=>void;active:boolean;embedded?:boolean}

export default function Directory({fa,data,shelf,home,sessions,active,embedded}:Props){
 const t=(en:string,ir:string)=>fa?ir:en
 const num=(n:number)=>n.toLocaleString(fa?'fa':'en')
 const {rows,busy,message,load,images,cached}=data
 const {prefs,update,mark}=shelf
 const {query,scope,category,sort,list}=prefs
 const labels=fa?persian:categories
 const scopes=fa?['همه','بازی‌ها','برنامه‌ها','علاقه‌مندی‌ها','سنجاق‌شده‌ها','اخیر','انتخاب‌شده‌ها']:['All','Games','Apps','Favorites','Pinned','Recent','Selected']
 const filterLabels=[...scopes,t('With artwork','با تصویر'),t('Without artwork','بدون تصویر')]
 const index=useMemo(()=>rows.map(r=>({r,keys:[r.name,...r.alias].map(fold),phonetic:sound(r.name)})),[rows])
 const selected=prefs.selected.map(id=>data.byId.get(id)).filter((r):r is Title=>!!r)
 const results=useMemo(()=>{
   const term=fold(query),similar=sound(term)
   const ranks=new Map(prefs.recent.map((id,i)=>[id,i]))
   const include=['favorites','pinned','recent','selected'].includes(scope)?new Set(prefs[scope as Marks]):null
   const found=index.flatMap(({r,keys,phonetic})=>{
     if((include&&!include.has(r.id))||(scope==='games'&&r.cat!==0)||(scope==='apps'&&r.cat===0)||
       (scope==='illustrated'&&!cached(r).length)||(scope==='plain'&&cached(r).length>0)||
       (category!==''&&Number(category)!==r.cat))return []
     const score=!term||keys.includes(term)?0:keys.some(k=>k.startsWith(term))?1:keys.some(k=>k.includes(term))?2:
       similar.length>=3&&phonetic.includes(similar)?3:4
     return score<4?[{r,score}]:[]
   })
   const collator=new Intl.Collator(fa?'fa':'en',{numeric:true,sensitivity:'base'})
   return found.sort((a,b)=>sort==='1'||sort==='2'?collator.compare(a.r.name,b.r.name)*(sort==='1'?1:-1):
     sort==='3'||scope==='recent'?(ranks.get(a.r.id)??100)-(ranks.get(b.r.id)??100):a.score-b.score).map(v=>v.r)
 },[index,prefs,fa,cached])
 const viewport=useRef<HTMLDivElement>(null)
 const modal=useRef<HTMLDialogElement>(null)
 const searchField=useRef<HTMLInputElement>(null)
 const [detail,show]=useState<Title>()
 const [slide,move]=useState(0)
 const gallery=images(detail)
 const coverage=useMemo(()=>{
   const linked=new Set<string>()
   const saved=new Set<string>()
   let illustrated=0
   for(const row of rows){
     for(const art of row.media??[])linked.add(art.hash)
     const available=cached(row)
     if(available.length)illustrated++
     for(const art of available)saved.add(art.hash)
   }
   return {linked:linked.size,illustrated,remaining:linked.size-saved.size}
 },[rows,cached])
 const [box,resize]=useState({width:980,height:500})
 const [scroll,setScroll]=useState(0)
 const [focus,choose]=useState(0)
 const pending=useRef<number|null>(null)
 useLayoutEffect(()=>{
   const el=viewport.current!
   let frame=0
   function measure(){resize({width:el.clientWidth,height:el.clientHeight})}
   function track(){
     if(!frame)frame=requestAnimationFrame(()=>{frame=0;setScroll(el.scrollTop)})
   }
   measure()
   const observer=new ResizeObserver(measure)
   observer.observe(el)
   el.addEventListener('scroll',track,{passive:true})
   return ()=>{observer.disconnect();el.removeEventListener('scroll',track);cancelAnimationFrame(frame)}
 },[])
 useLayoutEffect(()=>{
   viewport.current!.scrollTop=0;setScroll(0);choose(0)
 },[scope,query,category,sort,list,rows])
 const cols=list?(box.width>900?2:1):Math.max(1,Math.floor((box.width+12)/(box.width<650?145:184)))
 const step=list?100:Math.max(202,Math.min(box.height>=202?box.height:290,290,Math.round(box.width/cols*1.13)))
 const first=Math.max(0,Math.floor(scroll/step)-1)*cols
 const end=Math.min(results.length,(Math.ceil((scroll+box.height)/step)+2)*cols)
 const current=Math.min(Math.max(focus,first),end-1)
 useLayoutEffect(()=>{
   if(pending.current===null)return
   const target=viewport.current?.querySelector<HTMLButtonElement>('[data-item="'+pending.current+'"]')
   if(target){target.focus({preventScroll:true});pending.current=null}
 })
 function jump(event:React.KeyboardEvent,i:number){
   const delta:Record<string,number>={ArrowDown:cols,ArrowUp:-cols,ArrowRight:fa?-1:1,ArrowLeft:fa?1:-1,Home:-i,End:results.length-1-i}
   if(!Object.hasOwn(delta,event.key)||event.altKey||event.metaKey)return
   event.preventDefault()
   const next=Math.max(0,Math.min(i+delta[event.key],results.length-1))
   const el=viewport.current!,y=Math.floor(next/cols)*step
   if(y<el.scrollTop)el.scrollTop=y
   else if(y+step>el.scrollTop+box.height)el.scrollTop=y+step-box.height
   pending.current=next;choose(next);setScroll(el.scrollTop)
 }
 const reset=()=>update({query:'',scope:'all',category:'',sort:'0'})
 const inspect=(r:Title)=>{
   show(r);move(0);modal.current?.showModal()
   requestAnimationFrame(()=>modal.current?.querySelector<HTMLElement>('#detailTitle')?.focus())
 }
 const pin=t('Pin','سنجاق')
 const favorite=t('Favorite','علاقه‌مندی')
 const title=t('Library','کتابخانه')
 const suggestions=(query?results:prefs.recent.map(id=>data.byId.get(id))).slice(0,6)
 const select=(r:Title)=>{
   const ids=prefs.selected.filter(k=>k!==r.id)
   update({selected:[r.id,...ids],recent:home?[r.id,...prefs.recent.filter(k=>k!==r.id)].slice(0,32):prefs.recent})
   modal.current?.close();home?.()
 }
 return <section className="directory" aria-label={t('Windows directory','فهرست ویندوز')}>
   <div className="directoryHead">
     {embedded?<strong>{t('Windows directory','فهرست ویندوز')}</strong>:<h1 className="libraryTitle" tabIndex={-1}>{title}</h1>}
     <div className="find"><Search size={19}/>
       <input ref={searchField} type="search" dir={fa?'rtl':'ltr'} value={query} maxLength={96} autoComplete="off" list={suggestions.some(Boolean)?'suggestions':undefined}
         aria-label={t('Search titles','جست‌وجوی عنوان‌ها')} placeholder={t('Search games and apps','جست‌وجوی بازی‌ها و برنامه‌ها')}
         onKeyDown={e=>{if(e.key==='Escape'){e.preventDefault();update({query:''})}}}
         onChange={e=>update({query:e.target.value})}/>
       <kbd dir="ltr">Ctrl K</kbd>
       <datalist id="suggestions">{suggestions.map(r=>r&&<option key={r.id} value={r.name}/>)}</datalist>
     </div>
   </div>
   <div className="scopes">{groups.map((g,i)=>
     <button key={g} aria-pressed={scope===g} onClick={()=>update({scope:g,query:'',category:''})}>{scopes[i]}</button>)}
   </div>
   <div className="filters">
     <select aria-label={t('Category','دسته‌بندی')} value={category} onChange={e=>update({category:e.target.value})}>
       <option value="">{t('All categories','همهٔ دسته‌ها')}</option>
       {labels.map((label,i)=><option key={i} value={i}>{label}</option>)}
     </select>
     <select aria-label={t('Show titles','نمایش عنوان‌ها')} value={scope} onChange={e=>update({scope:e.target.value})}>
       {filters.map((g,i)=><option key={g} value={g}>{i?filterLabels[i]:t('All titles','همهٔ عنوان‌ها')}</option>)}
     </select>
     <select aria-label={t('Order','ترتیب')} value={sort} onChange={e=>update({sort:e.target.value})}>
       {(fa?['ترتیب کتابخانه','نام صعودی','نام نزولی','تازه‌ترین']:['Library order','Title A–Z','Title Z–A','Recent first']).map((s,i)=><option key={i} value={i}>{s}</option>)}
     </select>
     <button onClick={()=>update({list:!list})}>{list?<LayoutGrid size={18}/>:<List size={18}/>}{list?t('Grid','شبکه‌ای'):t('List','فهرست')}</button>
     <span aria-live="polite">{num(results.length)} {t('on Windows','عنوان در ویندوز')}</span>
   </div>
   <details className="imports">
     <summary>{t('Local artwork','تصاویر محلی')}</summary>
     <label>{t('Frame catalog','فهرست فریم')}<input type="file" accept=".json" disabled={busy}
       onChange={e=>{void load(Array.from(e.target.files??[]),true);e.target.value=''}}/></label>
     <label>{t('Artwork folder','پوشهٔ تصاویر')}<input type="file" multiple ref={node=>{node?.setAttribute('webkitdirectory','')}} disabled={busy}
       onChange={e=>{void load(Array.from(e.target.files??[]),false);e.target.value=''}}/></label>
     {data.reconciliation&&<small className="registryCoverage">
       {t('Windows reference matches','مطابقت با فهرست ویندوز')} {num(data.reconciliation.matched)} / {num(data.reconciliation.total)}
       {' · '}{num(data.reconciliation.extra)} {t('additional titles','عنوان دیگر')}
       {' · '}{num(data.reconciliation.conflicts)} {t(data.reconciliation.conflicts===1?'name conflict':'name conflicts','نام ناسازگار')}. {t('Listings do not authorize a connection.','نمایش بازی به معنی مجوز اتصال نیست.')}
     </small>}
     <small className="artCoverage">
       {num(coverage.linked)} {t(coverage.linked===1?'linked image':'linked images','تصویر پیوندخورده')} · {num(coverage.illustrated)} {t('titles with saved artwork','عنوان دارای تصویر ذخیره‌شده')}
     </small>
     {coverage.linked>0&&<small>{coverage.remaining
       ?t(`${num(coverage.remaining)} images left. Choose each local artwork folder in turn. Saved images are skipped.`,`${num(coverage.remaining)} تصویر باقی مانده است. پوشه‌های تصاویر را یکی‌یکی انتخاب کنید. تصاویر ذخیره‌شده دوباره وارد نمی‌شوند.`)
       :t('All linked images saved on this device.','همهٔ تصاویر پیوندخورده روی این دستگاه ذخیره شدند.')}</small>}
     <small aria-live="polite">{busy&&!message?t('Reading local files…','در حال خواندن فایل‌های محلی…'):message}</small>
   </details>
   {shelf.volatile&&<p role="alert">{t('Preferences could not be saved.','تنظیمات ذخیره نشد.')}</p>}
   <div className="window" ref={viewport}>
     <ul className={list?'compact':''} style={{height:Math.ceil(results.length/cols)*step,gridTemplateColumns:'repeat('+cols+',minmax(0,1fr))',paddingBlockStart:first/cols*step,gridAutoRows:step-16}}>
       {results.slice(first,end).map((r,j)=>{
         const i=j+first
         const art=preferred(images(r),r.cat?['icon','logo','portrait','cover','preview']:['portrait','cover','preview','background','screen-01','icon','logo'])
         const chosen=prefs.selected.includes(r.id)
         return <li key={r.id} aria-posinset={i+1} aria-setsize={results.length} style={{'--tone':tone(r.id)} as React.CSSProperties}>
           <button className={'tile'+(r.name.length>31?' longName':'')+(r.name.split(/\s+/).some(w=>w.length>=12)?' wideWord':'')} title={r.name} data-item={i} tabIndex={i===current?0:-1} aria-pressed={chosen} aria-label={r.name}
             onFocus={()=>choose(i)} onKeyDown={e=>jump(e,i)} onClick={()=>inspect(r)}>
             <Plate art={art}/><bdi dir="auto">{r.name}</bdi>{chosen&&<Check size={18}/>}
           </button>
           <small>{prefs.pinned.includes(r.id)&&<Pin size={14} aria-label={pin}/>}{labels[r.cat]}</small>
           <button className="star" tabIndex={i===current?0:-1} aria-label={favorite+' '+r.name} aria-pressed={prefs.favorites.includes(r.id)}
             onClick={()=>{
               mark('favorites',r.id)
               if(scope==='favorites')requestAnimationFrame(()=>{
                 const buttons=viewport.current?.querySelectorAll<HTMLButtonElement>('.star')
                 const next=buttons?.item(Math.min(j,buttons.length-1))
                 if(next)next.focus()
                 else document.querySelector<HTMLElement>('.scopes [aria-pressed=true]')?.focus()
               })
             }}><Star size={20}/></button>
         </li>
       })}
     </ul>
     {!results.length&&<div className="noResults"><p role="status">{t('No matching titles.','عنوانی پیدا نشد.')}</p>
       <button onClick={()=>{reset();searchField.current?.focus()}}>{t('Clear filters','پاک کردن فیلترها')}</button></div>}
   </div>
   <div className="selection">
     <button onClick={()=>update({scope:'selected',category:'',query:''})}>
       {selected.length?num(selected.length)+t(' selected',' انتخاب‌شده'):t('Choose a game or app','بازی یا برنامه را انتخاب کنید')}
       {selected.length>0&&<bdi>{selected[0].name}</bdi>}
     </button>
     <button className="primary" onClick={sessions}>{t('Sessions','نشست‌ها')} · {num(active?1:0)}</button>
   </div>
   <dialog className="titleDetails" ref={modal} aria-labelledby="detailTitle"
     onKeyDown={event=>{
       if(gallery.length<2||event.altKey||event.metaKey||event.ctrlKey||!['ArrowLeft','ArrowRight'].includes(event.key))return
       event.preventDefault()
       const step=(event.key==='ArrowRight')!==fa?1:-1
       move(i=>(i+step+gallery.length)%gallery.length)
     }} onClose={()=>{
       show(undefined)
       // The original tile can disappear when a filtered item changes in the dialog.
       if(document.activeElement===document.body){
         const target=viewport.current?.querySelector<HTMLButtonElement>('.tile[tabindex="0"]')
         if(target)target.focus()
         else searchField.current?.focus()
       }
     }}>
     {detail&&<>
       <div className="sheetHead"><small>{labels[detail.cat]} · Windows</small><button aria-label={t('Close','بستن')} onClick={()=>modal.current?.close()}><X/></button></div>
       <h3 id="detailTitle" tabIndex={-1}><bdi>{detail.name}</bdi></h3>
       {!!gallery.length&&<div className="gallery">
         <Plate art={gallery[slide]} alt={detail.name}/>
         {gallery.length>1&&<div>
           <button aria-label={t('Previous image','تصویر قبلی')} onClick={()=>move((slide+gallery.length-1)%gallery.length)}><ChevronLeft/></button>
           <span dir="ltr" aria-live="polite">{num(slide+1)} / {num(gallery.length)}</span>
           <button aria-label={t('Next image','تصویر بعدی')} onClick={()=>move((slide+1)%gallery.length)}><ChevronRight/></button>
         </div>}
       </div>}
       <p>{t('For display only. Connecting requires an approved build.','فقط برای نمایش است. اتصال به نسخهٔ تأییدشده نیاز دارد.')}</p>
       <div className="detailActions">
         <button aria-pressed={prefs.favorites.includes(detail.id)} onClick={()=>mark('favorites',detail.id)}><Star size={18}/>{favorite}</button>
         <button aria-pressed={prefs.pinned.includes(detail.id)} onClick={()=>mark('pinned',detail.id)}><Pin size={18}/>{pin}</button>
         <button className="primary" onClick={()=>select(detail)}>{home?t('Show on Home','نمایش در خانه'):t('Add to selection','افزودن به انتخاب‌ها')}</button>
       </div>
     </>}
   </dialog>
 </section>
}
