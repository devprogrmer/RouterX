import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {writeFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
// Only named Commons stills. No third-party markup, video or audio.
const files=[
 "Logo_Age_of_Empires_II_Definitive_Edition.png",
 "GUI_während_Spiel_Age_of_Empires_II_Definitive_Edition.png",
 "Age_of_Empires_III_-_Definitive_Edition,_ausgebautes_Dorf.png",
 "Age_of_Empires_III_-_Definitive_Edition,_ein_befestigtes_Fort.png",
 "GUI_während_Spiel_Age_of_Empires_IV.png",
 "Minecraft_-_Husk.jpg",
 "Screenshot_from_the_Minecraft_Nether.png",
 "Halo_MCC_banner.jpg",
 "Halo_4_gameplay.jpg",
 "Halo_4_-_Master_Chief.jpg"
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
