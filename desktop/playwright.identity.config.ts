import {defineConfig} from '@playwright/test'
import browser from './playwright.quick.config'

export default defineConfig({...browser,testDir:'./identity',retries:0,
  outputDir:'identity-results',timeout:45000,
  use:{...browser.use,trace:'off',screenshot:'off',video:'off'}
})
