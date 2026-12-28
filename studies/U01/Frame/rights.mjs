// Generate a row for every catalog entry. Unreviewed titles fail closed.
import {readFileSync as read, writeFileSync as write} from 'node:fs'
import {createHash} from 'node:crypto'
import assert from 'node:assert/strict'
const rows=JSON.parse(read('../../../control/registry/directory.json'))
const sources=JSON.parse(read('listing-review.json'))
const titleSources=JSON.parse(read('media-review.json'))
const publisherSources=JSON.parse(read('publisher-review.json'))
const sourceMap=new Map(sources.map(s=>[s.url,s]))
assert.equal(sourceMap.size,sources.length)
const permission=g=>{
 if(g.Name==='Warframe')return ['https://www.warframe.com/en/contentpolicy','Noncommercial fan content only under this policy. Obtain separate commercial rights.']
 if(g.Name==='EVE Online')return ['https://developers.eveonline.com/docs/services/image-server/','Object image service. No verified license for offline game branding or promotional covers.']
 const rules=[
 [/Bethesda Softworks/i,'https://bethesda.net/data/tos/en.html','Personal noncommercial service license. Obtain separate publishing rights for each title.'],
 [/Eugen Systems/i,'https://eugensystems.com/terms-of-use/','Personal service use. Reproduction and distribution need separate authorization.'],
 [/Team17/i,'https://www.team17.com/press-and-creator-hub','Press and creator kits. Verify specific title availability and obtain commercial app permission.'],
 [/Rebellion/i,'https://rebellion.com/press-contact/','Use the Marketing or Press enquiry channel for a kit and written license. No approval on file.'],
 [/Bohemia Interactive/i,'https://www.bohemia.net/en/community/game-content-usage-rules','Check title EULA and separately licensed content. Community sharing rules do not establish this grant.'],
 [/Bandai Namco Entertainment/i,'https://legal.bandainamcoent.co.jp/terms/?lang=en','Software terms provide no verified cover or brand license for this use. Confirm applicable regional rights holder.'],
 [/Capcom/i,'https://www.capcomusa.com/video-policy/','Video monetization exceptions do not establish in-app artwork permission.'],
 [/\bSEGA\b/i,'https://support.sega.com/hc/en-gb/articles/44194402112529-STREAMING-GUIDELINES','Streaming guidelines concern gameplay videos. Obtain an app-specific agreement covering third-party rights.'],
 [/Activision/i,'https://www.activision.com/en/legal/terms-of-use','No product-specific redistribution grant established.'],
 [/Paradox Interactive/i,'https://www.paradoxinteractive.com/contact','Press access on request. Commercial clearance unresolved.'],
 [/Xbox Game Studios/i,'https://www.xbox.com/en-US/Developers/Rules','Fan usage rules do not establish commercial app permission.'],
 [/Wube/i,'https://www.factorio.com/presskit','Website artwork invitation. Design study only. No commercial app grant inferred.'],
 [/Supercell/i,'https://supercell.com/en/fan-content-policy/','Fan policy, no commercial product clearance established.'],
 [/Epic Games/i,'https://legal.epicgames.com/epicgames/fan-art-policy','Personal fan use does not authorize this commercial use.'],
 [/Electronic Arts/i,'https://help.ea.com/en/articles/security-and-rules/ea-content-policy/','EA commercial use excluded under the fan policy.'],
 [/Riot Games/i,'https://www.riotgames.com/en/legal','No commercial game art permission established.'],
 [/Ubisoft/i,'https://www.ubisoft.com/legal/export/documents/en-US-termsofuse-4.0.pdf','General terms only. Obtain title-specific permission.'],
 [/Valve/i,'https://store.steampowered.com/legal/trademark_policy','Trademark reference, no artwork grant established.'],
 [/Mojang/i,'https://www.minecraft.net/en-us/usage-guidelines','Usage guidelines require scope review.'],
 [/Sandbox Interactive/i,'https://albiononline.com/terms_and_conditions','No commercial rights established from the general terms.']]
 return rules.find(([rx])=>rx.test(g.Publisher))?.slice(1)||['','Unresolved. Official listing lead only. Seek a rights-holder grant.']
}
const sha=path=>createHash('sha256').update(read(path)).digest('hex')
const raw=sha('/tmp/scene.png'),scene=sha('/tmp/scene.jpg'),tile=sha('/tmp/tile.jpg')
assert.equal(raw,'50663f44cc010078f1ab75fb26f9eae88e8b2cf1ce484da65673b398ab6ef0ec')
const slots=['background','landscape','portrait','logo','icon','alternate']
import {sources as deviceSources,widgetURL} from './sources.mjs'
import {offerId} from './widget-check.mjs'
const retired=new Set(['9050','2252570','562810','291480'])
const unlisted=new Set(['252950','271590'])
const displayed=new Set(JSON.parse(read('out/display-ids.json')))
const registry=rows.map((g,index)=>{
 const [policy,license]=permission(g)
 const allowed=g.Game==='factorio'&&g.Publisher==='Wube Software LTD.'
 const item={id:g.Game,title:g.Name,publisher:g.Publisher,developer:g.Developer,windows_listing:g.Windows,android_listing:g.Android,policy,license,press:g.Game==='albion-online'?'https://albiononline.com/presskit':g.Game==='factorio'?'https://www.factorio.com/presskit':'',commercial:'not cleared',redistribution:'do not redistribute standalone assets',fallback:'typography'}
 const src=deviceSources[index]
 assert.equal(src.id,g.Game)
 item.local_icon=[src.windows?'Windows Shell, explicit executable selection':'',src.pkg?'Android PackageManager, exact query '+src.pkg:''].filter(Boolean).join(' | ')
 const offer=offerId(src.app)
 item.store_offer=offer?'https://store.steampowered.com/app/'+offer+'/':''
 item.remote_display=displayed.has(offer)?widgetURL(offer):'No confirmed embed'
 item.online_status=unlisted.has(offer)?'Unlisted at publisher request. No matching capsule decoded. Verify future offer or request press rights.':
  retired.has(offer)?'No longer available on Steam. Obtain an edition-specific grant or use a local installed icon.':
  src.app?(displayed.has(offer)?'Steam web capsule only':'No matching capsule decoded for '+src.app+'. Confirm a purchasable offer for this edition or request publisher art.'):
  src.pkg&&!src.windows?'Google Play listing only. Consent and visible installation required for OS icon.':g.Game==='fortnite'?'Epic product tooling does not establish a third-party artwork grant.':'Riot developer registration and product review required for developer assets.'
 item.cache_scope='Native icon in private review only. No Steam asset cache. Wube study bytes only for Factorio.'
 item.title_search=Object.hasOwn(titleSources,g.Game)?'searched':'pending'
 item.media_lead=Object.hasOwn(titleSources,g.Game)?titleSources[g.Game]:''
 item.publisher_lead=Object.hasOwn(publisherSources,g.Publisher)?publisherSources[g.Publisher]:''
 item.publisher_review=Object.hasOwn(publisherSources,g.Publisher)?'searched, no commercial grant verified':'pending search'
 item.listing_review=[g.Windows,g.Android].filter(Boolean).map(url=>{
  const hit=sourceMap.get(url)
  return hit?.id===g.Game?hit.status+' · '+hit.title:'pending review'
 }).join(' | ')
 item.store_review=[
  g.Windows?.includes('store.steampowered.com')?'https://steamcommunity.com/dev/apiterms':g.Windows?policy||g.Windows:'',
  g.Android?'https://developers.google.com/android-publisher/api-ref/rest/v3/edits.images':''
 ].filter(Boolean).join(' | ')
 item.providers='https://api-docs.igdb.com/ | https://rawg.io/apidocs'
 item.blocker=policy?license:item.media_lead?'Title lead lacks a verified commercial redistribution license.':item.publisher_lead?'Publisher lead only. No verified asset match or title license.':'No verified press source beyond storefront research. No image license attached.'
 item.source_to_check=item.press||item.media_lead||item.publisher_lead||policy||g.Windows||g.Android
 if(!policy)item.license=item.blocker
 item.permission='Commercial display, local caching, resizing, offline bundling, territories, attribution, duration and revocation. Include trademark approval for logos and icons.'
 item.next_action=(policy?'Confirm policy applicability and request a per-title commercial grant from ':item.press||item.media_lead?'Verify edition and asset terms with ':item.publisher_lead?'Obtain the title media kit from ':'Identify the licensor via the listing for ')+(g.Publisher||g.Developer||g.Name)+' for '+g.Name+' on '+[g.Windows&&'Windows',g.Android&&'Android'].filter(Boolean).join(' and ')+'. Record written scope per slot before importing.'
 for(const kind of slots){
 const use=allowed&&['background','landscape'].includes(kind)
 item[kind]={status:use?'contextual study only':'unresolved',source:use?'https://cdn.factorio.com/assets/img/artwork/crash-site.png':'',commercial:false,redistribute:false,grant:null,license:use?'Wube contextual design study only':'no slot license established',reviewLead:item.source_to_check}
 if(use)Object.assign(item[kind],{sourceSha256:raw,renderSha256:kind==='background'?scene:tile,credit:'Factorio © Wube Software Ltd'})
 }
 return item
})
assert.equal(new Set(registry.map(x=>x.id)).size,rows.length)
assert.ok(rows.length>=500)
assert.equal(registry.filter(x=>x.background.source).length,1)
assert.ok(registry.every(x=>x.windows_listing||x.android_listing))
const summary={titles:rows.length,listings:sources.length,titleSearches:registry.filter(r=>r.title_search==='searched').length,mediaLeads:registry.filter(r=>r.media_lead).length,additionalLeads:registry.filter(r=>r.media_lead||r.publisher_lead||r.policy||r.press).length,publisherLabels:Object.keys(publisherSources).length,publisherLeads:registry.filter(r=>r.publisher_lead||r.policy||r.press).length,unreviewed:registry.filter(r=>r.listing_review.includes('pending')).length,studySlots:registry.flatMap(r=>Object.values(r)).filter(v=>v?.source).length,commercialGrants:0}
summary.remoteSteamCapsules=registry.filter(g=>g.remote_display.startsWith('https://')).length
summary.withoutConfirmedWebCapsule=rows.length-summary.remoteSteamCapsules
summary.standaloneCommercialTitles=registry.filter(g=>slots.some(slot=>g[slot].commercial&&g[slot].grant)).length
summary.windows=rows.filter(g=>g.Windows).length
summary.android=rows.filter(g=>g.Android).length
summary.shared=rows.filter(g=>g.Windows&&g.Android).map(g=>g.Game)
summary.commercialGrants=registry.flatMap(r=>slots.filter(k=>r[k].commercial&&r[k].grant)).length
summary.bySlot=Object.fromEntries(slots.map(k=>[k,{study:registry.filter(r=>r[k].source).length,unresolved:registry.filter(r=>!r[k].source).length}]))
summary.uniqueImages=new Set(registry.flatMap(r=>slots.map(k=>r[k].sourceSha256)).filter(Boolean)).size
assert.ok(registry.every(r=>r.source_to_check&&r.blocker&&r.permission&&r.next_action))
assert.equal(summary.unreviewed,0)
assert.equal(summary.titleSearches,rows.length)
assert.ok(registry.every(r=>!r.media_lead||new URL(r.media_lead).protocol==='https:'))
write('out/coverage.json',JSON.stringify(summary,null,2))
write('out/artwork.json',JSON.stringify(registry,null,2))
const csv=x=>'"'+String(x??'').replace(/^[=+@-]/,"'$&").replaceAll('"','""')+'"'
const header=Object.keys(registry[0])
write('out/artwork.csv','\ufeff'+header.join(',')+'\r\n'+registry.map(r=>header.map(k=>csv(typeof r[k]==='object'?r[k].status+' '+r[k].source:r[k])).join(',')).join('\r\n'))
console.log('Catalog entries',rows.length,'policy leads',registry.filter(x=>x.policy).length,'commercial grants',0,'Wube source SHA',raw)
