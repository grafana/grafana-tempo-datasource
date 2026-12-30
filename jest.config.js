process.env.TZ = 'Pacific/Easter';

const baseConfig = require('./.config/jest.config');

module.exports = {
  ...baseConfig,
  transform: {
    ...baseConfig.transform,
    // Allowlisted dependencies such as D3 now ship .mjs entry points.
    '^.+\\.mjs$': baseConfig.transform['^.+\\.(t|j)sx?$'],
  },
  testMatch: [...require('./.config/jest.config').testMatch, '<rootDir>/tests/e2e/**/*.jest.{ts,tsx}'],
  moduleNameMapper: {
    ...require('./.config/jest.config').moduleNameMapper,
    '^monaco-editor$': '<rootDir>/src/__mocks__/monaco-editor.ts',
  },
  transformIgnorePatterns: [
    require('./.config/jest/utils').nodeModulesToTransform([
      ...require('./.config/jest/utils').grafanaESModules,
      '@grafana/plugin-ui',
      '@marcbachmann/cel-js',
      'monaco-editor',
      '@openfeature/ofrep-web-provider',
      '@openfeature/web-sdk',
      '@lezer/lr',
      '@lezer/common',
      '@lezer/highlight',
      '@grafana/lezer-traceql',
      '@grafana/lezer-logql',
    ]),
  ],
};
