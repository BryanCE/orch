package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// SkillPlacement reports where one packaged skill landed.
type SkillPlacement struct {
	Path   string  `json:"path"`
	Target *string `json:"target"`
}

// SkillRoots names the store holding real skill files and the harness directories linked to it.
type SkillRoots struct {
	Store string   `json:"store"`
	Link  []string `json:"link"`
}

// ResolveSkillRoot expands a configured skill root against the user's home directory.
func ResolveSkillRoot(getenv func(string) string, root string) string {
	expanded := shared.ExpandHome(getenv, root)
	if filepath.IsAbs(expanded) {
		return filepath.Clean(expanded)
	}
	return filepath.Clean(filepath.Join(shared.HomeDir(getenv), expanded))
}

// PackagedSkillNames returns the packaged skill directory names in disk order.
func PackagedSkillNames(pkgRoot string) []string {
	dir := filepath.Join(pkgRoot, "skills")
	opened, err := os.Open(dir)
	if err != nil {
		return []string{}
	}
	defer opened.Close()
	entries, err := opened.Readdir(-1)
	if err != nil {
		return []string{}
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names
}

// SkillLinkTarget reads where a harness skill entry points, or nil when it is not a link.
func SkillLinkTarget(entry string) *string {
	target, err := os.Readlink(entry)
	if err != nil {
		return nil
	}
	return &target
}

func skillFiles(dir, prefix string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	var result []string
	for _, entry := range entries {
		relative := filepath.ToSlash(filepath.Join(prefix, entry.Name()))
		if entry.IsDir() {
			nested, err := skillFiles(filepath.Join(dir, entry.Name()), relative)
			if err != nil {
				return nil, err
			}
			result = append(result, nested...)
		} else {
			result = append(result, relative)
		}
	}
	return result, nil
}

// SkillDigest returns one digest over a skill directory's paths and bytes.
func SkillDigest(dir string) (string, error) {
	paths, err := skillFiles(dir, "")
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	for _, relative := range paths {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(relative)))
		if err != nil {
			return "", err
		}
		_, _ = hash.Write([]byte(relative))
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write(data)
		_, _ = hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))[:12], nil
}

// DescribeSkillPlacement renders one placement for setup output.
func DescribeSkillPlacement(placement SkillPlacement) string {
	if placement.Target == nil {
		return placement.Path
	}
	return placement.Path + " " + util.ARROW + " " + *placement.Target
}

// InstallSkills writes packaged skills into the store and links each into every harness directory.
func InstallSkills(getenv func(string) string, roots SkillRoots, pkgRoot string) ([]SkillPlacement, error) {
	store := ResolveSkillRoot(getenv, roots.Store)
	placements := []SkillPlacement{}
	for _, name := range PackagedSkillNames(pkgRoot) {
		stored := filepath.Join(store, name)
		if err := os.MkdirAll(store, 0o755); err != nil {
			return nil, err
		}
		if err := os.RemoveAll(stored); err != nil {
			return nil, err
		}
		if err := copySkill(filepath.Join(pkgRoot, "skills", name), stored); err != nil {
			return nil, err
		}
		placements = append(placements, SkillPlacement{Path: stored})
		for _, root := range roots.Link {
			destination := filepath.Join(ResolveSkillRoot(getenv, root), name)
			if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
				return nil, err
			}
			if err := os.RemoveAll(destination); err != nil {
				return nil, err
			}
			if err := os.Symlink(stored, destination); err != nil {
				return nil, err
			}
			target := stored
			placements = append(placements, SkillPlacement{Path: destination, Target: &target})
		}
	}
	return placements, nil
}

func copySkill(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}
