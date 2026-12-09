/** The Error `call` rejects with, awaited so the assertion runs inside the test. A call that
 *  resolves, or rejects with something that is not an Error, fails the test. */
export async function rejection(call: Promise<unknown>): Promise<Error> {
  try {
    await call;
  } catch (error: unknown) {
    if (error instanceof Error) return error;
    throw new Error(`expected a rejection with an Error, got ${String(error)}`);
  }
  throw new Error("expected a rejection, but the call resolved");
}
