Update orch to the newest release on your channel. orchd checks the registry, installs the
release, restarts on the new code, and then doctor applies its fixes, as after a fresh install.

    orch update --check     # only say whether a newer orch is out
    orch update             # install it

The channel is the `update.channel` setting: `stable`, or `beta` (the default while orch is in
beta), which also takes a stable release newer than the newest beta.
`update.install_command` installs the release (`npm install -g` unless you change it), and
`update.registry_url` is where orch looks.

Only you update orch, from your own terminal: an agent is refused. Restarting orchd ends every
agent whose PTY it holds, so `orch update` asks for `--yes` when orchd holds any.
