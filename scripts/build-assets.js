import { cp, mkdir, readdir, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const projectRoot = fileURLToPath(new URL('../', import.meta.url))
const distDir = path.join(projectRoot, 'dist')

await rm(distDir, { recursive: true, force: true })
await mkdir(distDir, { recursive: true })

for (const sourceDir of ['site', 'registry']) {
  const source = path.join(projectRoot, sourceDir)
  for (const entry of await readdir(source)) {
    await cp(path.join(source, entry), path.join(distDir, entry), { recursive: true })
  }
}
