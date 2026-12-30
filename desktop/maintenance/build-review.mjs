// Standalone review with no remote resources, privileged bridge or server.
import {readFileSync,writeFileSync,mkdirSync} from 'node:fs'
import {createHash} from 'node:crypto'
const read=name=>readFileSync(new URL(name,import.meta.url),'utf8').replaceAll('\r\n','\n').trim()
const css=read('frame.css')
const policy=read('policy.mjs').replace(/^export function /gm,'function ')
const script=policy+'\n'+read('frame.mjs').replace(/^import .*?\n/,'')
const hash=source=>"'sha256-"+createHash('sha256').update(source).digest('base64')+"'"
const html=read('index.html')
 .replace("script-src 'self'",'script-src '+hash(script))
 .replace("style-src 'self'",'style-src '+hash(css))
 .replace('<link rel="stylesheet" href="frame.css">',()=>'<style>'+css+'</style>')
 .replace('<script type="module" src="frame.mjs"></script>',()=>'<script type="module">'+script+'</script>')
mkdirSync('setup-review',{recursive:true})
writeFileSync('setup-review/RouterX-Setup.html',html)
