// https://eslint.nodejs.cn/docs/latest/use/configure/configuration-files

import globals from 'globals'
import js from '@eslint/js'
import vue from 'eslint-plugin-vue'
import tseslint from 'typescript-eslint'
import prettier from 'eslint-plugin-prettier'
import path from 'node:path'

// ----------------------------------------------------------------------------
// 本地自定义 ESLint 规则（内联插件，无额外依赖，均支持 `eslint --fix` 自动修复）
// ----------------------------------------------------------------------------

/** 默认需要移除的代码文件后缀（.json 通常保留显式写法，见配置里的 ignore） */
const DEFAULT_EXTENSIONS = ['ts', 'tsx', 'js', 'jsx', 'mjs', 'cjs', 'mts', 'cts', 'vue']

/**
 * 读取字符串字面量的引号字符，用于修复时保持原有引号风格
 * @param {string} raw 字面量源码文本（含引号）
 * @returns {string} 引号字符，默认单引号
 */
function getQuote(raw) {
  const first = raw?.[0]
  return first === '"' || first === "'" ? first : "'"
}

/**
 * 规则：import / export / 动态 import 的路径中不包含文件后缀
 *
 * 选项（第一个参数为对象）：
 * - extensions: string[] 需要移除的后缀列表，默认见 DEFAULT_EXTENSIONS
 * - ignore: string[] 需要保留的后缀列表，优先于 extensions
 */
const noImportFileExtension = {
  meta: {
    type: 'suggestion',
    docs: {
      description: '统一 import / export 路径风格：不允许包含文件后缀（如 .ts、.js、.vue）',
      recommended: true,
    },
    fixable: 'code',
    schema: [
      {
        type: 'object',
        properties: {
          extensions: { type: 'array', items: { type: 'string' } },
          ignore: { type: 'array', items: { type: 'string' } },
        },
        additionalProperties: false,
      },
    ],
    messages: {
      unexpected: '导入路径 "{{source}}" 不应包含文件后缀 ".{{ext}}"，请移除以保持统一规范。',
    },
  },

  /**
   * 创建规则
   * @param {import('eslint').Rule.RuleContext} context ESLint 规则上下文
   * @returns {import('eslint').Rule.RuleListener} 规则监听器
   */
  create(context) {
    const options = context.options[0] ?? {}
    const extensions = (options.extensions ?? DEFAULT_EXTENSIONS).map(ext => ext.replace(/^\./, ''))
    const ignore = (options.ignore ?? []).map(ext => ext.replace(/^\./, ''))
    const extPattern = new RegExp(`\\.(${extensions.join('|')})$`, 'i')

    /**
     * 校验并上报一个路径节点
     * @param {import('estree').Node | null | undefined} node 字符串字面量节点
     * @returns {void}
     */
    function check(node) {
      if (!node || node.type !== 'Literal' || typeof node.value !== 'string') {
        return
      }

      const source = node.value
      const matched = source.match(extPattern)
      if (!matched) {
        return
      }

      const ext = matched[1].toLowerCase()
      if (ignore.includes(ext)) {
        return
      }

      context.report({
        node,
        messageId: 'unexpected',
        data: { source, ext },
        fix(fixer) {
          // 仅删除末尾的 `.ext`，路径与引号风格保持不变
          const fixedValue = source.slice(0, source.length - ext.length - 1)
          const quote = getQuote(node.raw)
          return fixer.replaceText(node, `${quote}${fixedValue}${quote}`)
        },
      })
    }

    return {
      ImportDeclaration: node => check(node.source),
      ExportNamedDeclaration: node => check(node.source),
      ExportAllDeclaration: node => check(node.source),
      ImportExpression: node => check(node.source),
      // 兼容以 CallExpression 形式解析出来的动态 import()
      CallExpression: node => {
        if (node.callee.type === 'Import') {
          check(node.arguments[0])
        }
      },
      // 兼容 `type X = import('./types.ts').Y` 形式
      TSImportType: node => {
        if (node.argument?.type === 'TSLiteralType') {
          check(node.argument.literal)
        }
      },
    }
  },
}

/**
 * 规则：位于 src 目录内的相对路径导入，统一改写为 `@/` 别名导入
 *
 * 选项（第一个参数为对象）：
 * - alias: string 别名前缀，默认 `@`
 * - srcDir: string src 目录绝对路径（由 eslint.config.js 传入）
 *
 * 仅对解析后落在 srcDir 内的相对路径生效；指向 src 之外的相对路径保持原样。
 */
