import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Only named Commons stills. No third-party markup, video or audio.
const files=[
 "Among_Us_skins_cosmetics.jpg",
 "Banana_cat_character_in_Among_Us.jpg",
 "Minecraft_Logo_(higher_quality).png",
 "Royal_Match_Level_1300_Bonus_Level.png",
 "Scorpion_Mortal_Kombat_X.png",
 "Sub-Zero_Mortal_Kombat_X.png",
 "Royal_Match_main.png"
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
