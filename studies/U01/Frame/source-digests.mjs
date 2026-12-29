import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Only named Commons stills. No third-party markup, video or audio.
const files=[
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
 "Among_Us_hats_cosmetics.jpg"
]
const results={}
for(const file of files){
 await wait(1500)
 const prefix=createHash('md5').update(file).digest('hex')
 const url='https://upload.wikimedia.org/wikipedia/commons/'+prefix[0]+'/'+prefix.slice(0,2)+'/'+encodeURIComponent(file)
 try{
  const bytes=execFileSync('curl',['--max-filesize','16000000','-fsS','--max-time','35','--retry','2','-A','RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)',url],{maxBuffer:16000000})
  results[file]=createHash('sha256').update(bytes).digest('hex')
 }catch{results[file]=null;process.exitCode=1}
 console.log(file,results[file])
 writeFileSync('source-digests.json',JSON.stringify(results,null,2))
}
