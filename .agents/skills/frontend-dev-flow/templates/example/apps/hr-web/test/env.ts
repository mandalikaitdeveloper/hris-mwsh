// Fake values. The `ui` project needs them too: `vi.mock` reads the real module first.
process.env.API_URL = "http://api.test";
process.env.WEB_SERVER_SECRET = "a-secret-for-tests-only";
