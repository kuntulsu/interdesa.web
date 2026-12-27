import { createInertiaApp } from '@inertiajs/svelte';
import { mount } from 'svelte';
import '../css/app.css';
import 'leaflet/dist/leaflet.css';

const pages = import.meta.glob('./pages/**/*.svelte', { eager: true }) as Record<string, unknown>;

createInertiaApp({
    resolve: (name) => pages[`./pages/${name}.svelte`] as never,
    setup({ el, App, props }) {
        mount(App, { target: el!, props });
    },
});
