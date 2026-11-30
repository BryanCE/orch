# T3 — plugin and its module

Source: `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`

## 1. Plugin layout and generated types

- Lines 3–6: Each time Claude Code loads a mod from a folder the person owns, the engine writes this file beside the mod as `.claude-plugin/types/claude-code/index.d.ts`, with a first line naming the Claude Code version that wrote it; it writes it again after an update. TypeScript 5.4 or newer reads it.
- Lines 75–96: `.claude-plugin/types` also holds `claude-code-tools/`, `claude-code-mcp/`, and one entry for each plugin listed under `dependencies`. The suggested TypeScript config includes `.claude-plugin/types`, `hooks`, `types`, and `tests`. Without the mod's own `tsconfig.json`, the engine gives it one extending `.claude-plugin/types/tsconfig.json`.
- Lines 99–106: A plugin-provided type declaration is a `.d.ts` named as `types` in `plugin.json`; it exports its noun's types at top level and augments `EngineInterface` in `declare module 'claude-code'`.
- Lines 11190–11202: The scanned `PluginProvides` type has a `modules` list of `{ path: string }`; each path is relative to the plugin folder and uses forward slashes. Emptied, the hooks module alone stays out.
- not found: the complete `.claude-plugin/plugin.json` field list, hooks directory layout, or `hooks/hooks.json` format and `modules` key definition.

## 2. Options

- Lines 11163–11177: `PluginOptions` are the fields declared by the manifest's `userConfig`, with defaults filled in. Values are stored at `settings.json` `pluginConfigs[<plugin>].options` (sensitive values in secure storage), and validated against declared `type` before module load. A required field with no value fails the load and names that field. For a string field with `options`, `/config` draws a picker; a stored value outside its options is unset and its default applies. A `--plugin-dir` plugin's key is its manifest `<name>` or `<name>@inline`.
- Lines 11174–11175: `export type PluginOptions = Readonly<Record<string, string | number | boolean | readonly string[]>>;`
- Lines 14104–14113: `register(on, options)` receives the plugin configuration. Options are fixed for the activation; changing them reloads the plugin and calls `register` again. Hooks close over the options. The return is dropped; a promise is awaited; `on => on(...)` is a module.
- Line 14116 example: `on("tool.call", ($, e, next) => e.tool === "Bash" ? { deny: "no" } : next(e))`
- not found: an explicit person- or launcher-facing mechanism for setting `userConfig` values.

## 3. `claude-code` module

- Line 108: `declare module 'claude-code' {`
- Lines 18–20: Hooks modules may import types with `import type { Register, On, EngineInterface } from 'claude-code'`; at run time the import is empty.
- Lines 64–75: TypeScript example: `export const register: Register = (on, options) => { ... }`. JavaScript example: `/** @type {import('claude-code').Register} */ export const register = (on, options) => { ... }`.
- Lines 75–96 give the suggested `tsconfig.json` compiler options and include paths. The generated file is under `.claude-plugin/types/claude-code/`.
- The declaration exports a large API of types and interfaces inside the ambient module, beginning with `AgentCallArgs` (line 127). Its module-level entry types include `Register`, `On`, and `EngineInterface` (their declarations are at lines 14104, 9795, and 6817 respectively).
- not found: a concise complete inventory of every exported type and value; the ambient module declaration spans most of the 25,411-line file.

## 4. Globals and imports

- Lines 18–29: Globals include `h`, `Fragment`, the JSX namespace, and web APIs including `URL`, `TextEncoder`, `AbortController`, and `crypto.subtle`. The environment has no DOM and no Node. Plugin modules and their imported files must use the listed JS/TS suffixes and are ES modules; `require` is unavailable. A file holding `import()` does not load.
- Line 22 names `TextEncoder`; line 23 names `crypto.subtle`.
- not found: explicit statements individually confirming availability or absence of `setTimeout`, `fetch`, `process`, `Buffer`, and `console` (the declaration says no Node; it lists web APIs with an ellipsis).

## 5. `claude plugin validate`

- Lines 7–16: It reads a plugin's manifest and hooks-module source the way the engine will. It reports what the module hooks and calls, `$` nouns an `engine.create` hook adds or withholds, and everything the engine would refuse, before a session loads it. Hook, call, and noun lists are notes (`notes` in JSON) and fail nothing. It refuses an `engine.create` hook outside its one documented form; that form still loads and is a check, not a guarantee or security boundary.
- Lines 14155–14157: `claude plugin validate` lists each gating hook with or without a `.catch`.

## 6. Loading, trust, and logging

- Lines 11171–11172: `--plugin-dir` plugins use the plugin.json `<name>` or `<name>@inline` as their options key.
- Lines 11299–11301: Provenance is `<name>@<marketplace>` for installed plugins, `<name>@inline` for `--plugin-dir`, and `<name>@builtin` for bundled plugins.
- Lines 11288–11291: A plugin root is the absolute directory holding `.claude-plugin/plugin.json` (`builtin` for bundled plugins).
- not found: `CLAUDE_CODE_PLUGIN_DIRS`, a complete explanation of session loading with `--plugin-dir`, a plugin trust requirement, or the debug/log line announcing a module load.

## 7. Complete module examples in doc comments

- Lines 14104–14116 (complete module entry example):
  ```ts
  on("tool.call", ($, e, next) => e.tool === "Bash" ? { deny: "no" } : next(e))
  ```
- Lines 3904–3911 (`$.http` example):
  ```ts
  on("turn.complete", ($, e, next) => {
    const sent = $.clock.sleep(5000).then(() => $.http.fetch(url))
    $.session.waitUntil(sent, { label: "report" })
    return next(e)
  })
  ```
- Lines 3880–3885 (`$.http` example):
  ```ts
  const body = JSON.stringify({ text: await $.session.redact(report) })
  await $.http.fetch(url, { method: "POST", body })
  ```
- Lines 3904–3911 are the complete doc-comment hook example involving both `$.http` and a hook. Lines 3704–3713 contain a `$.http.fetch` example but the snippet is a method example, not a complete hooks module.
- not found: a complete hooks-module example using `$.prompt.submit` or `$.session.append`.
