# Doctor drops the settings read error

`daemon/server/doctor/runner.go` `readDoctorSettings`: when `SettingsFor(nil)` fails, it returns empty lists and nil. A broken settings file then reads as no adapters and no backends. Report the error as a doctor finding.
