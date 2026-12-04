// Fixture API client for demo mode when wails runtime is not available
const isWailsAvailable = typeof window !== 'undefined' && window.wails !== undefined

// Mock data fixtures for browser mode
const mockData = {
  strataBands: [
    { id: 1, name: 'Documents', size: '12.4 GB', progress: 0.67 },
    { id: 2, name: 'Cache', size: '2.1 GB', progress: 0.33 },
    { id: 3, name: 'Logs', size: '850 MB', progress: 0.10 }
  ],
  packages: [
    { id: 1, name: 'firefox', version: '120.0', size: '1.2 GB', tier: 'safe' },
    { id: 2, name: 'chrome', version: '121.0', size: '1.5 GB', tier: 'probable' }
  ],
  systemStats: {
    cpu: { label: 'CPU', value: '45%', sparkline: [] },
    memory: { label: 'RAM', value: '67%', sparkline: [] },
    disk: { label: 'Disk', value: '32%', sparkline: [] }
  }
}

// Initialize store with real or mock data
let strataBands = isWailsAvailable ? window.wailsAPI.getStrataBands() : mockData.strataBands
let packages = isWailsAvailable ? window.wailsAPI.getPackages() : mockData.packages
let systemStats = isWailsAvailable ? window.wailsAPI.getSystemStats() : mockData.systemStats

import App from './App.svelte'

const app = new App({
  target: document.body,
  data: {
    strataBands,
    packages,
    systemStats
  }
})
