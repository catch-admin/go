// Node runs the TypeScript helpers without Vite's import.meta.glob transform.
import { globSync, readFileSync } from 'node:fs'
import { mock } from 'node:test'

const catalogs = Object.fromEntries(
  globSync('../plugins/*/lang/*.json').map((path) => [path, JSON.parse(readFileSync(path, 'utf8'))])
)
mock.module('../src/locales/catalogs.ts', { namedExports: { catalogs } })
