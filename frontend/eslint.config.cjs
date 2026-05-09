const tsParser = require('@typescript-eslint/parser');
const tsPlugin = require('@typescript-eslint/eslint-plugin');
const vueParser = require('vue-eslint-parser');
const pluginVue = require('eslint-plugin-vue');
const eslintConfigPrettier = require('eslint-config-prettier');

const sharedTsRules = {
  '@typescript-eslint/ban-ts-ignore': 'off',
  '@typescript-eslint/explicit-function-return-type': 'off',
  '@typescript-eslint/no-explicit-any': 'off',
  '@typescript-eslint/no-var-requires': 'off',
  '@typescript-eslint/no-empty-function': 'off',
  '@typescript-eslint/no-use-before-define': 'off',
  '@typescript-eslint/ban-ts-comment': 'off',
  '@typescript-eslint/ban-types': 'off',
  '@typescript-eslint/no-non-null-assertion': 'off',
  '@typescript-eslint/explicit-module-boundary-types': 'off',
  '@typescript-eslint/no-unused-vars': [
    'error',
    {
      argsIgnorePattern: '^_',
      varsIgnorePattern: '^_',
      caughtErrorsIgnorePattern: '^_',
    },
  ],
  'no-unused-vars': 'off',
  'space-before-function-paren': 'off',
  'no-use-before-define': 'off',
};

const vueRules = {
  'vue/custom-event-name-casing': 'off',
  'vue/attributes-order': 'off',
  'vue/one-component-per-file': 'off',
  'vue/html-closing-bracket-newline': 'off',
  'vue/max-attributes-per-line': [
    'error',
    { singleline: 5, multiline: 1 },
  ],
  'vue/multiline-html-element-content-newline': 'off',
  'vue/singleline-html-element-content-newline': 'off',
  'vue/attribute-hyphenation': 'off',
  'vue/require-default-prop': 'off',
  'vue/require-explicit-emits': 'off',
  'vue/first-attribute-linebreak': [
    'error',
    { singleline: 'ignore', multiline: 'below' },
  ],
  'vue/html-self-closing': [
    'error',
    {
      html: { void: 'always', normal: 'never', component: 'always' },
      svg: 'always',
      math: 'always',
    },
  ],
  'vue/multi-word-component-names': 'off',
};

module.exports = [
  {
    ignores: [
      '*.sh', 'node_modules/**', '*.md', '*.woff', '*.ttf',
      '.vscode/**', '.idea/**', 'dist/**', 'public/**',
      'docs/**', '.husky/**', '.local/**', 'bin/**', 'DockerFile',
    ],
  },
  // TS/JS files
  {
    files: ['**/*.{ts,tsx,js,jsx,mjs,cjs}'],
    languageOptions: {
      parser: tsParser,
      ecmaVersion: 2020,
      sourceType: 'module',
    },
    plugins: {
      '@typescript-eslint': tsPlugin,
    },
    rules: sharedTsRules,
  },
  // Vue files
  {
    files: ['**/*.vue'],
    languageOptions: {
      parser: vueParser,
      ecmaVersion: 2020,
      sourceType: 'module',
      parserOptions: {
        parser: tsParser,
        sourceType: 'module',
      },
    },
    plugins: {
      vue: pluginVue,
      '@typescript-eslint': tsPlugin,
    },
    rules: {
      ...sharedTsRules,
      ...pluginVue.configs['essential'].rules,
      ...pluginVue.configs['strongly-recommended'].rules,
      ...pluginVue.configs['recommended'].rules,
      ...vueRules,
    },
  },
  eslintConfigPrettier,
];
