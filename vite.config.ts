import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        laravel({ input: 'resources/js/app.tsx', refresh: ['app/views/**'], detectTls: false }),
        inertia(),
        react(),
        tailwindcss(),
    ],
    // @larakit/* are linked to a local checkout (file:), so they are read where they are linked: the app's React
    // and Inertia, and files inside the app. A package from npm needs neither.
    resolve: { preserveSymlinks: true },
    // ...and served as source, not pre-bundled into node_modules/.vite, so that a change to them shows up.
    optimizeDeps: { exclude: ['@larakit/core', '@larakit/react', '@larakit/plugin-stars'] },
    // Vite doesn't watch node_modules: the linked @larakit/* are watched all the same, so a change to them shows up.
    server: { host: 'localhost', watch: { ignored: ['**/.demo/**', '!**/node_modules/@larakit/**'] } },
});
