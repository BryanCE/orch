// parity: live
import { call, printCalls } from "../calls.ts";
import { resolveSkillRoot, packagedSkillNames, skillLinkTarget, installSkills, skillDigest, describeSkillPlacement } from "../../../src/setup/skills.ts";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
const root = fs.mkdtempSync(path.join(os.tmpdir(), "orch-skills-parity-"));
const source = path.join(root, "pkg");
fs.mkdirSync(path.join(source,"skills","alpha"), { recursive: true });
fs.writeFileSync(path.join(source,"skills","alpha","SKILL.md"), "hello");
const link = path.join(root,"link");
try {
  const placements = installSkills({ store: path.join(root,"store"), link: [link] }, source);
  printCalls([
    call("ResolveSkillRoot", resolveSkillRoot, path.join(root,"store")),
    call("PackagedSkillNames", packagedSkillNames, source),
    call("SkillLinkTarget", skillLinkTarget, path.join(link,"alpha")),
    call("InstallSkills", installSkills, { store: path.join(root,"store2"), link: [] }, source),
    call("SkillDigest", skillDigest, path.join(root,"store","alpha")),
    call("DescribeSkillPlacement", describeSkillPlacement, placements[0]!),
  ]);
} finally { fs.rmSync(root, { recursive: true, force: true }); }
