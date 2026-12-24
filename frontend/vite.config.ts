import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { fileURLToPath } from 'node:url';

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      adapter: adapter({ fallback: 'index.html' }),
    }),
  ],
  // The generated API lives outside frontend and shares its protobuf runtime.
  resolve: {
    alias: { '$api': fileURLToPath(new URL('../api/ts', import.meta.url)) },
    dedupe: ['@bufbuild/protobuf'],
  },
});
