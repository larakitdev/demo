import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { larakit } from '@larakit/react';

// The panel's own components, which the screens name with Component("..."): Vite finds them from this file.
larakit({ components: import.meta.glob('./larakit/components/**/*.tsx') });

void createInertiaApp({ progress: { color: '#4f46e5' } });
