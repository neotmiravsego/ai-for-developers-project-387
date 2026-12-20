import { defineConfig } from '@hey-api/openapi-ts'

export default defineConfig({
  input: './openapi.yaml',
  output: {
    path: '../frontend/src/api/generated',
    tsConfigPath: null,
  },
  plugins: [
    {
      name: '@hey-api/client-fetch',
      throwOnError: false,
    },
    '@hey-api/sdk',
  ],
})
