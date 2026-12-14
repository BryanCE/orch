interface Semver {
  major: number;
  minor: number;
  patch: number;
  prerelease: string;
}

function parseSemver(value: string): Semver | null {
  const match = /^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$/.exec(value.trim());
  if (!match) return null;
  return { major: Number(match[1]), minor: Number(match[2]), patch: Number(match[3]), prerelease: match[4] ?? "" };
}

/** Parse the first semver token from a plexer --version response. */
export function extractVersion(output: string): string | null {
  const match = /(?:^|\s|\bv)(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)/.exec(output.trim());
  return match?.[1] ?? null;
}

/** Numeric semver comparison. Build metadata is intentionally ignored. */
export function compareVersions(left: string, right: string): number {
  const a = parseSemver(left);
  const b = parseSemver(right);
  if (!a || !b) throw new Error(`invalid semantic version: ${!a ? left : right}`);
  for (const key of ["major", "minor", "patch"] as const) {
    if (a[key] !== b[key]) return a[key] - b[key];
  }
  if (!a.prerelease && b.prerelease) return 1;
  if (a.prerelease && !b.prerelease) return -1;
  if (a.prerelease === b.prerelease) return 0;
  const aa = a.prerelease.split(".");
  const bb = b.prerelease.split(".");
  for (let i = 0; i < Math.max(aa.length, bb.length); i++) {
    const x = aa[i];
    const y = bb[i];
    if (x === undefined) return -1;
    if (y === undefined) return 1;
    if (x === y) continue;
    const xn = /^\d+$/.test(x);
    const yn = /^\d+$/.test(y);
    if (xn && yn) return Number(x) - Number(y);
    if (xn !== yn) return xn ? -1 : 1;
    return x < y ? -1 : 1;
  }
  return 0;
}

/** Evaluate the small, explicit range grammar an integration states its floor in. */
export function versionInRange(version: string, range: string): boolean {
  if (!parseSemver(version)) return false;
  return range.trim().split(/\s+/).filter(Boolean).every((term) => {
    const groups = /^(?<op><=|>=|<|>|=)?v?(?<bound>\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$/.exec(term)?.groups;
    const bound = groups?.bound;
    if (bound === undefined) return false;
    const comparison = compareVersions(version, bound);
    switch (groups?.op ?? "=") {
      case ">=": return comparison >= 0;
      case "<=": return comparison <= 0;
      case ">": return comparison > 0;
      case "<": return comparison < 0;
      default: return comparison === 0;
    }
  });
}

