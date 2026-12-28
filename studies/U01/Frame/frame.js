// Frame is a proposal. Keep all simulated state in this tab.
Object.assign(paths,{
 pin:'M8 3h8l-1 6 4 5H5l4-5zM12 14v8',
 grid:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
 settings:'M3 6h7m4 0h7M3 18h3m4 0h11M14 6a2 2 0 1 1-4 0 2 2 0 0 1 4 0M10 18a2 2 0 1 1-4 0 2 2 0 0 1 4 0',
 mini:'M3 5h18v14H3zM12 12h6v4h-6z',
 plus:'M12 4v16M4 12h16',play:'M6 3l14 9-14 9z',link:'M4 12h16m-6-6 6 6-6 6'
})
let recent=installed.slice(0,4),pins=new Set([game]),folders=new Map(),profiles=new Map(),servers=new Set([0]),invoices=[],tickets=[],requests=[],displayName='',listMode=false,sortBy=0,genre=0,group='',pathIndex=0,standby=false,shortcut=0,launch=false,mini=false,loading=false,outages=0,recovered=0,chosen=game,priorGame='',artIndex=0,showSaved=false
const sets=()=>[t('All titles','همهٔ بازی‌ها'),t('Installed','نصب‌شده'),t('Favorites','محبوب‌ها'),t('Pinned','سنجاق‌شده'),t('Recent','اخیر'),t('Collections','مجموعه‌ها'),t('Suggested','پیشنهادی')]
const genres=()=>[t('All genres','همهٔ سبک‌ها'),t('Shooter','تیراندازی'),t('Strategy','راهبردی'),t('Role-playing','نقش‌آفرینی'),t('Sports','ورزشی'),t('Simulation','شبیه‌سازی'),t('Unclassified','بدون دسته‌بندی')]
const category=x=>['Counter-Strike 2','VALORANT','Fortnite','Overwatch','PUBG: BATTLEGROUNDS','Call of Duty: Mobile','PUBG MOBILE','Apex Legends','Free Fire','Call of Duty'].includes(x)?1:['Dota 2','League of Legends','Clash Royale','Clash of Clans','Teamfight Tactics','League of Legends: Wild Rift'].includes(x)?2:['Albion Online','Genshin Impact','Honkai: Star Rail','ELDEN RING'].includes(x)?3:['EA SPORTS FC Mobile','Rocket League'].includes(x)?4:['Factorio','Stardew Valley','Hay Day'].includes(x)?5:6
const cityNames=()=>[t('Germany','آلمان'),t('Türkiye','ترکیه'),t('United Arab Emirates','امارات متحدهٔ عربی'),t('Netherlands','هلند')]
const flags=['🇩🇪','🇹🇷','🇦🇪','🇳🇱'],delta=[0,6,9,12]
const profile=x=>profiles.get(x)||{mode:0,region:0,route:3,open:false,auto:false,leave:false}
const calcDirect=()=>64+delta[region], val=x=>valid()?ms(x):'—'
const line=(a,b)=>'<div class="line"><span>'+a+'</span><b>'+b+'</b></div>'
const switcher=(a,s,pressed,i)=>btn(a,icon(i),'','aria-label="'+esc(s).replaceAll('"','&quot;')+'" aria-pressed="'+pressed+'" title="'+esc(s).replaceAll('"','&quot;')+'"')
const pick=(id,label,arr,index)=>'<select id="'+id+'" aria-label="'+label+'">'+arr.map((x,i)=>'<option value="'+i+'" '+(i===index?'selected':'')+'>'+esc(x)+'</option>').join('')+'</select>'
const tag=x=>'<span class="pill">'+x+'</span>', propose=()=>t('Design proposal · simulated','طرح پیشنهادی · شبیه‌سازی')
const positions=new Map(catalog.map(([name],i)=>[name,i]))
const findGame=x=>positions.get(x)??-1, available=x=>installed.includes(x)&&tog.detect
function labels(){return {...originalLabels(),home:t('Home','خانه'),games:t('Library','کتابخانه'),route:t('Multipath','چندمسیری'),stats:t('Network','شبکه'),region:t('Servers','سرورها'),mode:t('Connection policy','سیاست اتصال'),game:t('Game profile','نمایهٔ بازی'),requests:t('Request a game','درخواست بازی'),collections:t('Collections','مجموعه‌ها'),health:t('Network health','سلامت شبکه'),ai:t('AI insights','پیشنهاد هوشمند'),behavior:t('Automation','اتصال خودکار'),edit:t('Edit profile','ویرایش نمایه'),payments:t('Payments & invoices','پرداخت‌ها و صورتحساب‌ها'),referrals:t('Invite friends','دعوت دوستان'),service:t('Service status','وضعیت سرویس'),tray:t('Tray preview','پیش‌نمایش سینی سیستم'),shortcuts:t('Keyboard shortcuts','میان‌برهای صفحه‌کلید'),launch:t('Game launch','اجرای بازی'),inbox:t('Support history','سابقهٔ پشتیبانی'),setup:t('Phone setup','راه‌اندازی گوشی'),artwork:t('Artwork','تصاویر بازی‌ها'),loading:t('Checking catalog','بررسی فهرست')}}
function renderStudy(){
 const l=labels(),panel=page==='home'?'':sheet(),pr=profile(game)
 const cls=artwork.get(game,'background')?'':' sceneFallback'
 const stat='<div class="status">'+state()+'</div>'
 const metric=icon('stats')+'<span class="quality">'+(valid()&&route!==0?'<span>'+ms(calcDirect())+'</span>'+icon('link'):'')+'<b>'+val(lat())+'</b></span>'
 const action=(a,k,v)=>btn(a,'<span><small>'+k+'</small><strong>'+v+'</strong></span>'+icon('down'))
 const brand=artwork.get(game,'logo')
 const heading=btn('current',(brand?'<img width="48" height="48" alt="" style="object-fit:contain;vertical-align:middle;'+(nameIds.get(game)==='pubg-mobile'?'background:#eee':'')+'" src="'+brand+'"> ':'')+bi(game),'switch'),credit=btn('sub',n(days)+' '+t('days left','روز باقی مانده'))
 if(mini)return '<div class="mini" '+(panel?'inert':'')+'><header>'+logo()+ib('expand','mini',t('Expand','نمای کامل'))+'</header>'+para(propose())+'<h2>'+bi(game)+'</h2>'+stat+line(regions()[region],val(lat()))+connect()+btn('tray',l.tray)+'</div>'+panel
 return '<div class="desk" '+(panel?'inert':'')+'><header class="top">'+logo()+nav()+'<div class="tools">'+(!android?'<span class="desktopOnly">'+ib('mini','mini',t('Mini mode','نمای کوچک'))+'</span>':'')+tools()+'</div></header>'+
 '<section class="hero'+cls+(tog.noart?' artOff':'')+'"><div class="flex spread">'+btn('scenario',micro(t('Demo','آزمایشی'))+icon('down'))+'<div class="flex">'+credit+ib('alerts','bell',l.alerts)+'</div></div>'+
 (cls&&!tog.noart?'<div class="imprint" aria-hidden="true">'+logo(true)+'</div>':'')+'<div>'+stat+'<h1 class="'+(game.length>11?'long':'')+'">'+heading+'</h1><div class="flex heroActions">'+btn('games',icon('games')+t('Change game','تغییر بازی'))+switcher('fav',t('Favorite','محبوب'),fav.has(game),'star')+btn('stats',metric,'','aria-label="'+(valid()?t('Direct ','مستقیم ')+ms(calcDirect())+t(', selected route ','، مسیر انتخابی ')+ms(lat()):status())+'"')+(phase===2?btn('launch',icon('play')+(launch?t('Running','در حال اجرا'):t('Launch','اجرا'))):'')+'</div></div></section>'+
 '<div class="bar">'+action('region',region===0&&recommend()?t('Recommended','پیشنهادی'):l.region,regions()[region])+action('route',t('Connection','اتصال'),routes()[route])+'<span class="desktopOnly">'+action('mode',t('Policy','سیاست'),route>=3?modes()[mode]:'—')+'</span><span class="desktopOnly">'+btn('health',icon('stats')+(valid()?(phase===3||slow&&route?t('Degraded','افت کیفیت'):t('Stable','پایدار')):t('Unknown','نامشخص')) )+'</span>'+connect()+'</div>'+
 '<div class="recents"><small>'+t('Recent','اخیر')+'</small>'+recent.filter(x=>x!==game).slice(0,3).map(x=>btn('recent'+findGame(x),'<span class="dot"></span>'+bi(x))).join('')+btn('current',icon('settings')+l.game,'end desktopOnly')+'</div>'+nav(true)+'</div>'+panel
}
function library(){
 let l=labels()
 return '<div class="shelfTools"><input id="search" aria-label="'+l.games+'" placeholder="'+t('Find a game or alias','نام یا نام دیگر بازی')+'" value="'+esc(query).replaceAll('"','&quot;')+'">'+pick('genre',t('Genre','سبک'),genres(),genre)+pick('sortBy',t('Sort','مرتب‌سازی'),[t('Pinned first','سنجاق‌شده‌ها'),t('Title','نام بازی'),t('Recent first','تازه‌ترین')],sortBy)+btn('layout',icon(listMode?'grid':'more')+t(listMode?'Grid':'List',listMode?'شبکه‌ای':'فهرست'))+'</div>'+
 '<div class="tabs">'+sets().map((x,i)=>btn('filter'+i,x,'','aria-pressed="'+(filter===i)+'"')).join('')+btn('requests',icon('plus')+l.requests)+'</div>'+
 (filter===5?pick('group',l.collections,[...folders.keys()],Array.from(folders.keys()).indexOf(group))+btn('collections',icon('plus')+l.collections):'')+
 '<div id="results">'+list()+'</div>'
}
const fold=s=>s.normalize('NFKC').toLowerCase().replaceAll('ي','ی').replaceAll('ك','ک').replace(/[\s\u200c]+/g,'')
const searchIndex=new Map(catalog.map(([name,,,alias])=>[name,[fold(name),fold(alias)]]))
const bundledNames=new Set(catalog.filter(row=>approvedAssets.some(r=>r.id===row[4])).map(row=>row[0]))
function list(){
 const needle=fold(query)
 const entries=catalog.filter(([x])=>(!genre||genre===category(x))&&(!filter||[available(x),fav.has(x),pins.has(x),recent.includes(x),folders.get(group)?.has(x),available(x)&&x!==game&&!recent.includes(x)][filter-1])&&(!needle||searchIndex.get(x).some(term=>term.includes(needle))))
 const rank=x=>recent.includes(x)?recent.indexOf(x):1000
 entries.sort(([a],[b])=>sortBy===1?a.localeCompare(b):sortBy===2?rank(a)-rank(b):Number(pins.has(b))-Number(pins.has(a))||Number(bundledNames.has(b))-Number(bundledNames.has(a))||Number(available(b))-Number(available(a)))
 const count=entries.length
 return '<div class="summary"><p role="status">'+bi(android?'Android':'Windows')+' · '+n(count)+' / '+n(catalog.length)+'</p>'+btn('scan',t('Scan device','بررسی دستگاه')+icon('next'))+'</div>'+
 (count?'<div class="'+(listMode?'listview':'shelf')+'">'+entries.slice(0,selection+20).map(([x,w,a])=>{
 const i=findGame(x),has=!listMode&&cardArt(x),able=available(x),platforms=[w?'Windows':'',a?'Android':''].filter(Boolean).join(' + ')
 const hue=[202,164,18,267,340,43,224][i%7]
 return '<article style="--h:'+hue+'" aria-label="'+esc(x).replaceAll('"','&quot;')+'" class="'+(game===x?'current':'')+'">'+btn('game'+i,(has?'<img '+(nameIds.get(x)==='pubg-mobile'?'style="background:#ddd;padding:12%"':'')+' loading="lazy" decoding="async" width="640" height="360" src="'+has+'" alt="">':'')+'<small dir="ltr">'+platforms+'</small>'+gameIcon(x)+bi(x),'cover'+(has?' photo':''),game===x?'aria-current="true"':'')+'<footer><small>'+(able?t('Detected · demo','نمونهٔ نصب‌شده'):t('Unverified','تأییدنشده'))+'</small>'+switcher('pin'+i,t('Pin','سنجاق')+' · '+x,pins.has(x),'pin')+switcher('star'+i,t('Favorite','محبوب')+' · '+x,fav.has(x),'star')+(able?ib('quick'+i,'go',t('Quick connect','اتصال سریع')+' · '+esc(x).replaceAll('"','&quot;')):ib('game'+i,'next',t('Details','جزئیات')+' · '+esc(x).replaceAll('"','&quot;')))+'</footer>'+'</article>'
 }).join('')+'</div>'+(count>selection+20?btn('load',t('Show more','نمایش بیشتر')):''):para(t('No matches. Choose another filter or request a game.','بازی‌ای پیدا نشد. فیلتر را تغییر دهید یا درخواست بازی ثبت کنید.'))+btn('resetfilters',t('Clear filters','حذف فیلترها')))
}
function gamePage(){
 const x=chosen,pr=profile(x),l=labels(),i=findGame(x)
 return head(gameIcon(x)+bi(x))+gameMedia(x)+para(genres()[category(x)]+' · '+(available(x)?t('Detected in this demo','در این نمونه شناسایی شده است'):t('No verified installation','نسخهٔ نصب‌شدهٔ تأییدشده‌ای نداریم')))+
 '<div class="flex">'+switcher('pin'+i,t('Pin','سنجاق')+' · '+x,pins.has(x),'pin')+switcher('star'+i,t('Favorite','محبوب')+' · '+x,fav.has(x),'star')+btn('collections',icon('plus')+l.collections)+'</div>'+
 (available(x)?connected()?para(t('Disconnect to switch games or edit the profile.','برای تغییر بازی یا نمایه، اتصال را قطع کنید.'))+connect():
 '<label>'+l.region+pick('homeRegion',l.region,regions(),pr.region)+'</label><label>'+l.mode+pick('homePolicy',l.mode,modes(),pr.mode)+'</label>'+row('behavior',l.behavior)+cta('select',t('Use this profile','استفاده از نمایه'))+btn('quick'+i,icon('go')+t('Connect now','اتصال اکنون')):para(t('Requires a signed match on this platform. No launch or routing is enabled.','تطابق امضاشده در این پلتفرم لازم است. اجرا و مسیریابی فعال نیست.'))+btn('requests',l.requests))
}
function mapView(){
 const l=labels(),multi=route>=3,i=multi?pathIndex:0,missing=!valid()||i===failed,sample=v=>missing?'—':v
 const shape=(d,j)=>'<path d="'+d+'" stroke="'+(valid()&&(phase===3?j!==failed:i===j)?'var(--hot)':'currentColor')+'" opacity="'+(failed===j?'.25':!valid()?'.35':phase===3||i===j?'1':'.55')+'" stroke-width="4" '+(j?'stroke-dasharray="9 8"':'')+' fill="none"/>'
 const point=(x,y,name)=>'<circle cx="'+x+'" cy="'+y+'" r="13" fill="var(--surface)" stroke="var(--hot)" stroke-width="3"/><text x="'+x+'" y="'+(y<90?y-24:y+40)+'" text-anchor="middle">'+name+'</text>'
 let flow='<svg class="topology" viewBox="0 0 580 286" aria-hidden="true">'+shape(multi?'M65 136C170 136 160 60 290 60S410 136 505 136':'M65 136H505',0)+(multi?shape('M65 136C170 136 160 222 290 222S410 136 505 136',1):'')+point(65,136,t('Device','دستگاه'))+point(505,136,regions()[region])+(multi?point(290,60,'A · '+(failed===0?'—':val(lat())))+point(290,222,'B · '+(failed===1?'—':val(pathLatency(1)))):route===2?point(220,136,'A')+point(360,136,'B'):route?point(290,136,'A'):'')+'</svg>'
 const compare=line(t('Direct','مستقیم'),val(calcDirect()))+line(t('Selected route','مسیر انتخابی'),val(lat()))+line(t('Repair cap','سقف بازیابی'),multi?pct(limits[mode]):'—')
 return '<div class="routeGrid"><section><div class="plot"><div class="flex spread">'+state()+tag(t('Sample endpoint','مقصد آزمایشی'))+'</div>'+flow+
 (multi?'<div class="tabs">'+[t('Primary','اصلی'),standby?t('Standby','آماده‌به‌کار'):t('Second path','مسیر دوم')].map((x,j)=>btn('path'+j,bi(j?'B':'A')+' · '+(phase===4?t('Restoring','بازیابی'):failed===j?t('Failed','قطع'):phase===3?t('Active','فعال'):x),'','aria-pressed="'+(j===i)+'"')).join('')+'</div>':'')+
 '<div class="metrics">'+[t('Latency','تأخیر'),t('Jitter','نوسان'),t('Packet loss','اتلاف بسته')].map((x,j)=>'<div><small>'+x+'</small><b>'+sample([ms(multi?pathLatency(i):lat()),ms(i?5:3),pct(multi?(i?.4:.2):loss(route))][j])+'</b></div>').join('')+'</div></div>'+
 advice()+(phase===3?cta('restorePath',t('Restore failed path','بازیابی مسیر قطع‌شده')):'')+(multi?para((paired?t('Independent links · sample','اتصال‌های مستقل · نمونه'):t('Shared access link','اتصال ورودی مشترک'))+' · '+(!valid()?t('Unknown','نامشخص'):phase===3||slow?t('Degraded','افت کیفیت'):missing?t('Unavailable','دور از دسترس'):t('Healthy','سالم')))+line(t('Repair traffic','ترافیک بازیابی'),phase===2?pct(Math.min(4,limits[mode])):'—')+line(t('Recovered packets','بسته‌های بازیابی‌شده'),phase===2?n(repairs()):'—'):'')+compare+row('analysis',l.analysis)+row('history',l.history)+'</section><section>'+
 row('region',l.region,regions()[region])+head(t('Route type','نوع مسیر'))+routes().map((x,j)=>row('route'+j,x,val(estimate(j)),'',j===route)).join('')+
 row('mode',l.mode,multi?modes()[mode]:'—')+(multi?row('strategy',t('Path strategy','روش توزیع'),bi(standby?'Active–Passive':'Active–Active'))+row('pair',l.pair)+toggle('shield',t('MatchShield · lock exit','MatchShield · تثبیت خروجی')):'')+para(t('Matched demo endpoint, not game-server ping. Exit loss can end the session.','مقایسه تا مقصد آزمایشی است و پینگ سرور بازی نیست. قطع خروجی ممکن است اتصال را پایان دهد.'))+cta('home',t('Done','تمام'))+'</section></div>'
}
const section=x=>'<h3 class="group">'+x+'</h3>'
function content(){
 let l=labels(),links=(...items)=>items.map(k=>row(k,l[k])).join(''),pr=profile(chosen)
 switch(page){
 case 'games':return library()
 case 'game':return gamePage()+para(persisted?t('Preferences stay in this tab.','تنظیمات در همین زبانه می‌ماند.'):t('Storage unavailable. Reloading clears changes.','ذخیره‌سازی در دسترس نیست. با بارگذاری دوباره تغییرات پاک می‌شود.'))
 case 'requests':return para(t('Local draft only. Do not enter personal data.','فقط پیش‌نویس محلی است. اطلاعات شخصی وارد نکنید.'))+field('request',t('Official title','نام رسمی بازی'))+cta('requestnow',t('Save request','ذخیرهٔ درخواست'))+requests.map(x=>para(bi(x))).join('')
 case 'collections':return head(bi(chosen))+[...folders].map(([x,s],i)=>row('folder'+i,esc(x),n(s.size),'',s.has(chosen))).join('')+field('newgroup',t('Collection name','نام مجموعه'))+cta('make',t('Create & add','ساخت و افزودن'))
 case 'behavior':return head(bi(chosen))+para(t('Preview only. Requires a signed game match and prior consent.','پیش‌نمایش است. تطابق امضاشدهٔ بازی و اجازهٔ قبلی لازم است.'))+[t('Connect on game start','اتصال هنگام اجرای بازی'),t('Disconnect on exit','قطع اتصال با خروج از بازی'),t('Launch when connected','اجرای بازی پس از اتصال')].map((x,i)=>row('automation'+i,x,'','',pr[['auto','leave','open'][i]])).join('')+btn('simulate',t('Simulate game start','شبیه‌سازی شروع بازی'))
 case 'launch':return head(bi(game))+para(t('Launch simulation only. Requires an approved launcher.','فقط شبیه‌سازی است. اجرا به راه‌انداز تأییدشده نیاز دارد.'))+cta('runGame',launch?t('Simulate exit','شبیه‌سازی خروج'):t('Simulate launch','شبیه‌سازی اجرا'))
 case 'route':return mapView()
 case 'region':return btn('onlystars',icon('star')+t(showSaved?'All servers':'Saved servers',showSaved?'همهٔ سرورها':'سرورهای ذخیره‌شده'))+regions().map((x,i)=>showSaved&&!servers.has(i)?'':'<div class="line">'+btn('region'+i,'<span>'+flags[i]+' '+x+'<small>'+cityNames()[i]+' · '+(valid()?[recommend()?t('Recommended','پیشنهادی'):t('Available','در دسترس'),t('Available','در دسترس'),t('Busy','شلوغ'),t('Available','در دسترس')][i]:'—')+'</small></span><b>'+val(estimate(3,i))+'<small>'+t('Load ','بار ')+(valid()?pct([37,54,88,49][i]):'—')+'</small></b>','city','aria-pressed="'+(region===i)+'"')+switcher('server'+i,t('Save server','ذخیرهٔ سرور'),servers.has(i),'star')+'</div>').join('')+(showSaved&&!servers.size?para(t('No saved servers.','سروری ذخیره نشده است.')):'')+para(t('Illustrative city samples for Multipath. Disconnect before switching.','نمونهٔ چندمسیری برای شهرها. قبل از تغییر، اتصال را قطع کنید.'))
 case 'stats':return originalContent()
 case 'health':return (advice()||para(valid()?t('Low jitter in this sample. Compare again if the access network changes.','در این نمونه نوسان کم است. با تغییر شبکه دوباره مقایسه کنید.'):t('No current observations. Run diagnostics.','دادهٔ تازه نداریم. عیب‌یابی کنید.')))+metrics()+line(t('Direct baseline','مبنای مستقیم'),val(calcDirect()))+line(t('Route P95','صدک ۹۵ مسیر'),val(lat()+tail(route)))+line(t('Provider data','دادهٔ اپراتور'),tog.isp?t('Insufficient samples','دادهٔ ناکافی'):t('Off','خاموش'))+links('diag','analysis','ai')
 case 'ai':return para(t('Optional local example. No provider receives your game or network data.','نمونهٔ محلی و اختیاری است. داده‌های بازی یا شبکه برای ارائه‌دهنده ارسال نمی‌شود.'))+toggle('ai',t('Allow sample insights','اجازهٔ نمایش پیشنهاد نمونه'))+(tog.ai&&(!valid()||slow||phase===3)?advice()+links('route'):tog.ai&&valid()?head(t('Keep a second path ready','مسیر دوم را آماده نگه دارید'))+para(t('Moderate confidence. The sample has burst loss and limited history. One shared link cannot protect against an access outage.','اطمینان متوسط. نمونه اتلاف پیاپی دارد و سابقه کم است. دو مسیر روی یک اتصال از قطع شبکه جلوگیری نمی‌کنند.'))+links('route'):para(t('Automatic scoring remains available without AI.','ارزیابی خودکار بدون هوش مصنوعی هم در دسترس است.')))+links('privacy')
 case 'report':return originalContent()+line(t('Median','میانه'),ms(report.lat))+line(t('95th percentile','صدک ۹۵'),ms(report.lat+report.tail))+line(t('99th percentile','صدک ۹۹'),ms(report.lat+report.tail+7))+line(t('Interruptions','وقفه‌ها'),n(report.outages))+line(t('Recovered packets','بسته‌های بازیابی‌شده'),n(report.recovered))+line(t('Against direct','در مقایسه با مسیر مستقیم'),ms(Math.abs(report.diff))+' '+(report.diff>0?t('lower','کمتر'):report.diff<0?t('higher','بیشتر'):t('difference','اختلاف')))+para(t('Illustrative comparison only.','این مقایسه صرفاً نمونه است.'))
 case 'more':return links('account','region','health','ai','history','settings','alerts','service','support','artwork','welcome','scenario')
 case 'account':return !signed?originalContent():'<div class="member"><div class="flex spread">'+icon('account')+btn('edit',l.edit)+'</div>'+head(displayName?esc(displayName):t('Demo player','بازیکن آزمایشی'))+btn('sub',l.sub+' · '+n(days)+' '+t('days left','روز باقی مانده')+icon('next'))+'</div>'+links('payments','referrals','usage')+section(t('Access','دسترسی'))+links('devices','sessions','setup','privacy')+section(t('Help and updates','پشتیبانی و اطلاع‌رسانی'))+links('alerts','support','inbox','service')+btn('logout',t('Sign out','خروج از حساب'))
 case 'edit':return para(t('Use a fictional display name.','از نام نمایشی ساختگی استفاده کنید.'))+field('display',t('Display name','نام نمایشی'))+cta('rename',t('Save','ذخیره'))
 case 'receipt':{
 const bill=invoices[invoiceIndex]
 return !bill?originalContent():head(t('Payment approved · demo','پرداخت آزمایشی تأیید شد'))+line(t('Invoice','صورتحساب'),bi('RX-'+bill.id))+line(t('Plan length','مدت اشتراک'),n(bill.term)+t(' days',' روز'))+line(t('Total','مبلغ کل'),toman(bill.total))+line(t('Balance after payment','مانده پس از پرداخت'),n(bill.days)+t(' days',' روز'))+cta('home',l.home)
 }
 case 'payments':return (invoices.length?invoices.map((x,i)=>row('invoice'+i,bi('RX-'+x.id),toman(x.total),n(x.term)+' '+t('days','روز'))).join(''):para(t('No invoices yet.','هنوز صورتحسابی ندارید.')))+links('sub')
 case 'referrals':return head(bi('RX-DEMO'))+para(t('Invite a friend with this code. Rewards require a settled order.','دوستتان را با این کد دعوت کنید. پاداش پس از تسویهٔ سفارش ثبت می‌شود.'))+line(t('Earned credit','اعتبار دریافتی'),toman(0))+line(t('Pending','در انتظار'),n(1))
 case 'service':return ['RouterX',l.region,l.sub,l.support].map((x,i)=>line(x,phase===6||phase===8?t('Unknown','نامشخص'):phase===10&&!i?t('Unavailable','دور از دسترس'):t('Operational · demo','فعال · نمونه'))).join('')+links('diag')
 case 'inbox':return (tickets.length?tickets.map((x,i)=>row('thread'+i,bi('RX-'+(14+i)),t('Local draft','پیش‌نویس'))).join(''):para(t('No requests.','درخواستی ندارید.')))+links('support')
 case 'support':return originalContent()+links('inbox')
 case 'ticket':return head(bi('RX-'+(14+thread)))+para(t('Draft · nothing sent','پیش‌نویس · ارسال نشده'))+(tickets[thread]||[]).map(x=>para(esc(x))).join('')+field('reply',t('Follow up','پیگیری'))+btn('respond',t('Add reply','افزودن پاسخ'))+links('inbox')
 case 'setup':return para(t('In the real client the phone requests enrollment. Confirm the matching device before authorizing.','در برنامهٔ اصلی گوشی درخواست ثبت می‌دهد. پیش از تأیید، مشخصات دستگاه را بررسی کنید.'))+toggle('phone',t('Approve sample phone','تأیید گوشی نمونه'))+links('devices')
 case 'settings':return section(t('Appearance','ظاهر'))+row('lang',t('Language','زبان'),fa?'فارسی':'English')+row('theme',t('Theme','پوسته'),light?t('Light','روشن'):t('Dark','تیره'))+toggle('lite',t('Reduce motion','کاهش حرکت'))+artCredits()+toggle('noart',t('Text only','فقط متن'))+section(t('Gameplay','هنگام بازی'))+toggle('detect',t('Detect games','تشخیص بازی‌ها'))+toggle('gamepower',t('Low power during play','مصرف کمتر هنگام بازی'))+toggle('low',t('Lightweight graphics','گرافیک سبک'))+(android?toggle('power',t('Battery saver','ذخیرهٔ باتری')):section('Windows')+links('shortcuts','tray')+toggle('boot',t('Start with Windows','اجرا هنگام راه‌اندازی ویندوز'))+toggle('tray',t('Minimize to tray','انتقال به سینی سیستم')))+section(t('Permissions','مجوزها'))+links('privacy','alerts','scenario')
 case 'privacy':return btn('forget',t('Reset game preferences','بازنشانی تنظیمات بازی‌ها'))+toggle('ai',t('Allow sample insights','اجازهٔ نمایش پیشنهاد نمونه'))+originalContent()
 case 'shortcuts':return para(t('Connect or disconnect while the preview is focused.','وقتی پیش‌نمایش فعال است، اتصال را برقرار یا قطع کنید.'))+opts('key',['Alt + B','Alt + J',t('Off','خاموش')],shortcut)
 case 'tray':return para(propose())+head(bi(game))+para(state())+connect()+btn('mini',l.home+' · '+t('Mini','کوچک'))+btn('expand',t('Open full window','باز کردن پنجرهٔ کامل'))
 case 'artwork':return para(t('Local icons','نمادهای محلی')+' · '+n(catalog.filter(([name])=>artwork.get(name,'icon')).length))+(localOnly?para(t('Private device preview. Restart to refresh icons. No installation or routing approval is inferred.','پیش‌نمایش خصوصی دستگاه است. برای به‌روزرسانی نمادها دوباره باز کنید. نمایش نماد به معنی تأیید نصب یا مسیریابی نیست.')):android?para(t('Visible apps can use on-device icons. Other games keep their names.','نماد برنامه‌های قابل مشاهده از دستگاه خوانده می‌شود. بازی‌های دیگر با نام نمایش داده می‌شوند.')):para(t('The Factorio crash site is for this study only. Other images have separate licenses.','تصویر سقوط فکتوریو فقط برای پیش‌نمایش است. هر تصویر مجوز جداگانه دارد.'))+para(bi('Factorio © Wube Software Ltd')+' · <a href="https://www.factorio.com/" target="_blank" rel="noreferrer">Factorio</a>'))+toggle('noart',t('Text only','فقط متن'))
 case 'loading':return para(t('Checking the local sample catalog…','در حال بررسی فهرست محلی نمونه…'))
 case 'scenario':return originalContent()+row('scan',t('Loading','بارگذاری'))+row('empty',t('Empty library','کتابخانهٔ خالی'))+row('backupFail',t('Backup path failed','قطع مسیر پشتیبان'))+row('degrade',t('Route slower than direct','مسیر کندتر از اتصال مستقیم'))
 default:return originalContent()
 }
}
let invoiceIndex=0,thread=0,slow=false,scanTimer
function choose(x){
 const p=profile(x)
 if(game!==x){startedByGame=false;access=false;tog.allowed=false}
 game=chosen=x;route=p.route;region=p.region;mode=p.mode
}
function frameEvent(a,i,k){
 const change=(set,x)=>set.has(x)?set.delete(x):set.add(x)
 const value=id=>document.getElementById(id)?.value.trim().slice(0,80)||''
 const warn=()=>{msg=t('Disconnect before changing this setting.','ابتدا اتصال را قطع کنید.')}
 const done=()=>{draw();return true}
 const open=k=>{go(k);return true}



 if(a==='forget'){if(connected()){warn();return done()}profiles.clear();try{sessionStorage.removeItem(profileKey)}catch{persisted=false}if(!connected())choose(game);return open('home')}
 if(page==='consent'&&a!=='allow')startedByGame=false
 if(a==='current'||k==='game'){chosen=a==='current'?game:catalog[i][0];return open('game')}
 if(a==='select'||k==='quick'||k==='recent'){
 if(connected()){return open('stats')}
 choose(a==='select'?chosen:catalog[i][0])
 if(k==='quick'){act('connect');return true}
 return open('home')
 }
 if(a==='layout')listMode=!listMode
 else if(k==='pin'||k==='star')change(k==='pin'?pins:fav,catalog[i][0])
 else if(a==='resetfilters'){filter=genre=selection=0;query=''}
 else if(a==='make'){let x=value('newgroup');if(x){if(!folders.has(x))folders.set(x,new Set());folders.get(x).add(chosen);group=x;msg=t('Added','اضافه شد')}else msg=t('Name the collection.','نام مجموعه را بنویسید.')}
 else if(k==='folder')change([...folders.values()][i],chosen)
 else if(a==='requestnow'){let x=value('request');if(x)requests.unshift(x);else msg=t('Enter a title.','نام بازی را بنویسید.')}
 else if(a==='scan'){clearTimeout(scanTimer);go('loading');scanTimer=setTimeout(()=>{if(page==='loading'){filter=1;selection=genre=0;query='';back();if(page!=='games')go('games')}},900);return true}
 else if(a==='empty'){query='∅';filter=0;return open('games')}
 else if(k==='automation'){let x=['auto','leave','open'][i],p=profile(chosen);p[x]=!p[x];if(p.auto&&p.open)p[x==='auto'?'open':'auto']=false;storeProfile(chosen,p)}
 else if(a==='simulate'){if(profile(chosen).auto&&!connected()){choose(chosen);startedByGame=true;act('connect');return true}msg=t('Automatic connection is off or already active.','اتصال خودکار خاموش یا از قبل فعال است.')}
 else if(a==='runGame'){if(phase===2){launch=!launch;if(!launch&&profile(game).leave)stop()}return open('home')}
 else if(k==='path')pathIndex=i
 else if(a==='strategy'){if(connected())warn();else standby=!standby}
 else if(a==='onlystars')showSaved=!showSaved
 else if(k==='server')change(servers,i)
 else if(a==='rename'){if(value('display')){displayName=value('display');back();return true}msg=t('Enter a name.','نامی بنویسید.')}
 else if(a==='pay'&&signed){invoiceIndex=0;invoices.unshift({id:100+invoices.length,term:plan,total:amount(),days:days+plan});return false}
 else if(k==='invoice'){receipt=invoices[i].total;invoiceIndex=i;return open('receipt')}
 else if(a==='send'&&value('question')){thread=tickets.push([value('question')])-1;return open('ticket')}
 else if(a==='respond'){if(value('reply'))tickets[thread].push(value('reply'));else msg=t('Enter a reply.','پاسخ را بنویسید.')}
 else if(k==='thread'){thread=i;return open('ticket')}
 else if(a==='mini'||a==='expand'){mini=a==='mini';return open('home')}
 else if(k==='key')shortcut=i
 else if(a==='degrade'){stop();route=3;slow=true;diagnosed=false;alert=true;return open('stats')}
 else if(a==='clear'){recent=[];records=[]}
 else if(a==='acceptSlow'){act('connect');return true}
 else if(a==='backupFail'){act('case3');failed=pathIndex=1;return open('route')}
 else if(a==='restorePath'&&phase===3){
  phase=4
  timer=setTimeout(()=>{phase=2;failed=-1;draw()},1100)
  return done()
 }
 else if(a==='games'){chosen=game;return false}
 else return false
 return false
}
root.onchange=e=>{
 if(!e.target.matches('select'))return
 const id=e.target.id,j=Number(e.target.value)
 if(id==='sortBy')sortBy=j
 if(id==='genre')genre=j

 if(id==='group')group=[...folders.keys()][j]
 if(id==='homeRegion'||id==='homePolicy'){
 const p=profile(chosen);if(id==='homeRegion')p.region=j;else{p.mode=j;p.route=3}storeProfile(chosen,p)
 }
 selection=0;draw();document.getElementById(id)?.focus()
}
// The same endpoint and sample must back every comparison.
let failed=-1,startedByGame=false
const duration=s=>n(s)+t(s===1?' second':' seconds',' ثانیه')
const estimate=(r,city=region)=>[64,48,53,42,42][r]+delta[city]+(slow&&r?31:0)+(r>=3&&failed===0?8:0)
const pathLatency=i=>estimate(3)-(failed===0?8:0)+8*i
const tail=r=>[24,16,19,12,12][r]
const loss=r=>r>=3&&failed===0?.4:[1.3,.8,.5,.2,.2][r]
const jitter=()=>failed===0?5:3
const repairs=()=>route>=3&&limits[mode]&&phase===2?12:0
const recommend=()=>valid()&&!slow&&phase!==3&&route!==0
function advice(){
 if(phase===4)return para(t('Rechecking both paths…','در حال بررسی دوبارهٔ هر دو مسیر…'))
 if(!valid()&&page==='stats')return ''
 if(!valid())return para(t('No fresh comparison. Run diagnostics before choosing a route.','دادهٔ تازه‌ای برای مقایسه نداریم. پیش از انتخاب مسیر، عیب‌یابی کنید.'))+row('diag',labels().diag)
 if(phase===3)return para(failed===0?t('A failed. B carries traffic through the same exit.','مسیر A قطع شد. ترافیک از مسیر B با همان خروجی می‌گذرد.'):t('B failed. A is carrying traffic alone.','مسیر B قطع شد. ترافیک فقط از مسیر A می‌گذرد.'))
 if(slow&&page==='stats')return para(t('Direct has the lowest latency in this sample.','در این نمونه مسیر مستقیم کمترین تأخیر را دارد.'))
 if(slow)return para(t('Direct has the lowest latency in this sample.','در این نمونه مسیر مستقیم کمترین تأخیر را دارد.'))+line(routes()[0],ms(calcDirect()))+line(routes()[3],ms(estimate(3)))
 return ''
}
const profileKey='rx.frame.preferences.v1.'+(android?'android':'windows')
let persisted=true
function storeProfile(name,p){
 profiles.set(name,p)
 try{sessionStorage.setItem(profileKey,JSON.stringify([...profiles].map(([x,v])=>[catalog[findGame(x)][4],v])))}
 catch{persisted=false}
}
function restoreProfiles(){
 try{
  const raw=sessionStorage.getItem(profileKey)
  if(!raw||raw.length>256000)return
  const entries=JSON.parse(raw)
  if(!Array.isArray(entries)||entries.length>catalog.length)return
  const names=new Map(catalog.map(x=>[x[4],x[0]]))
  const index=(i,max)=>Number.isInteger(i)&&i>=0&&i<max
  for(const entry of entries){
   if(!Array.isArray(entry))continue
   const [id,p]=entry
   if(!names.has(id)||!p||!index(p.mode,6)||!index(p.region,4)||!index(p.route,5))continue
   const {mode,region,route,auto,leave,open}=p
   if(![auto,leave,open].every(x=>typeof x==='boolean')||auto&&open)continue
   profiles.set(names.get(id),{mode,region,route,auto,leave,open})
  }
  choose(game)
 }catch{persisted=false}
}
restoreProfiles()
