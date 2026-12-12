import {defineConfig} from '@playwright/test'
export default defineConfig({testDir:'./tests',workers:1,use:{channel:'msedge',baseURL:'http://127.0.0.1:4173',viewport:{width:1100,height:720}},webServer:{command:'npx vite preview --host 127.0.0.1',url:'http://127.0.0.1:4173'}})
