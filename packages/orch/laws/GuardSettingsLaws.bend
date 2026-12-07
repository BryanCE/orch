# The laws of the guard settings: no key under a guard section is ever written by an agent, allowed
# to one, or set by a project file; and every guard section still has its keys in the registry.
import Base
import ./GuardSettings.bend as GuardSettings
import ./GuardSettingsFacts.bend as Facts

law guard_settings_are_the_humans:
  {GuardSettings.disagreements(Facts.guard_rows()) == [] : List<String>}

law guard_sections_are_in_the_registry:
  {GuardSettings.missing_sections(Facts.guard_rows()) == [] : List<String>}
