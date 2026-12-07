import '../css/app.css';

import { createInertiaApp } from '@inertiajs/react';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';
import { createRoot, type Root } from 'react-dom/client';

const appName = 'Laravel';
let root: Root;

void createInertiaApp({
    title: (title) => (title ? `${title} - ${appName}` : appName),
    resolve: (name) =>
        resolvePageComponent(`./pages/${name}.tsx`, import.meta.glob('./pages/**/*.tsx')) as Promise<any>,
    setup({ el, App, props }) {
        root ??= createRoot(el);
        root.render(<App {...props} />);
    },
    progress: {
        color: '#F53003',
    },
});
