/** The HTTP envelope's paths: `rpc` ends once every request line is answered, `next` at the first push. */
export const HTTP_PATHS = { rpc: "/rpc", next: "/next" } as const;
export type HttpPath = (typeof HTTP_PATHS)[keyof typeof HTTP_PATHS];

/** Content types of an envelope's body: `lines` is one JSON message per line. */
export const CONTENT_TYPES = { lines: "application/x-ndjson" } as const;
