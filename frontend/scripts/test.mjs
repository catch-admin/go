import { spawnSync } from 'node:child_process'
import { globSync } from 'node:fs'

// 保持 frontend 为工作目录，让宿主和插件共用 tsx、路径别名和语言包。
const files = globSync(['tests/*.test.mjs', '../plugins/*/{web,tests}/**/*.test.mjs'], {
  exclude: (name) => ['node_modules', 'dist', 'dist-ssr', 'coverage'].includes(name)
})
const result = spawnSync(
  process.execPath,
  [
    '--experimental-test-module-mocks',
    '--import',
    'tsx',
    '--import',
    './tests/catalogs.mjs',
    '--test',
    ...process.argv.slice(2),
    ...files.sort()
  ],
  { stdio: 'inherit' }
)
if (result.error) throw result.error
process.exitCode = result.status ?? 1
