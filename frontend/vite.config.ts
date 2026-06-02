import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite';
import path from 'path';
import { fileURLToPath } from 'url';
import { createRequire } from 'module';

const __dirname = fileURLToPath(new URL('.', import.meta.url));
const require = createRequire(import.meta.url);

// Plugin to resolve bare specifiers from files outside the project root
// by re-anchoring resolution to the frontend directory.
function resolveOutsideModules(): import('vite').Plugin {
  return {
    name: 'resolve-outside-modules',
    resolveId(id, importer) {
      // Only intercept bare specifier imports (not relative)
      if (!id.startsWith('.') && !id.startsWith('/') && importer) {
        const outsideRoot = path.resolve(__dirname, '..');
        const insideRoot = __dirname;
        // If importer is outside our frontend root but not in node_modules
        if (importer.startsWith(outsideRoot) && !importer.startsWith(insideRoot) && !importer.includes('node_modules')) {
          try {
            const resolved = require.resolve(id, { paths: [insideRoot] });
            return resolved;
          } catch {
            // fall through
          }
        }
      }
      return undefined;
    },
  };
}

export default defineConfig({
  plugins: [tailwindcss(), resolveOutsideModules(), sveltekit()],
  define: {
    __BUNDLED_DEV__: 'false',
    __SERVER_FORWARD_CONSOLE__: 'false',
  },
  resolve: {
    alias: {
      '$api': path.resolve(__dirname, '../api/ts'),
    },
  },
  optimizeDeps: {
    include: ['@bufbuild/protobuf', '@connectrpc/connect', '@connectrpc/connect-web'],
    exclude: ['@lucide/svelte'],
  },
  ssr: {
    noExternal: true,
  },
});
