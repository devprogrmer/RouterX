import assert from 'node:assert/strict'
import {readFileSync as read} from 'node:fs'
for(const os of ['Windows','Android']){
 const html=read('out/'+os+'Local.html','utf8')
 assert.ok(html.includes('creativecommons.org/licenses/'),'Missing offline artwork package and credit for '+os)
}
