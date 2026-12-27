// Independent WIN5 envelope producer for the isolated hosted portal test.
import {generateKeyPairSync,sign,constants,createHash} from 'node:crypto'
import {writeFileSync,mkdirSync} from 'node:fs'
import {join} from 'node:path'
if(process.env.GITHUB_ACTIONS!=='true'||process.env.RUNNER_ENVIRONMENT!=='github-hosted')throw Error('Hosted only')
const dir=join(process.argv[2],'releases')
mkdirSync(dir,{mode:0o700})
const store=(file,value)=>writeFileSync(join(dir,file),value,{flag:'wx',mode:0o600})
const trust={Channel:'hosted-lab',Floor:'20'}
function make(role,Version,Sequence){
 const {privateKey,publicKey}=generateKeyPairSync('rsa',{modulusLength:3072})
 trust[role]=Buffer.from(publicKey.export({format:'jwk'}).n,'base64url').toString('base64')
 const record={Channel:trust.Channel,Platform:'windows-x64',Version,Sequence,Expires:String(Math.floor(Date.now()/1000)+3600)}
 for(const field of ['InstallerHash','AppHash','ServiceHash']){
   const content=Buffer.from('disposable '+field+' '+Version)
   const digest=createHash('sha256').update(content).digest('hex')
   store(digest,content)
   record[field]=digest
 }
 const bytes=Buffer.from(['routerx-release-v1',role,...Object.values(record)].join('|'),'ascii')
 record.Signature=sign('sha256',bytes,{key:privateKey,padding:constants.RSA_PKCS1_PSS_PADDING,saltLength:32}).toString('base64')
 return record
}
store('21.json',JSON.stringify({Prior:make('recovery','1.0.0','20'),Next:make('update','1.1.0','21')}))
store('trust.json',JSON.stringify(trust))
