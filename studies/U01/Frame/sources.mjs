// Public registry references only. Never read a user's device here.
import {readFileSync as read} from 'node:fs'
import assert from 'node:assert/strict'
export const titles=JSON.parse(read('../../../control/registry/directory.json'))
export const sources=titles.map(g=>{
 const app=/^https:\/\/store\.steampowered\.com\/app\/([1-9]\d*)\/?$/.exec(g.Windows)?.[1]||null
 const pkg=g.Android?new URL(g.Android).searchParams.get('id'):null
 if(g.Android)assert.ok(g.Android.startsWith('https://play.google.com/store/apps/details?')&&/^[a-zA-Z][\w]*(\.[\w]+)+$/.test(pkg))
 assert.match(g.Game,/^[a-z0-9_-]+$/i)
 return {id:g.Game,name:g.Name,windows:!!g.Windows,pkg,app}
})
export const widgets=sources.filter(x=>x.app)
assert.equal(widgets.length,412)
assert.equal(new Set(sources.filter(x=>x.pkg).map(x=>x.pkg)).size,89)
assert.equal(new Set(sources.map(x=>x.id)).size,500)
export const widgetURL=app=>'https://store.steampowered.com/widget/'+app+'/'
