import type { CommandPlacementRequest, Placement, PlacementRole } from "../types/backend.ts";

/** Open a place for a command, or use an adopted place, and close new places on failure. */
export function placeCommand<Handle extends string>(
  request: CommandPlacementRequest<Handle>,
  placement: PlacementRole<Handle>,
  submit: (handle: Handle, request: CommandPlacementRequest<Handle>) => void,
): Placement<Handle> {
  const adopted = typeof request.intoHandle === "string" ? request.intoHandle : null;
  const handle = adopted ?? placement.open(request).handle;
  try {
    submit(handle, request);
  } catch (error: unknown) {
    if (adopted === null) placement.close(handle);
    throw error;
  }
  return { handle };
}
