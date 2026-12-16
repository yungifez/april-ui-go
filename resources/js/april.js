import Alpine from 'alpinejs';
import focus from '@alpinejs/focus';
import collapse from '@alpinejs/collapse';
import anchor from '@alpinejs/anchor';
import { registerApril } from './core.js';
Alpine.plugin([focus, collapse, anchor]);
registerApril(Alpine);
window.Alpine = Alpine;
Alpine.start();
