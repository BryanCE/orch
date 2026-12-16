package council

// RoundMeanRecord exposes roundMeanRecord to the external parity tests.
type RoundMeanRecord = roundMeanRecord

var RoundFileLayout = roundFileLayout
var RoundFileName = roundFileName

const CheckOwner = checkOwner
const LastCheck = lastCheck

// Text is the check's id and its test sentence.
func (check councilCheck) Text() (id, test string) { return check.text() }
