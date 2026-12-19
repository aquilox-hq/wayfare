import {defineConfig} from 'vitest/config';

// The tests are for plain functions (the helpers in src/lib, and modules such as
// request/saved.ts), with no window, no Solid and no Go. They run in Node, without the
// app's Vite plugins.
export default defineConfig({
    test: {
        include: ['src/**/*.test.ts'],
        environment: 'node',
    },
});
