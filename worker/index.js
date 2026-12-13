import { Hono } from 'hono'

const app = new Hono()

const serveRegistryFile = (c) => c.env.ASSETS.fetch(c.req.raw)
const isSiteHost = (c) => ['unicli.varun.win', 'localhost', '127.0.0.1'].includes(new URL(c.req.url).hostname)
const serveSiteFile = (c, pathname) => {
  const url = new URL(c.req.url)
  url.pathname = pathname
  url.search = ''
  return c.env.ASSETS.fetch(new Request(url, c.req.raw))
}

app.get('/', (c) => isSiteHost(c) ? serveSiteFile(c, '/index.html') : c.json({ error: 'Not found' }, 404))
app.get('/download', (c) => isSiteHost(c) ? serveSiteFile(c, '/download.html') : c.json({ error: 'Not found' }, 404))
app.get('/site.css', (c) => isSiteHost(c) ? serveSiteFile(c, '/site.css') : c.json({ error: 'Not found' }, 404))

app.get('/index.json', serveRegistryFile)

for (const filename of ['manifest.json', 'ir.json']) {
  app.get(`/:name/${filename}`, (c) => {
    if (!/^[a-z0-9][a-z0-9_-]*$/.test(c.req.param('name'))) {
      return c.json({ error: 'Package not found' }, 404)
    }
    return serveRegistryFile(c)
  })
}

app.notFound((c) => c.json({ error: 'Not found' }, 404))

export default app
