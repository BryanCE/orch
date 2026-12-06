bun test v1.4.4 (38afee6c8)

packages/orch/test/settings-command.test.ts:
(pass) orch settings > every registered setting is reachable through --json [24.54ms]
(pass) orch settings > every registered setting is printed in the table [5.67ms]
rewrote /tmp/orch-settings-cmd-hUE99U/claude/settings.json
(pass) orch settings > --json reports value + source per setting, settings.json winning over defaults [6.62ms]
rewrote /tmp/orch-settings-cmd-BO28WE/claude/settings.json
(pass) orch settings > --harness switches defaults.adapter between enabled ids and rejects a non-enabled id [9.98ms]
rewrote /tmp/orch-settings-cmd-wAupH1/claude/settings.json
(pass) orch settings > reports each harness's picker quicklist and launch gate as separate rows [6.34ms]
(pass) orch settings > a load error surfaces loudly with no partial table [0.91ms]
(pass) orch settings > sets a boolean through its registry entry [104.31ms]
(pass) orch settings > sets an integer through its registry entry [23.94ms]
(pass) orch settings > single-setting set delegates to the registry writer [29.80ms]
(pass) orch settings > sets a choice through its registry entry [21.33ms]
rewrote /tmp/orch-settings-cmd-z3kkKV/claude/settings.json
(pass) orch settings > sets a multi value through its registry entry [26.79ms]
(pass) orch settings > sets a list value through its registry entry [59.29ms]
(pass) orch settings > refuses an invalid boolean and names the allowed values [25.17ms]
(pass) orch settings > refuses an invalid integer and names the allowed range [32.62ms]
(pass) orch settings > refuses an invalid choice and names the allowed choices [19.67ms]
(pass) orch settings > refuses an invalid multi value and names the allowed choices [19.30ms]
(pass) orch settings > refuses an invalid list and names JSON as the allowed format [21.54ms]
(pass) orch settings > refuses an unknown key and suggests nearest valid keys [6.37ms]
(pass) orch settings > refuses read-only runtime and names the editing subcommand [1.13ms]
(pass) orch settings from an agent > the human sets any writable key [19.71ms]
(pass) orch settings from an agent > a raw terminal with an orch row is still the human [16.86ms]
(pass) orch settings from an agent > an agent sets a granted key [12.89ms]
(pass) orch settings from an agent > an agent is refused an ungranted key and told what it may set [10.12ms]
(pass) orch settings from an agent > an agent never widens its own grant [11.12ms]
(pass) orch settings from an agent > the human grants a key and the agent then sets it [30.98ms]
(pass) orch settings from an agent > the human revokes a key and the agent is refused it [32.26ms]
(pass) orch settings from an agent > grant is idempotent and refuses an unknown, read-only, or self key [36.37ms]
(pass) orch settings from an agent > an agent never grants or revokes [19.39ms]
(pass) orch settings from an agent > the table and --json say which rows an agent may write [7.22ms]
(pass) orch settings in a project > a write lands in the global file, which every project inherits [17.91ms]
(pass) orch settings in a project > --local writes the project file, created on first write [16.68ms]
(pass) orch settings in a project > --local refuses a global-only key [13.56ms]
(pass) orch settings in a project > an agent in a project writes only with --local [15.99ms]
(pass) orch settings in a project > --clear --local removes the project's value [36.48ms]
(pass) orch settings in a project > --local with no key lists the local file's values alone [6.40ms]
(pass) orch settings in a project > the table and --json name the project as the source [12.05ms]
(pass) orch settings in a project > an invalid project file shows its error and refuses a write [36.58ms]

 37 pass
 0 fail
 79 expect() calls
Ran 37 tests across 1 file. [1046.00ms]
