// Package server ports daemon/server operations.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CheckRelease reports which release the configured channel points at against the installed orch.
func CheckRelease(ctx context.Context, settings types.UpdateSettings, installed util.PackageManifest, client *http.Client) (release orchd.UpdateCheckResult, err error) {
	tags, err := fetchRegistryTags(ctx, settings, installed, client)
	if err != nil {
		return orchd.UpdateCheckResult{}, err
	}
	latest, err := pickChannelVersion(settings, tags)
	if err != nil {
		return orchd.UpdateCheckResult{}, err
	}
	if latest == nil {
		return orchd.UpdateCheckResult{}, explainMissingRelease(settings, installed.Name)
	}
	comparison, err := shared.CompareVersions(*latest, installed.Version)
	if err != nil {
		return orchd.UpdateCheckResult{}, err
	}
	return orchd.UpdateCheckResult{Name: installed.Name, Installed: installed.Version, Latest: *latest, Channel: string(settings.Channel), Newer: comparison > 0}, nil
}

// fetchRegistryTags reads the dist-tags the registry publishes for the installed package.
func fetchRegistryTags(ctx context.Context, settings types.UpdateSettings, installed util.PackageManifest, client *http.Client) (tags map[string]string, err error) {
	base := strings.TrimRight(settings.RegistryURL, "/")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+url.PathEscape(installed.Name), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("accept", "application/vnd.npm.install-v1+json")
	timeout := time.Duration(settings.FetchTimeoutMS) * time.Millisecond
	if client == nil {
		client = &http.Client{}
	}
	if timeout > 0 {
		copyClient := *client
		copyClient.Timeout = timeout
		client = &copyClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("could not reach %s to check for a newer orch: %w", settings.RegistryURL, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("%s answered %d for %s: it is not published there, or the registry is down", settings.RegistryURL, response.StatusCode, installed.Name)
	}
	var payload struct {
		Tags map[string]string `json:"dist-tags"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil || payload.Tags == nil {
		return nil, fmt.Errorf("%s sent no dist-tags for %s", settings.RegistryURL, installed.Name)
	}
	return payload.Tags, nil
}

// pickChannelVersion is the newest version among the tags the configured channel follows, or nil when there is none.
func pickChannelVersion(settings types.UpdateSettings, tags map[string]string) (*string, error) {
	followed := []string{"latest"}
	if settings.Channel == types.UpdateChannelBeta {
		followed = []string{"beta", "latest"}
	}
	var latest *string
	for _, tag := range followed {
		version, ok := tags[tag]
		if !ok {
			continue
		}
		if latest == nil {
			latest = &version
			continue
		}
		comparison, err := shared.CompareVersions(version, *latest)
		if err != nil {
			return nil, err
		}
		if comparison > 0 {
			latest = &version
		}
	}
	return latest, nil
}

// explainMissingRelease is the error for a channel that has no release to offer.
func explainMissingRelease(settings types.UpdateSettings, installedName string) error {
	message := fmt.Sprintf("%s has no %s release yet", installedName, settings.Channel)
	if settings.Channel == types.UpdateChannelStable {
		message += ": set update.channel to beta to follow the betas"
	}
	return fmt.Errorf("%s", message)
}

// commandInstaller runs the configured install command with name@version appended.
func commandInstaller(ctx context.Context, settings types.UpdateSettings, spec string, runner run.Runner) error {
	if len(settings.InstallCommand) == 0 {
		return fmt.Errorf("update.install_command is empty")
	}
	command := run.Command{Name: settings.InstallCommand[0], Args: append(append([]string{}, settings.InstallCommand[1:]...), spec)}
	output, err := runner(ctx, command)
	if err == nil {
		return nil
	}
	if len(output) > 4000 {
		output = output[len(output)-4000:]
	}
	why := "exited 1"
	return fmt.Errorf("%s %s %s:\n%s", strings.Join(settings.InstallCommand, " "), spec, why, strings.TrimSpace(string(output)))
}

// UpdateOrch installs the release the human confirmed, then hands orchd to the installed code.
func UpdateOrch(ctx context.Context, settings types.UpdateSettings, installed util.PackageManifest, client *http.Client, params UpdateParams, runner run.Runner, restart func()) (orchd.UpdateResult, error) {
	if params.ActorIsOperator != true {
		return orchd.UpdateResult{}, fmt.Errorf("only the human updates orch: run orch update in your own terminal.")
	}
	release, err := CheckRelease(ctx, settings, installed, client)
	if err != nil {
		return orchd.UpdateResult{}, err
	}
	if !release.Newer {
		return orchd.UpdateResult{Installed: release.Installed, Updated: false}, nil
	}
	if release.Latest != params.Version {
		return orchd.UpdateResult{}, fmt.Errorf("the %s release is now %s, not %s: run orch update again.", release.Channel, release.Latest, params.Version)
	}
	if err := commandInstaller(ctx, settings, release.Name+"@"+release.Latest, runner); err != nil {
		return orchd.UpdateResult{}, err
	}
	restart()
	return orchd.UpdateResult{Installed: release.Latest, Updated: true}, nil
}

// UpdateParams is the confirmed release and whether the caller is the operator.
type UpdateParams struct {
	Version         string
	ActorIsOperator bool
}