const preferAliasImport = {
  meta: {
    type: 'suggestion',
    docs: {
      description: '统一使用别名（@/）导入 src 内部模块，避免深层相对路径',
      recommended: true,
    },
    fixable: 'code',
    schema: [
      {
        type: 'object',
        properties: {
          alias: { type: 'string' },
          srcDir: { type: 'string' },
        },
        additionalProperties: false,
      },
    ],
    messages: {
      preferAlias: '相对路径 "{{source}}" 应改用别名导入：{{suggestion}}',
    },
  },

  /**
   * 创建规则
   * @param {import('eslint').Rule.RuleContext} context ESLint 规则上下文
   * @returns {import('eslint').Rule.RuleListener} 规则监听器
   */
  create(context) {
    const options = context.options[0] ?? {}
    const alias = options.alias ?? '@'
    const srcDir = options.srcDir
    const filename = context.filename ?? context.getFilename()

    // 缺少 src 目录信息时无法判断归属，直接跳过（不误报）
    if (!srcDir) {
      return {}
    }

    /**
     * 统一分隔符为 `/`，保证跨平台生成的别名路径一致
     * @param {string} filePath 路径
     * @returns {string} 使用正斜杠的路径
     */
    const toPosix = filePath => filePath.split(path.sep).join('/')

    /**
     * 校验并上报一个路径节点
     * @param {import('estree').Node | null | undefined} node 字符串字面量节点
     * @returns {void}
     */
    function check(node) {
      if (!node || node.type !== 'Literal' || typeof node.value !== 'string') {
        return
      }

      const source = node.value
      if (!source.startsWith('.')) {
        return
      }

      // 解析相对路径的绝对位置，判断是否落在 src 目录内
      const absolute = path.resolve(path.dirname(filename), source)
      const relative = path.relative(srcDir, absolute)
      if (relative.startsWith('..') || path.isAbsolute(relative)) {
        return
      }

      const suggestion = relative === '' ? alias : `${alias}/${toPosix(relative)}`

      context.report({
        node,
        messageId: 'preferAlias',
        data: { source, suggestion: `'${suggestion}'` },
        fix(fixer) {
          const quote = getQuote(node.raw)
          return fixer.replaceText(node, `${quote}${suggestion}${quote}`)
        },
      })
    }

    return {
      ImportDeclaration: node => check(node.source),
      ExportNamedDeclaration: node => check(node.source),
      ExportAllDeclaration: node => check(node.source),
      ImportExpression: node => check(node.source),
      CallExpression: node => {
        if (node.callee.type === 'Import') {
          check(node.arguments[0])
        }
      },
      TSImportType: node => {
        if (node.argument?.type === 'TSLiteralType') {
          check(node.argument.literal)
        }
      },
    }
  },
}

/** 内联插件对象：注册本地自定义规则 */
const localPlugin = {
  rules: {
    'no-import-file-extension': noImportFileExtension,
    'prefer-alias-import': preferAliasImport,
  },
}

// src 目录绝对路径，供别名规则判断相对路径归属
const SRC_DIR = path.resolve(import.meta.dirname, 'src')

// 读取自动导入配置
import fs from 'fs'
const autoImportConfig = JSON.parse(fs.readFileSync('.eslintrc-auto-import.json', 'utf-8'))

/** @type {import('eslint').Linter.Config[]} */

// 全局变量定义
const GlobalType = {
  ...autoImportConfig.globals,
  ...globals.browser,
  ...globals.node,
  NodeJS: true,
  PageQuery: 'readonly',
  PageResult: 'readonly',
  EnumItem: 'readonly',
  OptionTreeType: 'readonly',
  SelectOption: 'readonly',
  ResponseData: 'readonly',
  ExcelResult: 'readonly',
  TagView: 'readonly',
  AppSettings: 'readonly',
  __APP_INFO__: 'readonly',
  NullableString: 'readonly',
  TreeLike: 'readonly',
  FileType: 'readonly',
  IObject: 'readonly',
  // Canvas API globals
  CanvasTextBaseline: 'readonly',
  CanvasRenderingContext2D: 'readonly',
  HTMLCanvasElement: 'readonly',
  Menu: 'readonly',
  ExcelMimeType: 'readonly',
  ImageMimeType: 'readonly',
  MetaProps: 'readonly',
  MenuOptions: 'readonly',
}

