package council

// councilCheck is one check of the rubric every member applies.
type councilCheck int

const (
	checkOwner councilCheck = iota
	checkDirection
	checkRoot
	checkDepth
	checkLocality
	checkInterface
	checkSpeculation
	checkDefense
	checkResidue
	checkNarration
	checkNames
	checkSize
	checkTests
	checkFailure
	checkCost
)

// lastCheck is the final check of the rubric, in order.
const lastCheck = checkCost

// checkText is the id and the test a member applies for one check.
type checkText struct{ id, test string }

// checkTexts returns the id and the test of every check, by check.
func checkTexts() map[councilCheck]checkText {
	return map[councilCheck]checkText{
		checkOwner:       {"OWNER", "Each rule, format, constant and decision the subject adds lives in one place. Grep for a second copy. FAIL names both places."},
		checkDirection:   {"DIRECTION", "Each touched file imports only the public interface of what it uses, and dependencies point one way, with no cycle. FAIL names the import that reaches into another module's internals or closes a cycle."},
		checkRoot:        {"ROOT", "Each fix sits in the part that owns the problem. For each branch, flag, fallback, retry or adapter the subject adds, name what it routes around. FAIL names one that routes around a defect the subject could fix where it lives."},
		checkDepth:       {"DEPTH", "Each new function, class and module hides more than its interface shows. FAIL names a wrapper or pass-through that only forwards, renames or regroups another call."},
		checkLocality:    {"LOCALITY", "Name the likeliest next change to the goal: a new kind, field or case. It edits one module. FAIL names the sites it must edit, or the type switch repeated across files."},
		checkInterface:   {"INTERFACE", "Each signature takes the narrowest type that does the job. FAIL names a boolean argument that switches behaviour, a string standing in for a type, a nullable passed through to be checked later, or a cast."},
		checkSpeculation: {"SPECULATION", "Each parameter, option, setting, type parameter and abstraction has a caller in the subject now. FAIL names an unused option, a factory with one product, or an interface with one implementation and no fake that needs it."},
		checkDefense:     {"DEFENSE", "Each check, fallback, migration step and special case guards a state that exists now. FAIL names one for a state that does not exist, a check the types already rule out, a catch that swallows or rethrows unchanged, or a default that hides a missing value."},
		checkResidue:     {"RESIDUE", "The subject leaves no unused export, commented-out code, back-compat shim, alias, or branch for an old shape. FAIL names it."},
		checkNarration:   {"NARRATION", "Each comment says why the code is as it is. FAIL names a comment that restates the code below it, narrates a change (now, updated, previously, new), or explains a block that should be simpler instead."},
		checkNames:       {"NAMES", "Each name says what the thing is in the domain's words, with one word for one thing. FAIL names a Manager, Helper, Util, Data, Info, Handle or Process name, or two words for one thing."},
		checkSize:        {"SIZE", "Each function does one thing a reader names in a few words, with no more than three levels of nesting. FAIL names the function and the second thing it does."},
		checkTests:       {"TESTS", "Each behaviour the goal names has a test that fails without the change and drives the public interface, faking only the outside world: I/O, clock, processes. FAIL names a missing test, or one that mocks the subject's own internals or asserts only that a mock was called."},
		checkFailure:     {"FAILURE", "Each failure that can reach a touched path now, bad input, I/O error, timeout or race, reaches the caller as a defined outcome. FAIL names the failure, the line where it enters, and the outcome that is silent or undefined."},
		checkCost:        {"COST", "No path the goal runs often repeats work: a query or read inside a loop, a quadratic scan, a recompute of a stored value. FAIL names the loop."},
	}
}

// text returns the check's id and the test a member applies.
func (check councilCheck) text() (id, test string) {
	entry := checkTexts()[check]
	return entry.id, entry.test
}
