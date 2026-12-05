import js from '@eslint/js'
import globals from 'globals'
import pluginVue from 'eslint-plugin-vue'
import importX from 'eslint-plugin-import-x'
import tseslint from 'typescript-eslint'
import prettier from 'eslint-config-prettier'

export default tseslint.config(
  {
    // 生成物与构建产物不参与检查
    ignores: ['dist/**', 'node_modules/**', 'src/bindings/**'],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/essential'],
  {
    files: ['**/*.{js,mjs,cjs,ts,tsx,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: {
        ...globals.browser,
        ...globals.node,
      },
    },
    plugins: {
      'import-x': importX,
    },
    rules: {
      // 本地/别名导入一律不写扩展名（包导入不受影响）；
      // 非 TS 资源必须带后缀才能被 Vite 解析，因此单独放行。
      'import-x/extensions': [
        'error',
        'never',
        {
          ignorePackages: true,
          pattern: { vue: 'always', css: 'always', json: 'always', svg: 'always' },
        },
      ],
    },
  },
  {
    files: ['**/*.vue'],
    languageOptions: {
      parserOptions: {
        parser: tseslint.parser,
        extraFileExtensions: ['.vue'],
      },
    },
  },
  {
    rules: {
      'vue/multi-word-component-names': 'off',
      '@typescript-eslint/no-explicit-any': 'off',
    },
  },
  // 关闭与 Prettier 冲突的格式类规则，保持单一格式化来源
  prettier,
)