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
 ["minecraft","alternate","Screenshot_from_the_Minecraft_Nether.png","Xbox México","by/3.0"],
 ["among-us","alternate","Among_Us_skins_cosmetics.jpg","Innersloth","by/3.0"],
 ["among-us","portrait","Banana_cat_character_in_Among_Us.jpg","Innersloth","by/3.0"],
 ["royal-match","portrait","Royal_Match_Level_1300_Bonus_Level.png","Dream Games (source, individual author unspecified)","by-sa/4.0"],
 ["mortal-kombat-x","landscape","Scorpion_Mortal_Kombat_X.png","Mortal Kombat official channel","by/3.0"],
 ["mortal-kombat-x","alternate","Sub-Zero_Mortal_Kombat_X.png","Mortal Kombat official channel","by/3.0"],
 ["royal-match","alternate","Royal_Match_main.png","Dream Games (source, individual author unspecified)","by-sa/4.0"],
 ["age-of-empires-iv-anniversary-edition","alternate","Age_of_Empires_IV_Content_Editor_Interface_001.png","Age of Empires","by/3.0"],
 ["mortal-kombat-1","background","Sub-Zero_&_Sektor_MK1.jpg","Mortal Kombat official channel","by/3.0"],
 ["space-engineers","background","Space_Engineers_1.jpg","KEEN SWH LTD","by-sa/3.0"],
 ["space-engineers","landscape","Space_Engineers_10.jpg","KEEN SWH LTD","by-sa/3.0"],
 ["space-engineers","alternate","Space_Engineers_11.jpg","KEEN SWH LTD","by-sa/3.0"],
 ["age-of-empires-iii-definitive-edition","alternate","Age_of_Empires_III-_Definitive_Edition_-_Overview.webm","Age of Empires","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/2/21/Age_of_Empires_III-_Definitive_Edition_-_Overview.webm/1280px-Age_of_Empires_III-_Definitive_Edition_-_Overview.webm.jpg"],
 ["age-of-empires-ii-definitive-edition","alternate","Age_of_Empires_II-_Definitive_Edition_-_Available_Now.webm","Age of Empires","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/8/8a/Age_of_Empires_II-_Definitive_Edition_-_Available_Now.webm/1280px-Age_of_Empires_II-_Definitive_Edition_-_Available_Now.webm.jpg"],
 ["pubg-mobile","background","PUBG_MOBILE_-_Erangel's_New_Imagination_Plaza.webm","PUBG MOBILE","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/c/c8/PUBG_MOBILE_-_Erangel%27s_New_Imagination_Plaza.webm/1280px-PUBG_MOBILE_-_Erangel%27s_New_Imagination_Plaza.webm.jpg"],
 ["world-of-tanks","background","World_of_Tanks_-_\"I_AM\"_Light_Tank.webm","World of Tanks North America","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/3/3d/World_of_Tanks_-_%22I_AM%22_Light_Tank.webm/1280px-World_of_Tanks_-_%22I_AM%22_Light_Tank.webm.jpg"],
 ["age-of-empires-ii-definitive-edition","background","Age_of_Empires_II-_DE_-_October_Update_Preview.webm","Age of Empires","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/3/36/Age_of_Empires_II-_DE_-_October_Update_Preview.webm/1280px-Age_of_Empires_II-_DE_-_October_Update_Preview.webm.jpg"],
 ["street-fighter-6","background","Street_Fighter_6_-_Teaser_de_C.Viper.webm","Capcom France","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/b/b3/Street_Fighter_6_-_Teaser_de_C.Viper.webm/1280px-Street_Fighter_6_-_Teaser_de_C.Viper.webm.jpg"],
 ["street-fighter-6","alternate","Street_Fighter_6_-_Trailer_de_sortie_de_Sagat.webm","Capcom France","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/d/d9/Street_Fighter_6_-_Trailer_de_sortie_de_Sagat.webm/1280px-Street_Fighter_6_-_Trailer_de_sortie_de_Sagat.webm.jpg"],
 ["age-of-empires-iii-definitive-edition","background","Age_of_Empires_III-_DE_Overview-_The_Inca.webm","Age of Empires","by/3.0","https://thumb.wikimedia.org/wikipedia/commons/thumb/f/f1/Age_of_Empires_III-_DE_Overview-_The_Inca.webm/1280px-Age_of_Empires_III-_DE_Overview-_The_Inca.webm.jpg"]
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
 "2f9f032c64d8814de91fea2556ca471d1cef1459d36b8b522db6bca83f7ad167",
 "3f6832d341923d8f59606cefd6fd3a9aeba020d57192a1eb7379a527996aa89c",
 "4f57c3b51a6d48cf58107045e7b3a1697328bf0932bc1a0076cb7cf0b438fc01",
 "acb842c50837b07a00487584f051cd323b059dd17cbffb8202d1b2623377b428",
 "01ab2e8eb3a74a8abeb163a3f1ef7104d721a50b08df9a04b3e0c6d0ce66227f",
 "67e654e69696867494c9726f8ef626e138e3b32825e37dc7cf64043e81da4c06",
 "8949a66a72119962500d27b6d18fcade650eb480a2470f31e8c6fa5e7fab2e04",
 "a80ec846ccebbc775de0a079c18cdda52a4071c63fa08c90996ecab012a3a5d0",
 "24c0fff2c4c3e521ec91b44134dace2758fbee6f326a4cd54d6a5f4e39f968ed",
 "d28d0b7fc28cd71fe495235a63cbd18b63aed74c885f41c5c009d199c4d095e7",
 "7489efd026f132bb0c3972d5c0891d9650eb27ebdbf495a64dc606c31a19c6cf",
 "2eab63b736adfc1324ec4fa4bbbb48bba336ac773329c60b756118ee6e51efab",
 "5c8bd181f0849764744fcadb48b71e03f0936f7b2a31131777fbeb2ae90f9621",
 "05baf08cc3c78266e837c466f06a5cf39b4d8f9427d0928a12ab9b722e4e65d3",
 "1b5c78b53b71a726d48d0eb1fc4ec7d71b50b57db1c8184b4d438f463b0f2f30",
 "c97e176e98a81b1efcabba3bc0c77339ab6d4f0b3542505211eec4fd5b2ef26c",
 "29f8b8e09ba43073b14ba64423dd9c2cb156e34fe68d6875168f542dbe66f8df",
 "912df1f44b5ba254c3d89b7c2393b9a2fdde72338cfd386c6d1eeedee21990aa",
 "c51093f0ed1475776ba6015c97a018abdfb8ba59008d28d81f1b7f287f6a37ca",
 "616f4f340c77ff5a54bf482655bb03e3079bb9333831e936d593648e66b441d2"
]
const acquisitions=[]
for(const [id,slot,file,author,terms,still] of files){
 if(!titles.some(t=>t.Game===id))throw Error('Missing registry match')
 // Wikimedia uses MD5 path prefixes. Integrity is checked separately with SHA-256.
 const prefix=createHash('md5').update(file).digest('hex')
 const url=still||'https://upload.wikimedia.org/wikipedia/commons/'+prefix[0]+'/'+prefix.slice(0,2)+'/'+encodeURIComponent(file)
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
