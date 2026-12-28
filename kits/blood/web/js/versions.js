// The oldest complete cache is in use until the person agrees to switch.
export const cacheName = (scope, build = '') => `blood-shell:${scope}#${build}`
export const completeMark = scope => new URL('./.shell-complete', scope).href

export async function versions(scope) {
  const names = (await caches.keys()).filter(name => name.startsWith(cacheName(scope)))
  const marks = await Promise.all(names.map(cacheName =>
    caches.match(completeMark(scope), { cacheName })))
  return names.filter((_, index) => marks[index])
}
