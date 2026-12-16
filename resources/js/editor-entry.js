import editor from './editor.js';
// Load this script before the standalone April bundle starts Alpine.
document.addEventListener('alpine:init', () => window.Alpine.data('editor', editor));
export { editor };
