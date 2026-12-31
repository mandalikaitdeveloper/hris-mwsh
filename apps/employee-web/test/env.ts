// Fake values. The `ui` project needs them too: `vi.mock` reads the real module first.
process.env.API_URL = "http://api.test";
process.env.WEB_SERVER_SECRET = "a-secret-for-tests-only-32-chars-long";
process.env.HR_APP_URL = "http://localhost:3201";
process.env.EMPLOYEE_APP_URL = "http://localhost:3202";
