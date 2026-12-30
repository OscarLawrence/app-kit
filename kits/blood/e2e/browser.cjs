const assert = require('node:assert/strict')
const { createHash } = require('node:crypto')
const { createServer } = require('node:http')
const { readFile } = require('node:fs/promises')
const { resolve, extname, sep } = require('node:path')
const { test } = require('node:test')
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright')

const dist = resolve(__dirname, '../dist')
const mime = {
  '.js': 'text/javascript', '.html': 'text/html', '.wasm': 'application/wasm',
  '.webmanifest': 'application/manifest+json', '.png': 'image/png',
}

async function run(t, directory = dist) {
  let serve = async (file, data) => data
  const server = createServer(async (req, res) => {
    const pathname = new URL(req.url, 'http://localhost').pathname
    const file = resolve(directory, '.' + pathname.replace(/^\/copy\//, '/'))
    const target = file === directory ? resolve(file, 'index.html') : file
    try {
      if (!target.startsWith(directory + sep)) throw Error('Outside app')
      const data = await serve(target, await readFile(target), pathname)
      res.setHeader('content-type', mime[extname(target)] || 'application/octet-stream')
      res.setHeader('cache-control', 'no-store')
      res.end(data)
    } catch {
      res.writeHead(404).end()
    }
  })
  await new Promise((ok, fail) => server.listen(0, '127.0.0.1', ok).once('error', fail))
  t.after(() => new Promise(ok => server.close(ok)))
  const browser = await chromium.launch({ args: ['--disable-gpu'] })
  t.after(() => browser.close())
  const context = await browser.newContext({ viewport: { width: 390, height: 844 } })
  await context.addInitScript(() => {
    window.paintedText = new Set()
    const fillText = CanvasRenderingContext2D.prototype.fillText
    CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
      window.paintedText.add(text)
      return fillText.call(this, text, ...args)
    }
  })
  const url = `http://127.0.0.1:${server.address().port}/`
  return {
    context,
    async page(path = "") {
      const page = await context.newPage()
      page.setDefaultTimeout(5000)
      await page.goto(new URL(path, url).href)
      return page
    },
    intercept(handler) { serve = handler },
  }
}

// Change the page title the way a new build would, including its digests in the worker.
async function retitle(file, data, suffix) {
  const change = html => html.toString().replace('</title>', ` ${suffix}</title>`)
  if (file.endsWith('/index.html')) return change(data)
  if (!file.endsWith('/sw.js')) return data
  const digest = bytes => `sha256-${createHash('sha256').update(bytes).digest('base64')}`
  const html = await readFile(resolve(dist, 'index.html'))
  return data.toString().replaceAll(digest(html), digest(change(html)))
}

async function worker(page) {
  await page.waitForFunction(() =>
    navigator.serviceWorker.controller?.scriptURL === new URL('./sw.js', location.href).href)
}

test('web export offers installation and includes the component offline', async t => {
  const app = await run(t)
  await app.context.addInitScript(() => {
    window.addEventListener('beforeinstallprompt', event => event.stopImmediatePropagation())
  })
  const page = await app.page()
  await worker(page)
  const session = await app.context.newCDPSession(page)
  const { errors } = await session.send('Page.getAppManifest')
  assert.deepEqual(errors, [])
  const { installabilityErrors } = await session.send('Page.getInstallabilityErrors')
  assert.deepEqual(installabilityErrors.filter(({ errorId }) => errorId !== 'in-incognito'), [])
  const install = page.getByRole('button', { name: 'Install app' })
  await install.click()
  const guide = page.getByRole('dialog', { name: 'Install app' })
  await guide.getByText(/install icon in the address bar/).waitFor()
  await page.keyboard.press('Escape')
  await guide.waitFor({ state: 'hidden' })
  await app.context.setOffline(true)
  await page.reload()
  await install.waitFor()
  await page.evaluate(() => window.dispatchEvent(new Event('appinstalled')))
  await install.waitFor({ state: 'hidden' })
})

test('updated shell is available after consent', { timeout: 20000 }, async t => {
  const app = await run(t)
  const page = await app.page()
  await worker(page)
  app.intercept(async (file, data) => {
    const next = await retitle(file, data, 'updated')
    return file.endsWith('/sw.js') ? next.toString().replace(/const BUILD = '[a-f0-9]+'/,
      `const BUILD = '${'e'.repeat(64)}'`) : next
  })
  await page.evaluate(async () => (await navigator.serviceWorker.ready).update().then(() => true))
  await page.waitForFunction(async () => {
    const { versions } = await import('/versions.js')
    return (await versions(location.href)).length === 2
  })
  await page.getByRole('button', { name: 'Update now' }).waitFor()
  await page.reload()
  assert.doesNotMatch(await page.title(), / updated$/)
  await page.getByRole('button', { name: 'Update now' }).press('Enter')
  await page.waitForFunction(() => document.title.endsWith(' updated'))
})

test('a half-finished deployment is not installed', async t => {
  const app = await run(t)
  const page = await app.page()
  await worker(page)
  app.intercept((file, data) => {
    if (file.endsWith('/index.html')) return data.toString().replace('</title>', ' mixed</title>')
    if (file.endsWith('/sw.js')) return data.toString().replace(/const BUILD = '[a-f0-9]+'/,
      `const BUILD = '${'f'.repeat(64)}'`)
    return data
  })
  const state = await page.evaluate(async () => {
    const registration = await navigator.serviceWorker.ready
    return new Promise(done => {
      registration.addEventListener('updatefound', () => {
        const next = registration.installing
        next.addEventListener('statechange', () => done(next.state))
      }, { once: true })
      registration.update().catch(() => {})
    })
  })
  assert.equal(state, 'redundant')
  await page.reload()
  assert.doesNotMatch(await page.title(), / mixed$/)
  assert.equal(await page.getByRole('button', { name: 'Update now' }).count(), 0)
})

test('a nested copy has its own shell cache and checklist', async t => {
  const app = await run(t)
  const root = await app.page()
  await worker(root)
  await root.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await root.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  app.intercept((file, data, pathname) => pathname.startsWith('/copy/') ? retitle(file, data, 'copy') : data)
  const copy = await app.page('copy/')
  assert.match(await copy.title(), / copy$/)
  await worker(copy)
  await copy.getByRole('switch', { name: 'Write the notes', checked: false }).waitFor()
  await app.context.setOffline(true)
  await copy.reload()
  await root.reload()
  assert.match(await copy.title(), / copy$/)
  assert.doesNotMatch(await root.title(), / copy$/)
})

test('two tabs keep both changes', { timeout: 20000 }, async t => {
  const app = await run(t)
  const first = await app.page()
  const second = await app.page()
  await first.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await second.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  await second.getByRole('switch', { name: 'Check the layout' }).press('Space')
  await first.getByRole('switch', { name: 'Check the layout', checked: true }).waitFor()
  await first.reload()
  for (const name of ['Write the notes', 'Check the layout']) {
    assert.equal(await first.getByRole('switch', { name }).getAttribute('aria-checked'), 'true')
  }
})

const storageKey = page => `blood:${page.url()}:state`

test('a concurrent stale write is refused and can be retried', async t => {
  const app = await run(t)
  const first = await app.page()
  const second = await app.page()
  await first.evaluate(key => new Promise(ready => {
    navigator.locks.request(key, () => new Promise(release => {
      window.releaseWriteLock = release
      ready()
    }))
  }), storageKey(first))
  await first.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await second.getByRole('switch', { name: 'Check the layout' }).press('Space')
  await first.evaluate(() => window.releaseWriteLock())
  await first.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  const retry = second.getByRole('switch', { name: 'Check the layout', checked: false })
  await second.waitForFunction(() => Array.from(document.querySelectorAll('[role="switch"]'))
    .some(node => node.getAttribute('aria-label') === 'Check the layout' &&
      !node.disabled))
  await second.waitForFunction(() => window.paintedText.has('Storage changed. Try again.'))
  await retry.press('Space')
  await first.getByRole('switch', { name: 'Check the layout', checked: true }).waitFor()
})

test('full storage leaves the checklist unchanged', async t => {
  const app = await run(t)
  const page = await app.page()
  await page.setViewportSize({ width: 280, height: 700 })
  await page.evaluate(() => {
    Storage.prototype.setItem = () => { throw new DOMException('Full', 'QuotaExceededError') }
  })
  await page.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await page.getByRole('switch', { name: 'Write the notes', checked: false }).waitFor()
  await page.waitForFunction(() => [...window.paintedText].some(line => line.startsWith('Storage is full.')))
  assert.equal(await page.evaluate(key => localStorage.getItem(key), storageKey(page)), null)
  if (process.env.BLOOD_SCREENSHOTS) await page.screenshot({
    path: resolve(process.env.BLOOD_SCREENSHOTS, 'phone-full-storage.png'),
  })
})

test('damaged storage is kept', async t => {
  const app = await run(t)
  const page = await app.page()
  await page.evaluate(key => localStorage.setItem(key, 'damaged'), storageKey(page))
  await page.reload()
  await page.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await page.waitForFunction(() => window.paintedText.has('Storage is damaged. Data was kept.'))
  assert.equal(await page.evaluate(key => localStorage.getItem(key), storageKey(page)), 'damaged')
})

test('unreadable storage disables writes and reports the failure', async t => {
  const app = await run(t)
  await app.context.addInitScript(() => {
    Storage.prototype.getItem = () => { throw new DOMException('Denied', 'SecurityError') }
  })
  const page = await app.page()
  await page.waitForFunction(() => window.paintedText.has('Storage could not be read.'))
  assert.equal(await page.getByRole('switch', { name: 'Write the notes' }).isDisabled(), true)
})

test('checklist opens and saves offline', async t => {
  const app = await run(t)
  const page = await app.page()
  await worker(page)
  await app.context.setOffline(true)
  await page.reload()
  await page.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await page.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  await page.reload()
  await page.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
})

test('system theme switches while the checklist is open', async t => {
  const app = await run(t)
  const page = await app.page()
  const pixelMatches = light => {
    const [r, g, b] = document.querySelector('#back').getContext('2d').getImageData(4, 4, 1, 1).data
    const value = (r + g + b) / 3
    return light ? value > 200 : value < 60
  }
  await page.emulateMedia({ colorScheme: 'light' })
  await page.getByRole('switch', { name: 'Write the notes' }).waitFor()
  await page.waitForFunction(pixelMatches, true)
  const screenshots = process.env.BLOOD_SCREENSHOTS
  if (screenshots) await page.screenshot({ path: resolve(screenshots, 'phone-light.png') })
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.waitForFunction(pixelMatches, false)
  await page.setViewportSize({ width: 1200, height: 800 })
  await page.waitForFunction(() => document.querySelector('#back').width === 1200)
  if (screenshots) await page.screenshot({ path: resolve(screenshots, 'wide-dark.png') })
  const layout = await page.locator('#surface').evaluate(el => {
    const { top, bottom } = el.getBoundingClientRect()
    return { top, bottom, installBottom: document.querySelector('app-install').getBoundingClientRect().bottom }
  })
  assert.equal(layout.top, layout.installBottom)
  assert.equal(layout.bottom, 800)
})

test('German follows browser preferences and sets the page language', async t => {
  const app = await run(t)
  await app.context.addInitScript(() => {
    Object.defineProperty(navigator, 'languages', { configurable: true, value: ['fr', 'de-DE', 'en'] })
  })
  const page = await app.page()
  await page.getByRole('switch', { name: 'Layout prüfen' }).waitFor()
  assert.equal(await page.locator('html').getAttribute('lang'), 'de')
  await page.evaluate(() => {
    Object.defineProperty(navigator, 'languages', { value: ['en', 'de-DE'] })
    window.dispatchEvent(new Event('languagechange'))
  })
  await page.getByRole('switch', { name: 'Check the layout' }).waitFor()
  assert.equal(await page.locator('html').getAttribute('lang'), 'en')
})

test('backup round trip requires confirmation and rejects damaged files', async t => {
  const app = await run(t)
  const page = await app.page()
  const item = name => page.getByRole('switch', { name })
  const button = name => page.getByRole('button', { name })
  await item('Write the notes').press('Space')
  await page.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  const download = page.waitForEvent('download')
  await button('Download backup').press('Enter')
  const backup = await readFile(await (await download).path())
  assert.equal(JSON.parse(backup).data, '2:1000')
  await button('Clear all').press('Enter')
  await page.getByRole('switch', { name: 'Write the notes', checked: false }).waitFor()

  async function pick(buffer) {
    const chooser = page.waitForEvent('filechooser')
    await button('Choose backup').press('Enter')
    await (await chooser).setFiles({ name: 'backup.json', mimeType: 'application/json', buffer })
  }

  await pick(backup)
  await button('Replace checklist').waitFor()
  await page.getByRole('switch', { name: 'Write the notes', checked: false }).waitFor()
  await button('Cancel').press('Enter')
  await button('Replace checklist').waitFor({ state: 'hidden' })
  await pick(backup)
  await button('Replace checklist').press('Enter')
  await page.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()

  await pick(Buffer.from('{"version":1,"data":"damaged"}'))
  await page.waitForFunction(() => window.paintedText.has('This backup is invalid.'))
  await page.getByRole('switch', { name: 'Write the notes', checked: true }).waitFor()
  assert.equal(await button('Replace checklist').count(), 0)
})

test('wake lock follows the saved setting', async t => {
  const app = await run(t)
  await app.context.addInitScript(() => {
    window.wakeCalls = []
    Object.defineProperty(navigator, 'wakeLock', { value: {
      async request(type) {
        window.wakeCalls.push(type)
        return {
          released: false,
          async release() {
            this.released = true
            window.wakeCalls.push('release')
          },
        }
      },
    } })
  })
  const page = await app.page()
  const wake = page.getByRole('switch', { name: 'Keep screen on' })
  await wake.press('Space')
  await page.waitForFunction(() => window.wakeCalls.includes('screen'))
  await page.reload()
  await page.waitForFunction(() => window.wakeCalls.includes('screen'))
  await page.getByRole('switch', { name: 'Keep screen on', checked: true }).waitFor()
  await wake.press('Space')
  await page.waitForFunction(() => window.wakeCalls.includes('release'))
})
