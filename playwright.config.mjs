import { randomBytes } from 'node:crypto';
import { defineConfig } from '@playwright/test';
export default defineConfig({
    testDir: './tests/browser',
    workers: 1,
    use: { baseURL: 'http://127.0.0.1:8787', browserName: 'chromium' },
    webServer: {
        command: 'go run ./examples/serve serve --host 127.0.0.1 --port 8787',
        url: 'http://127.0.0.1:8787',
        timeout: 120000,
        env: { APP_DEBUG: 'false',
                APP_KEY: `base64:${randomBytes(32).toString('base64')}`, APP_URL: 'http://127.0.0.1:8787' },
    },
});
