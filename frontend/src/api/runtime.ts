import { client } from './generated/client.gen'

client.setConfig({
  baseUrl: '',
  throwOnError: false,
})

export const apiClient = client
