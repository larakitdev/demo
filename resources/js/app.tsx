import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { larakit } from '@larakit/react';
import stars from '@larakit/plugin-stars';

// The panel's own components, which the screens name with Component("..."): Vite finds them from this file. The
// plugins' npm packages draw what their Go modules add to the panel (app/admin/panel.go).
larakit({ components: import.meta.glob('./larakit/components/**/*.tsx'), plugins: [stars()] });

void createInertiaApp({ progress: { color: '#4f46e5' } });
