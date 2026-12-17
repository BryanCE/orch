package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// skillPlacement reports where one packaged skill landed.
type skillPlacement struct {
	Path   string `json:"path"`
	Target string `json:"target,omitempty"`
}

// SkillRoots names the store holding real skill files and the harness directories linked to it.
type SkillRoots struct {
	Store string   `json:"store"`
	Link  []string `json:"link"`
}

// ResolveSkillRoot expands a configured skill root against the user's home directory.
func ResolveSkillRoot(getenv func(string) string, root string) string {
	expanded := shared.ExpandHome(getenv, root)
	return js.ResolvePath(shared.HomeDir(getenv), expanded)
}

// PackagedSkillNames returns the packaged skill directory names in sorted order.
func PackagedSkillNames(files fs.FS) []string {
	entries, err := fs.ReadDir(files, "skills")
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

// SkillDigest returns one digest over a skill directory's paths and bytes.
func SkillDigest(dir string) (string, error) {
	return SkillDigestFS(os.DirFS(filepath.Dir(dir)), filepath.Base(dir))
}

// SkillDigestFS returns one digest over a packaged skill's paths and bytes.
func SkillDigestFS(files fs.FS, source string) (string, error) {
	var paths []string
	err := fs.WalkDir(files, source, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			relative := strings.TrimPrefix(file, source+"/")
			paths = append(paths, relative)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)
	hash := sha256.New()
	write := func(data []byte) error {
		_, err := hash.Write(data)
		return err
	}
	for _, relative := range paths {
		data, err := fs.ReadFile(files, path.Join(source, relative))
		if err != nil {
			return "", err
		}
		if err := write([]byte(relative)); err != nil {
			return "", err
		}
		if err := write([]byte{0}); err != nil {
			return "", err
		}
		if err := write(data); err != nil {
			return "", err
		}
		if err := write([]byte{0}); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(hash.Sum(nil))[:12], nil
}

// DescribeSkillPlacement renders one placement for setup output.
func DescribeSkillPlacement(placement skillPlacement) string {
	if placement.Target == "" {
		return placement.Path
	}
	return placement.Path + " " + util.ARROW + " " + placement.Target
}

// InstallSkills writes packaged skills into the store and links each into every harness directory.
func InstallSkills(getenv func(string) string, roots SkillRoots, files fs.FS) ([]skillPlacement, error) {
	store := ResolveSkillRoot(getenv, roots.Store)
	placements := []skillPlacement{}
	for _, name := range PackagedSkillNames(files) {
		stored := filepath.Join(store, name)
		if err := os.MkdirAll(store, 0o755); err != nil {
			return nil, err
		}
		if err := os.RemoveAll(stored); err != nil {
			return nil, err
		}
		if err := copySkill(files, path.Join("skills", name), stored); err != nil {
			return nil, err
		}
		placements = append(placements, skillPlacement{Path: stored})
		for _, root := range roots.Link {
			destination := filepath.Join(ResolveSkillRoot(getenv, root), name)
			if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
				return nil, err
			}
			if err := os.RemoveAll(destination); err != nil {
				return nil, err
			}
			if err := util.LinkDir(run.Exec, stored, destination); err != nil {
				return nil, err
			}
			placements = append(placements, skillPlacement{Path: destination, Target: stored})
		}
	}
	return placements, nil
}

func copySkill(files fs.FS, source, destination string) error {
	return fs.WalkDir(files, source, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel := strings.TrimPrefix(file, source+"/")
		target := destination
		if rel != "" {
			target = filepath.Join(destination, filepath.FromSlash(rel))
		}
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(files, file)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
