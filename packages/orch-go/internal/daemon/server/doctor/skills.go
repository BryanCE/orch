package doctor

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const installSkillsHint = "fix: orch settings skills --skills"

// CheckSkillLinks verifies the skill store and every harness directory link it references.
func CheckSkillLinks(settings *types.OrchSettings, files fs.FS, getenv func(string) string) types.CheckResult {
	id, label := "skill-links", "Skill links"
	if settings == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: "no settings.json; orch has installed no skills"}}
	}
	skills := settings.Skills
	if !skills.Install {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: "orch does not install skills; skills.install is off"}}
	}
	names := setup.PackagedSkillNames(files)
	if len(names) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: "this build packaged no skills"}}
	}
	storeRoot := setup.ResolveSkillRoot(getenv, skills.Store)
	defects := make([]string, 0)
	for _, name := range names {
		defects = append(defects, skillDefects(files, getenv, skills, storeRoot, name)...)
	}
	links := linkedDirs(skills.Link)
	if len(defects) > 0 {
		return types.CheckResult{
			CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: strings.Join(defects, "; ") + "; " + installSkillsHint, Fix: &orchd.CheckFix{Description: "Reinstall " + skillCount(len(names)) + " into " + skills.Store + " and relink " + links}},
			Apply: func() error {
				_, err := setup.InstallSkills(getenv, setup.SkillRoots{Store: skills.Store, Link: skills.Link}, files)
				return err
			},
		}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: skillCount(len(names)) + " in " + skills.Store + ", linked into " + links}}
}

// skillDefects is what is wrong with one packaged skill: missing or stale in the store, or a harness
// entry that does not link to it.
func skillDefects(files fs.FS, getenv func(string) string, skills types.OrchSettingsSkills, storeRoot, name string) []string {
	stored := filepath.Join(storeRoot, name)
	if _, err := os.Stat(stored); err != nil {
		return []string{stored + " is missing from the store"}
	}
	defects := make([]string, 0)
	storedDigest, storedErr := setup.SkillDigest(stored)
	packagedDigest, packagedErr := setup.SkillDigestFS(files, "skills/"+name)
	if storedErr != nil || packagedErr != nil || storedDigest != packagedDigest {
		defects = append(defects, stored+" is stale: the installed build packages a newer "+name)
	}
	for _, root := range skills.Link {
		entry := filepath.Join(setup.ResolveSkillRoot(getenv, root), name)
		if defect := skillLinkDefect(entry, stored); defect != "" {
			defects = append(defects, defect)
		}
	}
	return defects
}

// linkedDirs names the harness directories skills link into.
func linkedDirs(link []string) string {
	if joined := strings.Join(link, ", "); joined != "" {
		return joined
	}
	return "no harness dirs"
}

func skillCount(count int) string {
	noun := "skills"
	if count == 1 {
		noun = "skill"
	}
	return intString(int64(count)) + " " + noun
}

// skillLinkDefect is why one harness entry fails to point at the store, or "" when it points there.
func skillLinkDefect(entry, stored string) string {
	link := setup.SkillLinkTarget(entry)
	if link == nil {
		if _, statErr := os.Stat(entry); statErr == nil {
			return entry + " is a real directory, not a link into the store"
		}
		return entry + " is missing"
	}
	target := *link
	resolvedTarget := target
	if absolute, absErr := filepath.Abs(resolvedTarget); absErr == nil {
		resolvedTarget = absolute
	}
	resolvedTarget = filepath.Clean(resolvedTarget)
	resolvedStored := stored
	if absolute, absErr := filepath.Abs(resolvedStored); absErr == nil {
		resolvedStored = absolute
	}
	if resolvedTarget == resolvedStored {
		return ""
	}
	return entry + " points at " + target + ", not " + stored
}
