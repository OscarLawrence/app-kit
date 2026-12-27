/**
 * Every build has its own cache. The oldest complete one is the version the person uses. A newer one
 * waits next to it until they agree, even if they close the app in between. The scope in the name
 * separates apps that share an origin.
 */
export const cacheName = (scope: string, build: string): string => `${scope}#${build}`;

/** Written after all files, because a download can be interrupted. */
export const completeMark = (scope: string): string => `${scope}complete`;

/** Names of all complete versions, oldest first, which is the order `caches.keys()` guarantees. */
export async function versions(scope: string): Promise<string[]> {
  const names = (await caches.keys()).filter((name) => name.startsWith(cacheName(scope, "")));
  const marks = await Promise.all(
    names.map((name) => caches.match(completeMark(scope), { cacheName: name })),
  );
  return names.filter((_, index) => marks[index]);
}
