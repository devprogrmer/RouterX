// Invoke from the Frame directory with a private JSON job file.
// The trusted operator workstation supplies its own key paths, never the draft.
import {readFileSync as read,writeFileSync as write} from 'node:fs'
import {createPrivateKey,createPublicKey} from 'node:crypto'
import {upload,approve,publish} from './operator.mjs'
const json=path=>JSON.parse(read(path,'utf8'))
const config=json(process.argv[2])
const key=createPrivateKey(read(config.privateKey))
const publicKey=path=>createPublicKey(read(path))
const save=value=>write(config.output,JSON.stringify(value,null,2),{flag:'wx',mode:0o600})
switch(config.action){
 case 'upload':
  save(upload(read(config.input),json(config.grant),config.staging,key))
  break
 case 'approve':
  save(approve(json(config.draft),publicKey(config.operator),key))
  break
 case 'publish':
  publish(config.approvals.map(json),config.version,config.until,config.staging,config.origin,
   publicKey(config.operator),publicKey(config.reviewer),key)
  break
 default:throw Error('Unknown artwork action')
}
