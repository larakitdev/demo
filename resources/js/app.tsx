import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { larakit } from '@larakit/react';
import stars from './larakit/plugins/stars';
import themes from './larakit/plugins/themes';

// The plugins' ui, copied to ./larakit/plugins, draws what their Go modules add to the panel (app/admin/panel.go).
larakit({ plugins: [themes(), stars()] });

void createInertiaApp({ progress: { color: '#4f46e5' } });
