import { versions } from './versions.js'

// The kit uses one host event for changes that arrive outside an input handler.
export const HOST_CHANGED = 100

export function createBridge(changed) {
  const scope = new URL('./', location.href).href
  const key = `blood:${scope}:state`
  const encoder = new TextEncoder()
  const decoder = new TextDecoder('utf-8', { fatal: true })
  const theme = matchMedia('(prefers-color-scheme: light)')
  theme.addEventListener('change', changed)
  let memory
  let snapshot
  let result = 0
  let updateReady = false
  let updateFailed = false
  let registration
  const checkUpdate = async () => {
    const ready = (await versions(scope)).length > 1
    if (ready !== updateReady) {
      updateReady = ready
      changed()
    }
  }
  const check = () => checkUpdate().catch(() => {})
  const follow = () => registration.installing?.addEventListener('statechange', check)
  const returned = () => {
    if (document.visibilityState === 'visible') {
      registration?.update().catch(() => {})
      check()
    }
  }
  const apply = async () => {
    const outdated = (await versions(scope)).slice(0, -1)
    // Delete oldest first so another client never sees an incomplete cache.
    for (const name of outdated) await caches.delete(name)
    location.reload()
  }

  const read = (ptr, len) => decoder.decode(new Uint8Array(memory.buffer, ptr >>> 0, len >>> 0))
  const onStorage = event => {
    if (event.storageArea === localStorage && (event.key === key || event.key === null)) changed()
  }
  window.addEventListener('storage', onStorage)

  return {
    attach(exports) { memory = exports.memory },
    start() {
      if (!('serviceWorker' in navigator) || !('caches' in window)) return
      navigator.serviceWorker.register('./sw.js', { type: 'module', updateViaCache: 'none' })
        .then(value => {
          registration = value
          registration.addEventListener('updatefound', follow)
          follow()
          document.addEventListener('visibilitychange', returned)
          check()
        }).catch(() => {})
    },
    close() {
      theme.removeEventListener('change', changed)
      window.removeEventListener('storage', onStorage)
      document.removeEventListener('visibilitychange', returned)
      registration?.removeEventListener('updatefound', follow)
      registration?.installing?.removeEventListener('statechange', check)
    },
    imports: { env: {
      host_light() { return Number(theme.matches) },
      host_update_ready() { return Number(updateReady) },
      host_update_failed() { return Number(updateFailed) },
      host_apply_update() {
        updateFailed = false
        apply().catch(() => {
          updateFailed = true
          changed()
        })
      },
      host_load_size() {
        try {
          const value = localStorage.getItem(key)
          snapshot = value === null ? null : encoder.encode(value)
          return snapshot ? snapshot.length : -1
        } catch {
          return -2
        }
      },
      host_load_bytes(ptr, capacity) {
        if (!snapshot || snapshot.length !== capacity) return 0
        new Uint8Array(memory.buffer, ptr >>> 0, capacity).set(snapshot)
        return capacity
      },
      host_save(expectedPtr, expectedLen, dataPtr, dataLen) {
        if (!navigator.locks || result !== 0) return 5
        const expected = expectedLen ? read(expectedPtr, expectedLen) : null
        const data = read(dataPtr, dataLen)
        navigator.locks.request(key, () => {
          try {
            if (localStorage.getItem(key) !== expected) return 4
            localStorage.setItem(key, data)
            return 2
          } catch (error) {
            return error.name === 'QuotaExceededError' ? 3 : 5
          }
        }).catch(() => 5).then(code => {
          result = code
          changed()
        })
        return 1
      },
      host_save_result() {
        const code = result
        result = 0
        return code
      },
    } },
  }
}
