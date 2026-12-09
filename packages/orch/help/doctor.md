Run doctor after an install or an update, or when a command refuses because something is
missing. It checks what `settings.json` declares against the machine: harnesses, plexers,
the daemon, and notification sinks. It also fails when PATH holds more than one orch install:
another install answers in this one's place, with its own code and settings schema.

    orch doctor -y

On a terminal, plain `orch doctor` opens a menu of fixes. `-y` applies them all without
asking, which is how scripts and CI repair an install.
