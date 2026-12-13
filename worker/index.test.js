import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

import app from './index.js'

const assetsDir = fileURLToPath(new URL('../dist/', import.meta.url))

function assetBinding() {
  const requests = []
  return {
    requests,
    ASSETS: {
      async fetch(request) {
        const pathname = new URL(request.url).pathname
        requests.push(pathname)
        try {
          const data = await readFile(path.join(assetsDir, pathname.slice(1)))
          const type = pathname.endsWith('.html') ? 'text/html' : pathname.endsWith('.css') ? 'text/css' : 'application/json'
          return new Response(data, {
            headers: { 'content-type': type },
          })
        } catch {
          return new Response('Not found', { status: 404 })
        }
      },
    },
  }
}

test('serves the index, manifest, and IR from registry assets', async () => {
  const env = assetBinding()
  for (const pathname of ['/index.json', '/git/manifest.json', '/git/ir.json']) {
    const response = await app.fetch(new Request(`https://example.com${pathname}`), env)
    assert.equal(response.status, 200, pathname)
    assert.match(response.headers.get('content-type'), /application\/json/)
    assert.deepEqual(await response.json(), JSON.parse(await readFile(path.join(assetsDir, pathname.slice(1)))))
  }
  assert.deepEqual(env.requests, ['/index.json', '/git/manifest.json', '/git/ir.json'])
})

test('rejects unsupported routes and invalid package names', async () => {
  const env = assetBinding()
  for (const pathname of ['/git/other.json', '/-bad/ir.json', '/Git/ir.json']) {
    const response = await app.fetch(new Request(`https://example.com${pathname}`), env)
    assert.equal(response.status, 404)
  }
  assert.deepEqual(env.requests, [])
})

test('serves the site on the main domain while keeping the registry root as API only', async () => {
  const env = assetBinding()
  const home = await app.fetch(new Request('https://unicli.varun.win/'), env)
  assert.equal(home.status, 200)
  assert.match(home.headers.get('content-type'), /text\/html/)
  assert.match(await home.text(), /The command line,/)

  const download = await app.fetch(new Request('https://unicli.varun.win/download'), env)
  assert.equal(download.status, 200)
  const html = await download.text()
  for (const os of ['Windows', 'Linux', 'macOS']) assert.match(html, new RegExp(os))
  assert.match(html, /Prebuilt binaries are not published yet/)

  const css = await app.fetch(new Request('https://unicli.varun.win/site.css'), env)
  assert.equal(css.status, 200)
  assert.match(css.headers.get('content-type'), /text\/css/)

  const registryRoot = await app.fetch(new Request('https://registry.unicli.varun.win/'), env)
  assert.equal(registryRoot.status, 404)
  assert.deepEqual(env.requests, ['/index.html', '/download.html', '/site.css'])
})
