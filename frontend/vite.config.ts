import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { fileURLToPath } from 'node:url';
import { platform } from 'node:os';

const target = process.env.ORIN_API_TARGET;

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      adapter: adapter({ fallback: 'index.html' }),
    }),
  ],
  // macOS can miss file events when the dev server runs under just.
  server: {
    watch: platform() === 'darwin' ? { usePolling: true, interval: 500 } : {},
    proxy: target ? { '/auth/': target, '^/[a-z]+[.]v1[.]': target } : undefined,
  },
  // The generated API lives outside frontend and shares its protobuf runtime.
  resolve: {
    alias: { '$api': fileURLToPath(new URL('../api/ts', import.meta.url)) },
    dedupe: ['@bufbuild/protobuf'],
  },
});
