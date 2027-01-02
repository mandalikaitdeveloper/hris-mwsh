// This stays the first import of `router.tsx`. A schema is made while its module loads, and Zod then probes `eval`, which
// the content policy refuses and reports. So this setting must run before every module that makes a schema.
import { z } from "zod";

z.config({ jitless: true }); // the CSP has no 'unsafe-eval'
