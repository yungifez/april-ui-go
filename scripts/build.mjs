import { build } from 'esbuild';
import { execFileSync } from 'node:child_process';
await Promise.all([
    build({ entryPoints: ['resources/js/april.js'], outfile: 'dist/april.js', bundle: true, minify: true, platform: 'browser' }),
    build({ entryPoints: ['resources/js/core.js'], outfile: 'dist/april.esm.js', format: 'esm', bundle: true, minify: true, platform: 'browser' }),
    build({ entryPoints: ['resources/js/editor.esm.js'], outfile: 'dist/editor.esm.js', format: 'esm', bundle: true, minify: true, platform: 'browser' }),
    build({ entryPoints: ['resources/js/editor-entry.js'], outfile: 'dist/editor.js', bundle: true, minify: true, platform: 'browser' }),
]);
execFileSync('node_modules/.bin/tailwindcss', ['-i', 'resources/april.css', '-o', 'dist/april.css', '--minify'], { stdio: 'inherit' });
