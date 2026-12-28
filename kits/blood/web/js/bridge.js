// The kit uses one host event for changes that arrive outside an input handler.
export const HOST_CHANGED = 100

export function createBridge(changed) {
  const scope = new URL('./', location.href).href
  const key = `blood:${scope}:state`
  const encoder = new TextEncoder()
  const decoder = new TextDecoder('utf-8', { fatal: true })
  let memory
  let snapshot
  let result = 0

  const read = (ptr, len) => decoder.decode(new Uint8Array(memory.buffer, ptr >>> 0, len >>> 0))
  const onStorage = event => {
    if (event.storageArea === localStorage && (event.key === key || event.key === null)) changed()
  }
  window.addEventListener('storage', onStorage)

  return {
    attach(exports) { memory = exports.memory },
    close() { window.removeEventListener('storage', onStorage) },
    imports: { env: {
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
