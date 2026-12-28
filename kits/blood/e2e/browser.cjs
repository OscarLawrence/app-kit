const assert = require('node:assert/strict')
const { createServer } = require('node:http')
const { readFile } = require('node:fs/promises')
const { resolve, extname, sep } = require('node:path')
const { test } = require('node:test')
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright')

const dist = resolve(__dirname, '../dist')
const mime = { '.js': 'text/javascript', '.html': 'text/html', '.wasm': 'application/wasm' }

async function run(t, directory = dist) {
  let serve = async (file, data) => data
  const server = createServer(async (req, res) => {
    const file = resolve(directory, '.' + new URL(req.url, 'http://localhost').pathname)
    const target = file === directory ? resolve(file, 'index.html') : file
    try {
      if (!target.startsWith(directory + sep)) throw Error('Outside app')
      const data = await serve(target, await readFile(target))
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
  const url = `http://127.0.0.1:${server.address().port}/`
  return {
    context,
    async page() {
      const page = await context.newPage()
      page.setDefaultTimeout(5000)
      await page.goto(url)
      return page
    },
    intercept(handler) { serve = handler },
  }
}

async function worker(page) {
  await page.evaluate(() => navigator.serviceWorker.ready.then(() => true))
  if (!await page.evaluate(() => Boolean(navigator.serviceWorker.controller))) await page.reload()
  await page.waitForFunction(() => navigator.serviceWorker.controller)
}

test('updated shell is available after consent', { timeout: 20000 }, async t => {
  const app = await run(t)
  const page = await app.page()
  await worker(page)
  app.intercept((file, data) => {
    if (file.endsWith('/index.html')) return data.toString().replace('</title>', ' updated</title>')
    if (file.endsWith('/sw.js')) return data.toString().replace(/const BUILD = '[a-f0-9]+'/,
      `const BUILD = '${'e'.repeat(64)}'`)
    return data
  })
  await page.evaluate(async () => (await navigator.serviceWorker.ready).update().then(() => true))
  await page.reload()
  assert.doesNotMatch(await page.title(), / updated$/)
  await page.getByRole('button', { name: 'Update now' }).press('Enter')
  await page.waitForFunction(() => document.title.endsWith(' updated'))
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

test('full storage leaves the checklist unchanged', async t => {
  const app = await run(t)
  const page = await app.page()
  await page.evaluate(() => {
    Storage.prototype.setItem = () => { throw new DOMException('Full', 'QuotaExceededError') }
  })
  await page.getByRole('switch', { name: 'Write the notes' }).press('Space')
  await page.getByRole('switch', { name: 'Write the notes', checked: false }).waitFor()
  assert.equal(await page.evaluate(key => localStorage.getItem(key), storageKey(page)), null)
})

test('damaged storage is kept', async t => {
  const app = await run(t)
  const page = await app.page()
  await page.evaluate(key => localStorage.setItem(key, 'damaged'), storageKey(page))
  await page.reload()
  await page.getByRole('switch', { name: 'Write the notes' }).press('Space')
  assert.equal(await page.evaluate(key => localStorage.getItem(key), storageKey(page)), 'damaged')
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
