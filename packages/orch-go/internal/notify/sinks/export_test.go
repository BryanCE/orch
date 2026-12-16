package sinks

type SoundTier = soundTier

var TiersFor = tiersFor

// Tiers are the players the host tries, in order.
func (host soundHost) Tiers() []soundTier { return host.tiers }

// Bin is the player binary of the tier.
func (tier soundTier) Bin() string { return tier.bin }

// Args is the player command line for the sound file.
func (tier soundTier) Args(sound string) []string { return tier.args(sound) }
