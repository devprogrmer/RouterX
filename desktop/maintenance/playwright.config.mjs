import {defineConfig} from '@playwright/test'
export default defineConfig({
 testDir:'.',testMatch:'review.spec.mjs',workers:1,timeout:60000,
 use:{channel:'msedge',baseURL:'http://127.0.0.1:4174',reducedMotion:'reduce'},
 webServer:{command:'python -m http.server 4174 --bind 127.0.0.1 --directory ..',
 url:'http://127.0.0.1:4174/maintenance/'}
})
