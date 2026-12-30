import {defineConfig} from '@playwright/test'
import desktop from './playwright.config'

// Only the isolated Linux feedback job uses Playwright's pinned Chromium.
// Windows qualification continues to run the original Edge configuration.
export default defineConfig({...desktop, use: {...desktop.use, channel: undefined, browserName: 'chromium'}})
