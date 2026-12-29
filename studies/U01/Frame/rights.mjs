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
 if(g.Game==='critical-ops')return ['https://criticalopsgame.com/fan-content-policy/','Section 1.4 excludes commercial fan content. Obtain Critical Force permission for game imagery even when a player licenses a screenshot.']
 if(g.Game==='the-finals')return ['https://www.embark-studios.com/press','Embark press and creator access does not establish a license for a GPN. A player screenshot lacks proof of publisher authorization.']
 if(g.Game==='warface-clutch')return ['https://commons.wikimedia.org/wiki/File:Warface_logo_2020.png','The logo description cites editorial identification. Confirm rights for the current edition and commercial offline distribution.']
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
const slots=['background','landscape','portrait','logo','icon','cover','alternate']
import {sources as deviceSources} from './sources.mjs'
export function register(imports){
const registry=rows.map((g,index)=>{
 const [policy,license]=permission(g)
 const allowed=g.Game==='factorio'&&g.Publisher==='Wube Software LTD.'
 const item={id:g.Game,title:g.Name,publisher:g.Publisher,developer:g.Developer,windows_listing:g.Windows,android_listing:g.Android,policy,license,press:g.Game==='albion-online'?'https://albiononline.com/presskit':g.Game==='factorio'?'https://www.factorio.com/presskit':'',commercial:'not cleared',redistribution:'do not redistribute standalone assets',fallback:'typography'}
 const src=deviceSources[index]
 assert.equal(src.id,g.Game)
 item.local_icon=[src.windows?'Windows Shell, explicit executable selection':'',src.pkg?'Android PackageManager, exact query '+src.pkg:''].filter(Boolean).join(' | ')
 item.download='unresolved'
 item.native_display='unresolved'
 item.local_cache='unresolved'
 item.cdn_redistribution='unresolved'
 item.study_only=allowed?'Wube contextual background and landscape rendition':'none'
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
 item.providers='https://api-docs.igdb.com/ | https://rawg.io/apidocs | https://www.mobygames.com/info/api/'
 item.provider_requirement=/Riot Games/i.test(g.Publisher)?'Riot developer registration, product review and game-specific rights.':/Supercell/i.test(g.Publisher)?'Commercial permission outside ordinary fan terms.':'Direct written asset permission or a verified open license. No API key alone resolves this.'
 item.identity_check=[g.Name,g.Publisher||g.Developer,g.Windows&&'Windows',g.Android&&'Android'].filter(Boolean).join(' / ')
 item.blocker=policy?license:item.media_lead?'Title lead lacks a verified commercial redistribution license.':item.publisher_lead?'Publisher lead only. No verified asset match or title license.':'No verified press source beyond storefront research. No image license attached.'
 item.source_to_check=item.press||item.media_lead||item.publisher_lead||policy||g.Windows||g.Android
 if(!policy)item.license=item.blocker
 item.permission='Commercial display, local caching, resizing, offline bundling, territories, attribution, duration and revocation. Include trademark approval for logos and icons.'
 item.next_action=(policy?'Confirm policy applicability and request a per-title commercial grant from ':item.press||item.media_lead?'Verify edition and asset terms with ':item.publisher_lead?'Obtain the title media kit from ':'Identify the licensor via the listing for ')+(g.Publisher||g.Developer||g.Name)+' for '+g.Name+' on '+[g.Windows&&'Windows',g.Android&&'Android'].filter(Boolean).join(' and ')+'. Record written scope per slot before importing.'
 for(const kind of slots){
 const use=allowed&&['background','landscape'].includes(kind)
 item[kind]={status:use?'contextual study only':'unresolved',source:use?'https://cdn.factorio.com/assets/img/artwork/crash-site.png':'',download:use?'contextual study only':false,nativeDisplay:false,cache:false,commercial:false,redistribute:false,grant:null,license:use?'Wube contextual design study only':'no slot license established',reviewLead:item.source_to_check}
 if(use)Object.assign(item[kind],{sourceSha256:raw,renderSha256:kind==='background'?scene:tile,credit:'Factorio © Wube Software Ltd'})
 }
 const acquired=imports.filter(x=>x.id===g.Game)
 const supplemental=acquired.filter(r=>!slots.includes(r.slot))
 assert.ok(supplemental.every(r=>/^extra-[1-9][0-9]?$/.test(r.slot)))
 item.supplemental_count=supplemental.length
 item.supplemental=supplemental.map(({slot,sha256,credit})=>({slot,sha256,credit}))
 for(const {slot,credit,sha256,avif} of acquired.filter(r=>slots.includes(r.slot))){
  item[slot]={status:'licensed image, terms apply',source:credit.url,sourceSha256:credit.digest,renderSha256:sha256,avifSha256:avif?.sha256,
   download:true,nativeDisplay:true,cache:true,commercial:true,redistribute:true,license:credit.license,grant:credit.url,credit:credit.author}
 }
 if(acquired.length){
  const scope=acquired.map(x=>x.slot).join(', ')
  const verbatim=acquired.some(x=>x.credit.verbatim)
  item.license=verbatim?'GFDL 1.2 or later. Original JPEGs with notices and full license.':'See per-image Creative Commons credits and license links.'
  item.provider_requirement='No key for listed licensed files. Obtain new permissions for other slots.'
  item.source_to_check=acquired[0].credit.url
  item.download=item.native_display=item.local_cache=item.cdn_redistribution=item.redistribution=item.commercial='Subject to individual file terms only for '+scope
  item.blocker=verbatim?'Unmodified images with full GNU FDL and copyright notices. Other assets require separate permission.':'Attribution, source links, notice of changes and applicable ShareAlike required. Trademark and unrelated asset permissions separate.'
  item.next_action='Check remaining slots and territorial brand use with '+(item.publisher||item.developer||item.title)+'. No endorsement or platform-specific screenshot claim.'
  item.permission=acquired.map(x=>x.slot+' '+x.credit.license).join(' | ')
  item.fallback='licensed imagery then typography'
 }
 item.offline_slots=acquired.filter(r=>slots.includes(r.slot)).map(x=>x.slot).join(', ')
 item.distinct_offline_sources=new Set(acquired.map(x=>x.credit.digest)).size
 item.windows_offline=!!g.Windows&&acquired.length>0
 item.android_offline=!!g.Android&&acquired.length>0
 item.offline_status=acquired.length?'partial':'typography only'
 item.outstanding_slots=slots.filter(k=>!item[k].commercial).join(', ')
 return item
})
assert.equal(new Set(registry.map(x=>x.id)).size,rows.length)
assert.ok(rows.length>=500)
assert.equal(registry.filter(x=>x.background.source).length,1+imports.filter(x=>x.slot==='background').length)
assert.ok(registry.every(x=>x.windows_listing||x.android_listing))
const summary={titles:rows.length,listings:sources.length,titleSearches:registry.filter(r=>r.title_search==='searched').length,mediaLeads:registry.filter(r=>r.media_lead).length,additionalLeads:registry.filter(r=>r.media_lead||r.publisher_lead||r.policy||r.press).length,publisherLabels:Object.keys(publisherSources).length,publisherLeads:registry.filter(r=>r.publisher_lead||r.policy||r.press).length,unreviewed:registry.filter(r=>r.listing_review.includes('pending')).length,studySlots:registry.flatMap(r=>Object.values(r)).filter(v=>v?.source).length,commercialGrants:0}
summary.commercialUnresolved=registry.filter(g=>g.native_display==='unresolved').length
summary.offlineStudyRenditions=summary.studySlots-imports.filter(r=>slots.includes(r.slot)).length
summary.titlesWithOpenSlots=registry.filter(g=>g.outstanding_slots).length
summary.offlineCommercialAssets=new Set(imports.map(x=>x.credit.digest)).size
summary.officialCovers=imports.filter(x=>x.slot==='cover'&&x.id==='rocket-league').length
summary.promoCovers=imports.filter(x=>x.slot==='cover'&&x.id==='war-robots').length
summary.officialLogos=imports.filter(x=>x.slot==='logo').length
summary.standaloneCommercialTitles=registry.filter(g=>slots.some(slot=>g[slot].commercial&&g[slot].grant)).length
summary.windows=rows.filter(g=>g.Windows).length
summary.android=rows.filter(g=>g.Android).length
summary.shared=rows.filter(g=>g.Windows&&g.Android).map(g=>g.Game)
summary.commercialGrants=registry.flatMap(r=>slots.filter(k=>r[k].commercial&&r[k].grant)).length
summary.bySlot=Object.fromEntries(slots.map(k=>[k,{study:registry.filter(r=>r[k].source&&!r[k].commercial).length,licensed:registry.filter(r=>r[k].commercial).length,unresolved:registry.filter(r=>!r[k].source).length}]))
summary.offline={
 titles:registry.filter(r=>r.distinct_offline_sources>0).length,
 fullyCovered:registry.filter(r=>!r.outstanding_slots).length,
 missingTitles:registry.filter(r=>!r.distinct_offline_sources).length,
 windows:registry.filter(r=>r.windows_offline).length,
 android:registry.filter(r=>r.android_offline).length,
 uniqueSources:summary.offlineCommercialAssets,
 supplemental:registry.reduce((n,r)=>n+r.supplemental_count,0),slots:summary.commercialGrants,missingSlots:registry.length*slots.length-summary.commercialGrants
}
assert.equal(summary.offline.titles,summary.standaloneCommercialTitles)
assert.equal(summary.offline.slots+summary.offline.supplemental,imports.length)
assert.equal(new Set(imports.map(r=>r.id+'/'+r.slot)).size,imports.length)
summary.uniqueImages=new Set([...imports.map(r=>r.credit.digest),raw]).size
assert.ok(registry.every(r=>r.source_to_check&&r.blocker&&r.permission&&r.next_action))
assert.ok(registry.filter(r=>!r.listing_review.includes('pending')).length>=500)
assert.ok(summary.titleSearches>=500)
assert.ok(registry.every(r=>!r.media_lead||new URL(r.media_lead).protocol==='https:'))
write('out/coverage.json',JSON.stringify(summary,null,2))
write('out/artwork.json',JSON.stringify(registry,null,2))
const csv=x=>'"'+String(x??'').replace(/^[=+@-]/,"'$&").replaceAll('"','""')+'"'
const header=Object.keys(registry[0]).filter(k=>k!=='supplemental')
write('out/artwork.csv','\ufeff'+header.join(',')+'\r\n'+registry.map(r=>header.map(k=>csv(typeof r[k]==='object'?r[k].status+' '+r[k].source:r[k])).join(',')).join('\r\n'))
const fields=['id','title','publisher','developer','windows_listing','android_listing','offline_status','windows_offline','android_offline','distinct_offline_sources','supplemental_count','offline_slots','identity_check','download','native_display','local_cache','cdn_redistribution','outstanding_slots','blocker','provider_requirement','source_to_check','next_action']
write('out/blockers.csv','\ufeff'+fields.join(',')+'\r\n'+registry.map(r=>fields.map(k=>csv(r[k])).join(',')).join('\r\n'))
console.log('Catalog entries',rows.length,'policy leads',registry.filter(x=>x.policy).length,'licensed slots',summary.commercialGrants,'Wube source SHA',raw)
}
