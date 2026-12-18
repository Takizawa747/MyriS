/**
 * myris-web: the public MyriS pages and the gateway to the MyriS API.
 *
 * Only the default export may live here: the Workers runtime treats every
 * other export of this module as an entrypoint. The code is in gateway.ts.
 */

import { handle, type Env } from "./gateway.ts";

export default {
  fetch: (request, env) => handle(request, env),
} satisfies ExportedHandler<Env>;
