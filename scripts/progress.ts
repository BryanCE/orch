#!/usr/bin/env bun
// Writes progress.html: each guard baseline's open findings now, against its count when the baseline was added.
import { Glob } from "bun";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const ROOT = join(import.meta.dir, "..");
const PAGE = join(ROOT, "progress.html");

interface Guard {
  file: string;
  start: number;
  now: number;
}

/** The findings a baseline holds: a counted line ("<dir> <rule> <count>") holds its count, any other line one. */
function findingsIn(text: string): number {
  const lines: unknown = JSON.parse(text);
  if (!Array.isArray(lines)) return 0;
  return lines.reduce((total: number, line: unknown) => {
    const count = typeof line === "string" ? Number(line.trim().split(" ").at(-1)) : Number.NaN;
    return total + (Number.isInteger(count) ? count : 1);
  }, 0);
}

function git(...args: string[]): string {
  return Bun.spawnSync(["git", ...args], { cwd: ROOT }).stdout.toString().trim();
}

/** The findings of a baseline in the commit that added it. */
function startOf(file: string): number {
  const added = git("log", "--diff-filter=A", "--format=%h", "-1", "--", file);
  return added === "" ? 0 : findingsIn(git("show", `${added}:${file}`) || "[]");
}

function guards(): Guard[] {
  const files = [...new Glob("packages/*/*baseline*.json").scanSync(ROOT)].map((file) => file.replaceAll("\\", "/")).sort();
  return files.map((file) => ({ file, start: startOf(file), now: findingsIn(readFileSync(join(ROOT, file), "utf8")) }));
}

function percentDone(start: number, now: number): number {
  return start === 0 ? 100 : Math.max(0, Math.round(((start - now) / start) * 1000) / 10);
}

function row(guard: Guard): string {
  const done = percentDone(guard.start, guard.now);
  return `<tr><td>${guard.file}</td><td>${guard.now}</td><td>${guard.start}</td><td><div class="bar"><div style="width:${done}%"></div></div></td><td>${done}%</td></tr>`;
}

const listed = guards();
const start = listed.reduce((sum, guard) => sum + guard.start, 0);
const now = listed.reduce((sum, guard) => sum + guard.now, 0);
writeFileSync(PAGE, `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>orch progress</title>
<style>
body{font:14px system-ui,sans-serif;margin:2rem;color:#222}
table{border-collapse:collapse}td,th{padding:.3rem .8rem;text-align:left;border-bottom:1px solid #ddd}
.bar{width:12rem;height:.7rem;background:#eee}.bar div{height:100%;background:#2a9d4b}
</style></head><body>
<h1>orch progress: ${percentDone(start, now)}%</h1>
<p>${now} open findings in the guard baselines, of ${start} when each guard started. Written ${new Date().toLocaleString()}.</p>
<table><tr><th>baseline</th><th>open</th><th>at start</th><th></th><th>done</th></tr>
${listed.map(row).join("\n")}
</table></body></html>
`);
console.log(`progress: ${percentDone(start, now)}%, ${now} open of ${start}: ${PAGE}`);
