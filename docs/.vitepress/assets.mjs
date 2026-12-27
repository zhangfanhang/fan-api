import { copyFileSync, mkdirSync } from 'node:fs'
mkdirSync('public', { recursive: true })
copyFileSync('../web/public/logo.svg', 'public/logo.svg')
copyFileSync('../web/src/coast.svg', 'public/coast.svg')
