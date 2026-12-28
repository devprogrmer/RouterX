import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Store only public license references, file identifiers and source links.
const names=[
 "Capsule_of_SCP_Secret_Laboratory_(library_600x900_2x).jpg",
 "Royal_Match_gameplay1.jpg",
 "Space_Engineers_2.jpg",
 "Space_Engineers_3.jpg",
 "Space_Engineers_4.jpg",
 "Space_Engineers_5.jpg",
 "Space_Engineers_6.jpg",
 "Space_Engineers_7.jpg",
 "Space_Engineers_8.jpg",
 "Space_Engineers_9.jpg",
 "Space_Engineers_12.jpg",
 "Space_Engineers_13.jpg",
 "Cossacks_3_screenshot_1.jpg",
 "Cossacks_3_screenshot_2.jpg",
 "Cossacks_3_screenshot_6.jpg",
 "EVE_Online_-_Caldari_Freighters.jpg",
 "The_four_playable_EVE_races_as_seen_during_character_creation.png",
 "Eve_Online_-_pod_in_space_(Trinity_Premium_graphics).jpg",
 "PodInSpaceAlongsideWreck.png",
 "Minecraft_-_1.14_villagers.jpg",
 "Minecraft_-_1.18_mountains.jpg",
 "Minecraft_-_Block_breaking_(Full_frame).png",
 "Minecraft_-_Block_breaking.jpg",
 "Minecraft_-_Deep_Dark.png",
 "Minecraft_-_End_city.jpg",
 "Minecraft_-_Frozen_ocean.jpg",
 "Minecraft_-_Jungle.jpg",
 "Minecraft_-_Lush_caves.jpg",
 "Minecraft_-_Piglins_bartering.jpg",
 "Minecraft_-_Stray.jpg",
 "Minecraft_-_Taiga.jpg",
 "Minecraft_Bedrock_Inventory_in_Creative_Mode.png",
 "Minecraft_Bedrock_Inventory.png",
 "Minecraft_Creeper_(Crop).png",
 "Minecraft_Creeper_2.png",
 "Minecraft_Creeper.png",
 "Minecraft_Enderman.png",
 "Minecraft_Pig.png",
 "Minecraft_Skeleton.png",
 "Minecraft_Spider.png",
 "Minecraft_Zombie.png",
 "Screenshot_of_a_player_mining_for_diamonds_in_Minecraft.png",
 "Xbox_Masterclass_Redstone_circuits_(cropped).png",
 "Xbox_Masterclass_Redstone_circuits.png",
 "Among_Us_hats_cosmetics.jpg",
 "Xbox_Masterclass_–_TIPS_y_consejos_para_ser_un_experto_en_Minecraft.webm",
 "Screenshot_from_the_Minecraft_Nether.png",
 "Minecraft_-_Husk.jpg"
]
const evidence={}
for(let i=0;i<names.length;i+=8){
 await wait(1800)
 const params=new URLSearchParams({action:'query',format:'json',formatversion:2,maxlag:5,titles:names.slice(i,i+8).map(n=>'File:'+n).join('|'),prop:'revisions|imageinfo',rvprop:'ids|content',rvslots:'main',iiprop:'url|sha1|extmetadata',iiextmetadatafilter:'LicenseShortName|LicenseUrl|Artist|Credit|Restrictions'})
 const r=await fetch('https://commons.wikimedia.org/w/api.php?'+params,{headers:{'User-Agent':'RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)'},signal:AbortSignal.timeout(25000)})
 if(!r.ok)throw Error('HTTP '+r.status)
 const data=await r.json()
 for(const page of data.query.pages){
  const revision=page.revisions?.[0]
  const txt=revision?.slots.main.content||''
  const info=page.imageinfo?.[0]
  const metadata=info?.extmetadata||{}
  evidence[page.title]={revision:revision?.revid,url:info?.descriptionurl,sha1:info?.sha1,license:metadata.LicenseShortName?.value,terms:metadata.LicenseUrl?.value,
   author:metadata.Artist?.value?.replace(/<[^>]*>/g,'').slice(0,200),
   sources:metadata.Credit?.value?.match(/https?:[^"<> ]+/g),
   references:txt.split('\n').filter(l=>/permissionOTRS|VRTS|OTRS|license ?review|licencereview|YouTubeReview|From YouTube|cc-by|GFDL|ticket=|extracted from|permission ?=|source ?=|author ?=/i.test(l)).map(l=>l.trim().slice(0,240)).slice(0,15)}
 }
 writeFileSync('source-review.json',JSON.stringify(evidence,null,2))
}
