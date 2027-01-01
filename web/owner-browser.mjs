import {chromium,expect} from '@playwright/test'
import {readFileSync} from 'node:fs'

const [origin,name,password,permit,replacement,invitation]=JSON.parse(readFileSync(0,'utf8'))
const browser=await chromium.launch({channel:'chrome'})
const checkpoint=()=>process.stdout.write('.')
try {
  const page=await browser.newPage({ignoreHTTPSErrors:true})
  page.setDefaultTimeout(8000)
  await page.route('**/*',route=>new URL(route.request().url()).origin===origin?route.continue():route.abort())
  const cdp=await page.context().newCDPSession(page)
  await cdp.send('WebAuthn.enable')
  const add=()=>cdp.send('WebAuthn.addVirtualAuthenticator',{options:{
    protocol:'ctap2',transport:'usb',hasUserVerification:true,isUserVerified:true,
    hasResidentKey:true,automaticPresenceSimulation:true
  }})
  const click=name=>page.getByRole('button',{name,exact:true}).click()
  const fill=(key,value)=>page.locator('input[name="'+key+'"]').fill(value)
  const first=await add()
  if(invitation){
    await cdp.send('WebAuthn.addCredential',{...first,credential:{
      ...invitation,rpId:'localhost',isResidentCredential:true,signCount:20
    }})
    await page.goto(origin+'/#staff-identity')
    await click('English')
    await fill('Name',name)
    await fill('Password',password)
    await click('Sign in')
    await page.getByText('Privileged invitations',{exact:true}).click()
    await click('Load invitation history')
    await expect(page.getByText(/Publishing · Pending/)).toBeVisible()
    checkpoint()
    await click('Accept with personal key')
    await expect(page.getByRole('button',{name:'Register primary key',exact:true})).toBeVisible()
    await cdp.send('WebAuthn.removeVirtualAuthenticator',first)
    const primary=await add()
    await click('Register primary key')
    await click('Test primary key')
    await click('I will store my backup separately')
    checkpoint()
    await cdp.send('WebAuthn.removeVirtualAuthenticator',primary)
    await add()
    await click('Register device-bound backup')
    await click('Test backup and complete enrollment')
    await expect(page.locator('input[name=Password]')).toBeVisible()
    checkpoint()
  }else{
  if(replacement){
    await page.goto(origin+'/#owner-recovery')
    await expect(page.locator('html')).toHaveAttribute('dir','rtl')
    await expect(page.locator('#owner-title')).toHaveText('دریافت شناسهٔ تطبیق')
    await click('English')
    await click('Get pairing reference')
    const reference=await page.locator('aside code').innerText()
    expect(reference).toMatch(/^[a-f0-9]{64}$/)
    checkpoint()
    const reviewer=await browser.newPage({ignoreHTTPSErrors:true})
    reviewer.setDefaultTimeout(8000)
    await reviewer.route('**/*',route=>new URL(route.request().url()).origin===origin?route.continue():route.abort())
    const device=await reviewer.context().newCDPSession(reviewer)
    await device.send('WebAuthn.enable')
    const {authenticatorId}=await device.send('WebAuthn.addVirtualAuthenticator',{options:{
      protocol:'ctap2',transport:'usb',hasUserVerification:true,isUserVerified:true,
      hasResidentKey:true,automaticPresenceSimulation:true
    }})
    await device.send('WebAuthn.addCredential',{authenticatorId,credential:{
      ...replacement.credential,rpId:'localhost',isResidentCredential:true,signCount:20
    }})
    await reviewer.goto(origin+'/#identity-review')
    await reviewer.getByRole('button',{name:'English',exact:true}).click()
    await reviewer.locator('input[name=Name]').fill('replacement-officer')
    await reviewer.locator('input[name=Password]').fill(replacement.password)
    await reviewer.getByRole('button',{name:'Sign in',exact:true}).click()
    await reviewer.getByText('In-person identity review',{exact:true}).click()
    await reviewer.getByLabel('Case ID',{exact:true}).fill(reference)
    checkpoint()
    reviewer.once('dialog',dialog=>dialog.accept())
    await reviewer.getByRole('button',{name:/I verified the owner/}).click()
    await expect(reviewer.getByText('Action recorded.',{exact:true})).toBeVisible()
    await reviewer.close()
    checkpoint()
    await fill('Password',password)
    await click('Set new password')
  }else{
    await page.goto(origin+'/#owner-setup')
    await expect(page.locator('html')).toHaveAttribute('dir','rtl')
    await expect(page.locator('#owner-title')).toHaveText('بررسی مجوز کنسول')
    await click('English')
    checkpoint()
    await fill('Name',name)
    await fill('Password',password)
    await fill('Permit',permit)
    await click('Check console permit')
  }
  await click('Register primary passkey')
  await click('Test primary passkey')
  await page.getByRole('checkbox').check()
  checkpoint()
  await cdp.send('WebAuthn.removeVirtualAuthenticator',first)
  await add()
  await click('Confirm separate storage')
  await click('Register backup passkey')
  await click('Test backup passkey')
  await expect(page.locator('#owner-title')).toHaveText('Both passkeys are active')
  checkpoint()
  if(replacement){
    await expect(page.getByText('Sign in again with your new password and key.',{exact:true})).toBeVisible()
    expect((await page.context().cookies()).some(c=>c.name==='__Host-rx'||c.name==='__Host-rx-replacement')).toBe(false)
  }
  await page.getByRole('link',{name:'Return to sign in'}).click()
  await fill('Name',name)
  await fill('Password',password)
  await click('Sign in')
  await page.getByText('Passkeys and sessions',{exact:true}).click()
  await click('Show status')
  const revoke=page.getByRole('button',{name:'Revoke key',exact:true})
  await expect(revoke).toHaveCount(2)
  await expect(revoke.first()).toBeDisabled()
  await expect(revoke.last()).toBeDisabled()
  checkpoint()
  }
} finally {
  await browser.close()
}
