import {test} from 'node:test'
import assert from 'node:assert/strict'
import {plan, removal, outcome} from './policy.mjs'
const installed = {profile:'standard',installed:true,spaceOK:true,trusted:true,playing:false,consent:true}
const fresh = {...installed, installed:false}
test('installer checks consent, disk, profile and concurrent state', () => {
  assert.equal(plan('install', fresh),'request')
  assert.equal(plan('install', installed),'inventory')
  for (const [field,value,reason] of [['trusted',false,'untrusted'],['spaceOK',false,'space'],
    ['consent',false,'confirm'],['playing',true,'defer'],['playing',undefined,'defer'],
    ['profile','native','coordinator'],['profile','other','unsupported'],['busy',true,'defer']])
    assert.equal(plan('install',{...fresh,[field]:value}),reason)
  assert.throws(()=>plan('shell',fresh))
  assert.equal(outcome('install',{complete:true}),'checking')
})
test('uninstaller preserves identity and requires separate erasure consent',()=>{
  assert.deepEqual(removal('remove',installed),{stopOwnedService:true,removeOwnedDriver:false,
    resetPreferences:false,preserveDeviceIdentity:true})
  assert.throws(()=>removal('remove',installed,true))
  assert.throws(()=>removal('reset',installed))
  assert.throws(()=>removal('remove',{...installed,playing:true}))
  assert.equal(removal('reset',{...installed,eraseConsent:true}).stopOwnedService,false)
  assert.equal(removal('remove',{...installed,profile:'native',coordinator:true}).removeOwnedDriver,true)
  const clean={verified:true,complete:true,ownedResidue:false,networkRestored:true}
  assert.equal(outcome('remove',clean),'done')
  for (const bad of [{ownedResidue:true},{networkRestored:false}])
    assert.equal(outcome('remove',{...clean,...bad}),'recover')
})
test('repair-recovery distinguishes interruption, reboot, rollback and health',()=>{
  for (const action of ['install','repair','update','remove','reset'])
    assert.equal(plan(action,{...installed,pending:true}),'recover')
  assert.equal(plan('repair',installed),'request')
  assert.equal(plan('update',{...installed,playing:true}),'defer')
  assert.equal(outcome('repair',{failed:true}),'recover')
  assert.equal(outcome('update',{failed:true,restored:true}),'restored')
  assert.equal(outcome('repair',{reboot:true}),'restart')
  assert.equal(outcome('repair',{verified:true,complete:true}),'done')
})
