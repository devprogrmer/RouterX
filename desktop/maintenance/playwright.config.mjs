import {defineConfig} from '@playwright/test'
export default defineConfig({
 testDir:'.',testMatch:'review.spec.mjs',workers:1,timeout:60000,
 use:{channel:'msedge',reducedMotion:'reduce'}
})
