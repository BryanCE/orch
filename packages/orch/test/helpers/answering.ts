/** A fake of an asynchronous seam, written as the plain function a test reads: what it returns
 *  is the answer, and what it throws is the rejection. */
export function answering<Args extends unknown[], Answer>(answer: (...args: Args) => Answer): (...args: Args) => Promise<Answer> {
  return (...args) => new Promise((resolve) => { resolve(answer(...args)); });
}
