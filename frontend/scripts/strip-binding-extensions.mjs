#!/usr/bin/env node
/**
 * @file 去除 Wails 生成绑定代码（frontend/src/bindings）中 import / export 路径的脚本后缀
 *
 * 背景：`wails3 generate bindings -ts` 输出的 TS 绑定固定写成 `from './greetservice.js'`（ESM 风格），
 * 而本项目规范要求省略脚本后缀，交给 Vite / vue-tsc 按 resolve.extensions 推断。
 * 本脚本在 `wails3 generate bindings` 之后自动执行，保证生成物与 ESLint 规则
 * `local/no-import-file-extension` 一致（该规则负责兜底校验）。
 *
 * 用法：node scripts/strip-binding-extensions.mjs [--dry-run]
 */

import fs from 'node:fs'
import path from 'node:path'

/** 绑定目录（按脚本自身位置解析，任意工作目录下执行都安全） */
const BINDINGS_DIR = path.resolve(import.meta.dirname, '../src/bindings')

/** 需要处理的源码后缀 */
const SOURCE_FILE_EXTS = new Set(['.ts', '.tsx', '.js', '.jsx', '.mjs', '.cjs'])

/** 需要移除的脚本后缀 */
const SCRIPT_EXT_RE = /\.(?:ts|tsx|js|jsx|mjs|cjs|mts|cts)$/i

/**
 * 匹配导入路径字面量：
 * - `import x from './a.js'`
 * - `import type {} from '../a.js'`
 * - `export * from './a.js'`
 * - `import './a.js'`
 * - `import('./a.js')`
 */
const SPECIFIER_RE = /(\bfrom\s*|\bimport\s*(?:\(\s*)?)(['"])([^'"\n]+)\2/g

const dryRun = process.argv.includes('--dry-run')

/**
 * 递归遍历目录，返回所有源码文件路径
 * @param {string} dir 目录绝对路径
 * @returns {string[]} 文件绝对路径列表
 */
function walk(dir) {
  /** @type {string[]} */
  const files = []
  if (!fs.existsSync(dir)) {
    return files
  }
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      files.push(...walk(full))
    } else if (SOURCE_FILE_EXTS.has(path.extname(entry.name)) && !entry.name.endsWith('.d.ts')) {
      files.push(full)
    }
  }
  return files
}

/**
 * 移除单个文件中的脚本后缀
 * @param {string} file 文件绝对路径
 * @returns {boolean} 是否发生修改
 */
function stripFile(file) {
  const origin = fs.readFileSync(file, 'utf8')
  let changed = false

  const next = origin.replace(SPECIFIER_RE, (match, prefix, quote, specifier) => {
    // 仅处理相对路径，第三方包（如 @wailsio/runtime）保持原样
    if (!specifier.startsWith('.') && !specifier.startsWith('/')) {
      return match
    }
    const stripped = specifier.replace(SCRIPT_EXT_RE, '')
    if (stripped === specifier) {
      return match
    }
    changed = true
    return `${prefix}${quote}${stripped}${quote}`
  })

  if (changed && !dryRun) {
    fs.writeFileSync(file, next, 'utf8')
  }
  return changed
}

const files = walk(BINDINGS_DIR)
const changedFiles = files.filter(file => stripFile(file))

if (changedFiles.length === 0) {
  console.log(`[strip-binding-extensions] 无需处理：${files.length} 个文件均合规`)
} else {
  console.log(`[strip-binding-extensions] ${dryRun ? '待移除' : '已移除'} ${changedFiles.length} 个文件中的导入后缀：`)
  for (const file of changedFiles) {
    console.log(`  - ${path.relative(path.resolve(import.meta.dirname, '..'), file)}`)
  }
}
