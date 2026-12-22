import { defineConfig } from "@hey-api/openapi-ts"

export default defineConfig({
  input: "../protocol/openapi.yaml",
  // The generation script overrides this with an empty temporary directory.
  output: "lib/api/generated",
  plugins: [
    {
      name: "zod",
      dates: { offset: true },
      requests: false,
      responses: false,
    },
  ],
})
