package council

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// lineupMember is one member of the lineup: the name it sits under, and what it launches on.
type lineupMember struct {
	Name    string          `json:"name"`
	Harness types.AdapterId `json:"harness"`
	Model   string          `json:"model"`
}

var modelSlugInvalid = regexp.MustCompile(`[^a-z0-9_-]+`)
var modelSlugEdges = regexp.MustCompile(`^-+|-+$`)

func modelSlug(model string) string {
	bare := policy.SplitThinkingSuffix(model).Bare
	short := strings.ToLower(policy.ModelShort(bare))
	return modelSlugEdges.ReplaceAllString(modelSlugInvalid.ReplaceAllString(short, "-"), "")
}

// CouncilLineup returns the members a council convenes when its convener names none: one per model of council.models, harness by harness.
func CouncilLineup(council string, models map[types.AdapterId][]string) []lineupMember {
	taken := make(map[string]int)
	members := make([]lineupMember, 0)
	for _, harness := range orchd.AdapterIdValues {
		for _, model := range models[harness] {
			base := strings.ToLower(council) + "-" + modelSlug(model)
			taken[base]++
			name := base
			if taken[base] > 1 {
				name += "-" + strconv.Itoa(taken[base])
			}
			members = append(members, lineupMember{Name: name, Harness: harness, Model: model})
		}
	}
	return members
}

// memberTab is one council tab and its assigned members.
type memberTab[Member any] struct {
	Tab     string   `json:"tab"`
	Members []Member `json:"members"`
}

// MemberTabs spreads members evenly across the council's tabs, in their order.
func MemberTabs[Member any](tab string, members []Member, perTab int) []memberTab[Member] {
	if len(members) == 0 {
		return []memberTab[Member]{}
	}
	tabs := (len(members) + perTab - 1) / perTab
	size := (len(members) + tabs - 1) / tabs
	result := make([]memberTab[Member], 0, tabs)
	for index := 0; index < tabs; index++ {
		name := tab
		if index != 0 {
			name += "-" + strconv.Itoa(index+1)
		}
		start := index * size
		end := start + size
		if end > len(members) {
			end = len(members)
		}
		result = append(result, memberTab[Member]{Tab: name, Members: members[start:end]})
	}
	return result
}
