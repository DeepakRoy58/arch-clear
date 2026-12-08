import { writable } from 'svelte/store'

// Mirrors the notifications preference so the toast layer reacts at once.
export const notifications = writable(true)
