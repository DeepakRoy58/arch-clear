import './tokens.css'
import { mount } from 'svelte'
import App from './App.svelte'

try {
  mount(App, { target: document.getElementById('app') || document.body })
} catch (error) {
  const card = document.createElement('main')
  card.setAttribute('role', 'alert')
  card.style.cssText = 'max-width:680px;margin:10vh auto;padding:32px;border:1px solid var(--tier-risk);border-radius:16px;background:var(--tint-history-settings-top);color:var(--ink-text);font:14px system-ui,sans-serif'
  const heading = document.createElement('h1')
  heading.textContent = 'arch-clear could not start'
  const message = document.createElement('pre')
  message.style.whiteSpace = 'pre-wrap'
  message.textContent = error instanceof Error ? error.message : String(error)
  card.append(heading, message)
  document.body.replaceChildren(card)
  console.error(error)
}