export default [
  // 忽略文件配置
  {
    ignores: [
      '*.d.ts',
      '**/coverage',
      '**/dist',
      'vite.config.ts',
      'mock/**',
      'src/types/**',
      'webhook-receivers/**', // 忽略 webhook 接收器目录
    ],
  },

  // JavaScript 推荐配置
  js.configs.recommended,

  // TypeScript 推荐配置
  ...tseslint.configs.recommended,

  // Vue 推荐配置
  ...vue.configs['flat/recommended'],

  // 全局配置 - 适用于所有 JS/TS/Vue 文件
  {
    files: ['**/*.{js,mjs,cjs,ts,tsx,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: GlobalType,
      parserOptions: {
        parser: tseslint.parser,
        ecmaVersion: 'latest',
        sourceType: 'module',
      },
    },
    plugins: {
      prettier,
      '@typescript-eslint': tseslint.plugin,
      vue,
    },
    rules: {
      // Prettier 规则
      'prettier/prettier': 'error',

      // 空行规则
      'no-multiple-empty-lines': ['error', { max: 1, maxBOF: 0, maxEOF: 0 }],
      'no-extra-boolean-cast': 'off',
      // TypeScript 规则
      '@typescript-eslint/consistent-type-imports': 'off',
      '@typescript-eslint/no-unused-expressions': 'off',
      '@typescript-eslint/no-unused-vars': 'off',
      '@typescript-eslint/no-useless-assignment': 'off',
      '@typescript-eslint/no-explicit-any': 'off',
      '@typescript-eslint/no-type-only-import': 'off',

      // Vue 规则
      'vue/multi-word-component-names': 'off',
      '@typescript-eslint/ban-types': 'off', // 禁止使用特定类型
      'vue/max-attributes-per-line': 'off',
      'vue/html-self-closing': 'off',
      'vue/html-indent': 'off',
      'vue/singleline-html-element-content-newline': 'off',
      'vue/multiline-html-element-content-newline': 'off',
      'vue/component-name-in-template-casing': 'off',
      'vue/require-default-prop': 'off',
      'vue/no-invalid-position-declaration': 'off',
      'vue/html-closing-bracket-newline': [
        'off',
        {
          singleline: 'never',
          multiline: 'always',
        },
      ], // 在标签的右括号之前要求或禁止换行

      // 一般规则
      curly: ['error', 'multi-line'],
      'no-console': 'off',
      'no-debugger': 'off',
      'no-unused-vars': 'off',
      'no-useless-assignment': 'off',
      // 'no-unused-vars': [
      //   'error',
      //   {
      //     argsIgnorePattern: '^_',
      //     varsIgnorePattern: '^[A-Z0-9_]+$',
      //     caughtErrors: 'none',
      //     ignoreRestSiblings: true,
      //   },
      // ],
    },
  },

  // 全部前端源码（含 Wails 生成的 src/bindings）：import / export 路径统一不带文件后缀
  // bindings 由 wails3 生成，默认写 `./xxx.js`；生成任务后已挂 scripts/strip-binding-extensions.mjs
  // 自动去除，本规则负责兜底校验，生成物回退时 lint 会直接失败。
  {
    files: ['src/**/*.{js,jsx,ts,tsx,vue}'],
    plugins: {
      local: localPlugin,
    },
    rules: {
      // `.vue` / `.json` 必须保留显式后缀：TypeScript(vue-tsc) 与 Vite 均无法解析省略 .vue 的路径
      'local/no-import-file-extension': ['error', { ignore: ['json', 'vue'] }],
    },
  },

  // 手写源码（不含生成的 bindings）：能用别名的一律走 @/ 别名，禁止深层相对路径
  {
    files: ['src/**/*.{js,jsx,ts,tsx,vue}'],
    ignores: ['src/bindings/**'],
    plugins: {
      local: localPlugin,
    },
    rules: {
      'local/prefer-alias-import': ['error', { alias: '@', srcDir: SRC_DIR }],
    },
  },

  // Vue 文件特定配置
  {
    files: ['**/*.vue'],
    languageOptions: {
      parser: vue.parser,
      parserOptions: {
        jsx: true,
        parser: tseslint.parser,
        ecmaVersion: 'latest',
        sourceType: 'module',
        extraFileExtensions: ['.vue'],
        ecmaFeatures: {
          jsx: true,
        },
      },
    },
  },

  // TypeScript 文件特定配置
  {
    files: ['**/*.{ts,tsx}'],
    languageOptions: {
      parser: tseslint.parser,
      parserOptions: {
        ecmaVersion: 'latest',
        sourceType: 'module',
        project: './tsconfig.json',
      },
    },
    rules: {
      '@typescript-eslint/no-floating-promises': 'error',
      '@typescript-eslint/await-thenable': 'error',
      '@typescript-eslint/no-misused-promises': 'error',
    },
  },
]
