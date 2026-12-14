/** The name, or the key when there is none. */
export function displayName(name: string | null | undefined, key: string): string {
  return name ?? key;
}
