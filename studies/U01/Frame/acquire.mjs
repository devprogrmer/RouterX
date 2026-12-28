import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {readFileSync as read,writeFileSync as write} from 'node:fs'
import {titles} from './sources.mjs'
const files=[
 ['eve-online','background','EVE_Online_-_Gallente_Frigate.jpg','CCP Games / Perplexing','by-sa/3.0'],
 ['eve-online','landscape','Eve_Online_-_Empyrean_Age_screenshot.jpg','CCP Games','by-sa/3.0'],
 ['eve-online','alternate','EVE_Combat.png','CCP Games','by-sa/3.0'],
 ['scp-secret-laboratory','background','Official_screenshot_of_SCP_Secret_Laboratory_(Ss_03e46947d30b54a531ac23232afb614fd0e7265c.jpg','Northwood Studios','by-sa/3.0'],
 ['scp-secret-laboratory','landscape','Official_screenshot_of_SCP_Secret_Laboratory_(Ss_76b264a002307f4b5b78b97078bb065eca7d209a.jpg','Northwood Studios','by-sa/3.0'],
 ['scp-secret-laboratory','logo','SCP_Secret_Laboratory_logo.png','Northwood Studios','by-sa/3.0'],
 ['minecraft','background','Screenshot_from_the_Minecraft_End.png','Xbox México','by/3.0'],
 ['factorio','alternate','Factorio_Space_Age_Gleba_Screenshot.jpg','Wube Software','by-sa/4.0']
]
export const sha=bytes=>createHash('sha256').update(bytes).digest('hex')
const acquisitions=[]
for(const [id,slot,file,author,terms] of files){
 if(!titles.some(t=>t.Game===id))throw Error('Missing registry match')
 // Wikimedia uses MD5 path prefixes. Integrity is checked separately with SHA-256.
 const prefix=createHash('md5').update(file).digest('hex')
 const url='https://upload.wikimedia.org/wikipedia/commons/'+prefix[0]+'/'+prefix.slice(0,2)+'/'+encodeURIComponent(file)
 const bytes=execFileSync('curl',['--max-filesize','12000000','-fsS','--max-time','35','--retry','2','-A','RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)',url],{maxBuffer:12000000})
 const digest=sha(bytes)
 console.log('Acquired',id,slot,digest,bytes.length)
 const path='/tmp/'+id+'-'+slot
 write(path,bytes)
 acquisitions.push({id,slot,file,author,license:'https://creativecommons.org/licenses/'+terms+'/',url:'https://commons.wikimedia.org/wiki/File:'+encodeURIComponent(file),path,digest})
}
write('/tmp/acquired.json',JSON.stringify(acquisitions))
