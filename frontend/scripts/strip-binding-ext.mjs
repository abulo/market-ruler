/**
 * Wails 的绑定生成器会给相对/别名导入统一加 `.js` 后缀（见 wails
 * internal/generator/render/functions.go 的 fixext），以保证 tsc 产出的 ESM
 * 可以直接在 Node/浏览器里运行。本项目用 Vite/Rolldown 打包，不需要后缀，
 * 因此在生成后统一去掉。
 *
 * 用法：node scripts/strip-binding-ext.mjs [目标目录]
 * 默认目标：../src/bindings
 */
import { readdir, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const target = path.resolve(here, '..', process.argv[2] ?? 'src/bindings')

// 只处理相对路径与 @/ 别名，且只去掉 .js
const SPECIFIER = /((?:from|import)\s*\(?\s*)(['"])((?:\.\.?\/|@\/)[^'"]*?)\.js\2/g

async function* walk(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      yield* walk(full)
    } else if (entry.isFile() && /\.(ts|tsx|js|mjs|vue)$/.test(entry.name)) {
      yield full
    }
  }
}

let changed = 0
for await (const file of walk(target)) {
  const source = await readFile(file, 'utf8')
  const next = source.replace(SPECIFIER, '$1$2$3$2')
  if (next !== source) {
    await writeFile(file, next)
    changed++
  }
}

console.log(`[strip-binding-ext] ${changed} file(s) updated in ${path.relative(process.cwd(), target) || target}`)