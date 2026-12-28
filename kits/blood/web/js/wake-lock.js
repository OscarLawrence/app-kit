export function createWakeLock() {
  let wanted = false
  let lock
  let queue = Promise.resolve()

  async function sync() {
    if (!wanted) {
      await lock?.release()
      lock = undefined
    } else if (document.visibilityState === 'visible' && (!lock || lock.released)) {
      lock = await navigator.wakeLock.request('screen')
    }
  }

  const enqueue = () => { queue = queue.then(sync).catch(() => {}) }
  const supported = 'wakeLock' in navigator
  if (supported) document.addEventListener('visibilitychange', enqueue)
  return {
    supported,
    set(on) {
      if (!supported || wanted === on) return
      wanted = on
      enqueue()
    },
    close() {
      document.removeEventListener('visibilitychange', enqueue)
      wanted = false
      if (supported) enqueue()
    },
  }
}
