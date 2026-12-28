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
 ['factorio','alternate','Factorio_Space_Age_Gleba_Screenshot.jpg','Wube Software','by-sa/4.0'],
 ['rocket-league','cover','Rocket_League_coverart.jpg','Psyonix Studios','by-sa/4.0'],
 ['rocket-league','logo','Rocket_League_logo.svg','Psyonix, Inc.','by-sa/4.0'],
 ['age-of-empires-iv-anniversary-edition','background','Offizielle_Concept_Art_von_Age_of_Empires_IV.png','Age of Empires','by/3.0'],
 ['war-robots','cover','War_Robots_cover_art.jpg','War Robots [WR]','by/3.0'],
 ['war-robots','logo','War_Robots_logo.png','War Robots [WR]','by/3.0'],
 ['cossacks-3','background','Cossacks_3_screenshot_5.jpg','GSC Game World','GFDL'],
 ['cossacks-3','landscape','Cossacks_3_screenshot_3.jpg','GSC Game World','GFDL'],
 ['cossacks-3','alternate','Cossacks_3_screenshot_4.jpg','GSC Game World','GFDL'],
 ['pubg-mobile','logo','PUBG_Mobile_simple_logo_black.png','PUBG MOBILE · Krafton / Level Infinite / LightSpeed Studios','by/3.0'],
 ["minecraft","portrait","Minecraft_-_Husk.jpg","Xbox México","by/3.0"],
 ["minecraft","alternate","Screenshot_from_the_Minecraft_Nether.png","Xbox México","by/3.0"]
]
export const sha=bytes=>createHash('sha256').update(bytes).digest('hex')
const expected=[
 "f54afd58f33ac5df957dada621e6ac48090aa40b98a9509d2bb7a87907c86d6a",
 "2bba66f489c0d59b17535549c46304486bad5df07b7640156a55a4a94f5dc946",
 "1e03af4e9961888e6f23fc2b0cd2fad84f11519636ce084ec8e22b2a657fc642",
 "20df2dcc011cfffd6cefbea93df534cb507930da74beaea85a5baa9b3464d28b",
 "c2dafb2754c4c8270c1c895be0cfb244b40e71cc898ca4912eaa80ac3dbf8d15",
 "52b6f356920a0f2e03e42b0285a9149ec9bc82465da89715489af9f17f72d37b",
 "5b9e75e6c19803b8b70250f3c4b1686d3a7d56e0b58ccce476843a50e97b8ffa",
 "2ec62177d3f24d3ce291d913b2c27a5c4430fbc5efbfd8bd41868a460f100cdd",
 "90896a7ff60d6008661753f18c925aa0fcd9b76eaaf58e230c95ae3ec15581d6",
 "a29bc2741dc1fcf00f47b8a09c787a3222b3e32c5de2e6ffe3b4be8c9a4af406",
 "6a4705e8d42cad67233cc0e6a82e66e7a7c68c66359aebeb8aaa4a69e64000e5",
 "3057941fc1fdab1f5a6924e50aed1f3937b4734e831bb4386a46e892c2c7f0f5",
 "007ab902beb19cec1ea5f4349784796d5bdc705ef7f17d000e63f1925416dacd",
 "c7dd2bcc8af20e3d7f55e86d1feddba029a969d88d2b18f3a5a207ad7a1f6b74",
 "d4c531d59d26554d8d656304a680b58eb3c2963c330358418cd24728f38d28a0",
 "91ce404e2db0dd41ce3b5957f2a8adb4c1ddd124350cc84f41a624925b0f0b6e",
 "aeeda85d25cd0d9169255e35ede89c3c55abf6b909e8cff7c4b467248c580952",
 "fdac5685285775fcd4166fca66304ba38ff5aba4cbca84d7e181617fdc5cbd91",
 "2f9f032c64d8814de91fea2556ca471d1cef1459d36b8b522db6bca83f7ad167"
]
const acquisitions=[]
for(const [id,slot,file,author,terms] of files){
 if(!titles.some(t=>t.Game===id))throw Error('Missing registry match')
 // Wikimedia uses MD5 path prefixes. Integrity is checked separately with SHA-256.
 const prefix=createHash('md5').update(file).digest('hex')
 const url='https://upload.wikimedia.org/wikipedia/commons/'+prefix[0]+'/'+prefix.slice(0,2)+'/'+encodeURIComponent(file)
 await new Promise(resolve=>setTimeout(resolve,1300))
 const bytes=execFileSync('curl',['--max-filesize','12000000','-fsS','--max-time','35','--retry','2','-A','RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)',url],{maxBuffer:12000000})
 const digest=sha(bytes)
 if(digest!==expected[acquisitions.length])throw Error('Source changed: '+id+' '+slot)
 console.log('Acquired',id,slot,digest,bytes.length)
 const path='/tmp/'+id+'-'+slot
 write(path,bytes)
 acquisitions.push({id,slot,file,author,license:terms==='GFDL'?'https://www.gnu.org/licenses/fdl-1.3.html':'https://creativecommons.org/licenses/'+terms+'/',url:'https://commons.wikimedia.org/wiki/File:'+encodeURIComponent(file),path,digest})
}
write('/tmp/acquired.json',JSON.stringify(acquisitions))
