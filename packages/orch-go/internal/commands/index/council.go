// `orch council`: convene agents on different models to review one subject, send each round,
// read the scores, and close it. The CLI parses and reports; orchd launches the members, sends
// the rounds and scores each review.
package index

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

func usageError(invocation cli.Invocation, reason string) error {
	return cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
}

// councilCwd returns the directory a council is named from: `--dir`, or this one.
func councilCwd(invocation cli.Invocation) (string, error) {
	if dir, given := invocation.Flags.Value("--dir"); given {
		return dir, nil
	}
	return os.Getwd()
}

// subjectOf returns what the members are told for a round: the convener's text, with where `--with` points.
func subjectOf(invocation cli.Invocation, text string) (string, error) {
	paths := invocation.Flags.Values("--with")
	references := make([]types.ContextReference, len(paths))
	for i, path := range paths {
		reference, err := commands.ContextReference(path)
		if err != nil {
			return "", err
		}
		references[i] = reference
	}
	return workerprompt.TaskWithReferences(text, references), nil
}

// stopOf reads the stop rule orchd answered with, one field per rule.
func stopOf(stop orchd.CouncilStop) (council.CouncilStopResult, error) {
	variant, err := stop.Variant()
	if err != nil {
		return council.CouncilStopResult{}, err
	}
	var stopped council.CouncilStopResult
	switch rule := variant.(type) {
	case orchd.CouncilStopRounds:
		stopped = council.CouncilStopResult{Stop: string(rule.Stop), Rounds: int(rule.Rounds)}
	case orchd.CouncilStopScore:
		stopped = council.CouncilStopResult{Stop: string(rule.Stop), TargetScore: rule.TargetScore, Patience: int(rule.Patience)}
	}
	return stopped, nil
}

func deliveryOf(key, member, id string, ack orchd.DeliveryAck, action shared.DeliveryAction) orchd.DispatchOutput {
	return orchd.DispatchOutput{Target: key, Name: member, Action: orchd.DispatchOutputAction(action), Id: id, Ack: ack}
}

func sendCouncilRequest[R any](ctx context.Context, out *output.Output, client types.DaemonClient, call wire.Call[R]) (R, error) {
	return commands.WriteRpc(ctx, out, client, call, types.WriteGovernance{}, nil)
}

// sendRound sends a round and reports each member's delivery.
func sendRound(ctx context.Context, out *output.Output, client types.DaemonClient, params wire.CouncilRoundParams, asJSON bool) error {
	sent, err := sendCouncilRequest(ctx, out, client, wire.CouncilRoundCall(params))
	if err != nil {
		return err
	}
	if err := printCouncilDeliveries(out, sent, sent.Deliveries, asJSON, shared.DeliveryActionDispatch); err != nil {
		return err
	}
	if asJSON {
		return nil
	}
	stop, err := stopOf(sent.Stop)
	if err != nil {
		return err
	}
	out.Print(fmt.Sprintf("Round %d of council %s went to %d of its members. The council stops %s.\n", sent.Round, params.Name, len(sent.Deliveries), council.StopRule(stop)))
	for _, refusal := range sent.Refused {
		out.Print(fmt.Sprintf("Round %d did not reach %s: %s\n", sent.Round, refusal.Member, refusal.Reason))
	}
	return nil
}

// members is who sits on the council, with the launch flags that go with them.
type members struct {
	positional   []string
	modelFlags   []string
	harnessFlags []string
}

// membersOf returns who sits on the council: the members the convener named, each on the model its flags give,
// or the lineup `council.models` holds when it named none.
func membersOf(flags spawn.SpawnFlags, name string, named []string, current types.OrchSettings) (members, error) {
	if len(named) > 0 {
		return members{positional: append([]string{}, named...), modelFlags: flags.ModelFlags, harnessFlags: flags.HarnessFlags}, nil
	}
	if len(flags.ModelFlags) > 0 || len(flags.HarnessFlags) > 0 {
		return members{}, cli.UsageErrorFor(flags.At.Command, flags.At.Path, "--model and --harness go with named members; name them, or drop the flag to convene the council.models lineup")
	}
	lineup := council.CouncilLineup(name, current.Council.Models)
	if len(lineup) == 0 {
		return members{}, cli.UsageErrorFor(flags.At.Command, flags.At.Path, "no member to convene: the council.models setting is empty. Set it with orch settings council.models, or name the members")
	}
	out := members{positional: make([]string, len(lineup)), modelFlags: make([]string, len(lineup)), harnessFlags: make([]string, len(lineup))}
	for i, member := range lineup {
		out.positional[i] = member.Name
		out.modelFlags[i] = member.Model
		out.harnessFlags[i] = string(member.Harness)
	}
	return out, nil
}

// conveneProjectSettings returns the project settings the council's lineup, allowlist and launch read, from the council's directory.
func conveneProjectSettings(reg *settings.Registry, services types.Services, invocation cli.Invocation) (types.OrchSettings, error) {
	cwd, err := councilCwd(invocation)
	if err != nil {
		return types.OrchSettings{}, err
	}
	return settings.WithGlobalManager(services.Settings, func(install types.SettingsManager) (types.OrchSettings, error) {
		project, err := settings.ProjectSettings(reg, cwd, install, settings.ReadProjectFile)
		if err != nil {
			return types.OrchSettings{}, err
		}
		return project.Settings, nil
	})
}

// conveneRequestOf resolves the members' launch from the convener's flags, and the round's subject from its text.
func conveneRequestOf(invocation cli.Invocation, current types.OrchSettings, name string, named []string, prompt string) (spawn.SpawnRequest, string, error) {
	flags, err := spawn.SpawnFlagsOf(invocation)
	if err != nil {
		return spawn.SpawnRequest{}, "", err
	}
	// The members launch as a spawn's agents do, so the same flags resolve them. The subject is
	// the round's, never a launch prompt: orchd sends it once every member is recorded.
	who, err := membersOf(flags, name, named, current)
	if err != nil {
		return spawn.SpawnRequest{}, "", err
	}
	flags.Positional, flags.ModelFlags, flags.HarnessFlags = who.positional, who.modelFlags, who.harnessFlags
	flags.PromptFlags, flags.WithPaths = []string{}, []string{}
	request, err := spawn.ResolveSpawnSettings(flags, current)
	if err != nil {
		return spawn.SpawnRequest{}, "", err
	}
	subject, err := subjectOf(invocation, prompt)
	if err != nil {
		return spawn.SpawnRequest{}, "", err
	}
	return request, subject, nil
}

// conveneOutcome answers a convene the daemon held as an answer, or reports the members it launched and sends them the round.
func conveneOutcome(ctx context.Context, out *output.Output, services types.Services, request spawn.SpawnRequest, name, subject string, convened orchd.CouncilConveneResult) error {
	variant, err := convened.Variant()
	if err != nil {
		return err
	}
	switch outcome := variant.(type) {
	case orchd.EnvironmentAnswer:
		spawnindex.AnswerNoEnvironmentRole(request.JSON, outcome.Text)
		return nil
	case orchd.CouncilConveneResultConvened:
		if err := spawnindex.ReportSpawned(ctx, out, services, request, outcome.Spawned); err != nil {
			return err
		}
		return sendRound(ctx, out, commands.DaemonClientOf(services), wire.CouncilRoundParams{Name: name, Cwd: request.Params.Cwd, Subject: subject}, request.JSON)
	}
	return fmt.Errorf("council-convene: unknown outcome %T", variant)
}

func convene(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, invocation cli.Invocation) error {
	client := commands.DaemonClientOf(services)
	if len(invocation.Positional) == 0 {
		return usageError(invocation, "")
	}
	name, named := invocation.Positional[0], invocation.Positional[1:]
	prompt, given := invocation.Flags.Value("--prompt")
	if !given {
		return usageError(invocation, "a council reviews a subject; say what it is with --prompt")
	}
	current, err := conveneProjectSettings(reg, services, invocation)
	if err != nil {
		return err
	}
	request, subject, err := conveneRequestOf(invocation, current, name, named, prompt)
	if err != nil {
		return err
	}
	params := request.Params
	tiles := make([]orchd.TileAgent, len(params.Agents))
	for i, agent := range params.Agents {
		tiles[i] = orchd.TileAgent{Name: agent.Name, Harness: agent.Harness, Model: agent.Model, Thinking: agent.Thinking}
	}
	budget := spawnindex.LaunchBudgetMs(current, len(params.Agents), false)
	convened, err := commands.WriteRpc(ctx, out, client, wire.CouncilConveneCall(wire.CouncilConveneParams{
		Name: name, Cwd: params.Cwd, Form: params.Form, Plexer: params.Plexer, Tab: params.Tab, Space: params.Space, Members: tiles,
	}), types.WriteGovernance{}, &budget)
	if err != nil {
		return err
	}
	return conveneOutcome(ctx, out, services, request, name, subject, convened)
}

func councilTextRequest(invocation cli.Invocation) (name, cwd, text string, err error) {
	if len(invocation.Positional) < 2 {
		return "", "", "", usageError(invocation, "")
	}
	name = invocation.Positional[0]
	cwd, err = councilCwd(invocation)
	if err != nil {
		return "", "", "", err
	}
	return name, cwd, strings.Join(invocation.Positional[1:], " "), nil
}

func round(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	name, cwd, text, err := councilTextRequest(invocation)
	if err != nil {
		return err
	}
	subject, err := subjectOf(invocation, text)
	if err != nil {
		return err
	}
	return sendRound(ctx, out, commands.DaemonClientOf(services), wire.CouncilRoundParams{Name: name, Cwd: cwd, Subject: subject}, invocation.Flags.Has("--json"))
}

// message sends `orch council message`: one message to every member still writing the current round.
func message(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	name, cwd, text, err := councilTextRequest(invocation)
	if err != nil {
		return err
	}
	sent, err := sendCouncilRequest(ctx, out, commands.DaemonClientOf(services), wire.CouncilMessageCall(wire.CouncilMessageParams{Name: name, Cwd: cwd, Text: text}))
	if err != nil {
		return err
	}
	asJSON := invocation.Flags.Has("--json")
	if err := printCouncilDeliveries(out, sent, sent.Deliveries, asJSON, shared.DeliveryActionMessage); err != nil {
		return err
	}
	if asJSON {
		return nil
	}
	for _, refusal := range sent.Refused {
		out.Print(fmt.Sprintf("The message did not reach %s: %s\n", refusal.Member, refusal.Reason))
	}
	if len(sent.Finished) > 0 {
		out.Print(fmt.Sprintf("Finished round %d already, so not messaged: %s. Say it to them in the text of the next round.\n", sent.Round, strings.Join(sent.Finished, ", ")))
	}
	return nil
}

// scoreCell returns one review as a table cell: its score, `running` until its run finishes, `?` when its file carried none.
func scoreCell(review *orchd.CouncilReview) string {
	if review == nil {
		return "-"
	}
	if review.Score.Set {
		return fmt.Sprint(review.Score.Value)
	}
	if !review.ScoredAt.Set {
		return "running"
	}
	return "?"
}

func reviewScores(reviews []orchd.CouncilReview) []council.ReviewScore {
	scores := make([]council.ReviewScore, len(reviews))
	for i, review := range reviews {
		if review.Score.Set {
			score := float64(review.Score.Value)
			scores[i].Score = orchd.Some(score)
		}
	}
	return scores
}

// meanCell returns the mean of a round's scores to one decimal, or a dash when it has none yet.
func meanCell(reviews []orchd.CouncilReview) string {
	mean := council.RoundMean(reviewScores(reviews))
	if mean == nil {
		return "-"
	}
	return fmt.Sprintf("%.1f", *mean)
}

func totalCost(reviews []orchd.CouncilReview) string {
	var sum float64
	hasCost := false
	for _, review := range reviews {
		if review.Cost.Set {
			sum += review.Cost.Value
			hasCost = true
		}
	}
	if !hasCost {
		return commands.FormatCost(orchd.Optional[float64]{})
	}
	return commands.FormatCost(orchd.Some(sum))
}

func reviewsOfRound(reviews []orchd.CouncilReview, number int64) []orchd.CouncilReview {
	out := []orchd.CouncilReview{}
	for _, review := range reviews {
		if review.Round == number {
			out = append(out, review)
		}
	}
	return out
}

// renderScores renders a council's scores: a row per member, a column per round, and under the table what was
// wrong with each round file that carried no score.
func renderScores(scores orchd.CouncilScoresResult) (string, error) {
	rounds := councilRoundNumbers(scores.Reviews)
	state := "closed"
	if !scores.ClosedAt.Set {
		state = "open"
	}
	stop, err := stopOf(scores.Stop)
	if err != nil {
		return "", err
	}
	title := fmt.Sprintf("Council %s, %s. %d rounds run. It stops %s. Scores are out of %d.", scores.Name, state, len(rounds), council.StopRule(stop), scores.Scale)
	if len(rounds) == 0 {
		return title, nil
	}
	stopped := []string{}
	if scores.Stopped.Set {
		stopped = append(stopped, fmt.Sprintf("Council %s %s.", scores.Name, scores.Stopped.Value))
	}
	rows := make([][]string, 0, len(scores.Members)+1)
	for _, member := range scores.Members {
		rows = append(rows, memberScoreRow(scores.Reviews, member, rounds))
	}
	mean := []string{"mean", ""}
	for _, number := range rounds {
		mean = append(mean, meanCell(reviewsOfRound(scores.Reviews, number)))
	}
	rows = append(rows, append(mean, totalCost(scores.Reviews)))
	headers, caps := councilTableColumns(rounds)
	lines := append([]string{title, text.RenderTable(headers, rows, caps)}, roundProblemLines(scores.Reviews)...)
	return strings.Join(append(lines, stopped...), "\n"), nil
}

// councilRoundNumbers returns the rounds the reviews cover, each once, in order.
func councilRoundNumbers(reviews []orchd.CouncilReview) []int64 {
	seen := map[int64]struct{}{}
	rounds := []int64{}
	for _, review := range reviews {
		if _, ok := seen[review.Round]; !ok {
			seen[review.Round] = struct{}{}
			rounds = append(rounds, review.Round)
		}
	}
	sort.Slice(rounds, func(i, j int) bool { return rounds[i] < rounds[j] })
	return rounds
}

// memberModelOf returns the model a member's reviews name, or a dash when none names one.
func memberModelOf(own []orchd.CouncilReview) string {
	model := "-"
	for _, review := range own {
		if review.Model.Set {
			model = review.Model.Value
		}
	}
	return model
}

// reviewInRound returns a member's own review of one round, or nil when it has none.
func reviewInRound(own []orchd.CouncilReview, number int64) *orchd.CouncilReview {
	for i := range own {
		if own[i].Round == number {
			return &own[i]
		}
	}
	return nil
}

// memberScoreRow returns one member's table row: its model, a cell per round, then its cost.
func memberScoreRow(reviews []orchd.CouncilReview, member string, rounds []int64) []string {
	own := []orchd.CouncilReview{}
	for _, review := range reviews {
		if review.Member == member {
			own = append(own, review)
		}
	}
	row := []string{member, memberModelOf(own)}
	for _, number := range rounds {
		row = append(row, scoreCell(reviewInRound(own, number)))
	}
	return append(row, totalCost(own))
}

// councilTableColumns returns the score table's headers and column caps: a member, its model, a column per round, and the cost.
func councilTableColumns(rounds []int64) ([]string, []int) {
	headers := []string{"MEMBER", "MODEL"}
	caps := []int{30, 40}
	for _, number := range rounds {
		headers = append(headers, fmt.Sprintf("R%d", number))
		caps = append(caps, 8)
	}
	headers = append(headers, "COST")
	caps = append(caps, 10)
	return headers, caps
}

// roundProblemLines returns a line for each review whose round file carried no score, saying what was wrong with it.
func roundProblemLines(reviews []orchd.CouncilReview) []string {
	lines := []string{}
	for _, review := range reviews {
		if review.Problem.Set {
			lines = append(lines, fmt.Sprintf("Round %d, %s: %s.", review.Round, review.Member, review.Problem.Value))
		}
	}
	return lines
}

func scoresCommand(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return usageError(invocation, "")
	}
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	result, err := commands.ReadRpc(ctx, out, commands.DaemonClientOf(services), wire.CouncilScoresCall(wire.CouncilScoresParams{Name: invocation.Positional[0], Cwd: cwd}), nil)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		encoded, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		out.Print(string(encoded) + "\n")
		return nil
	}
	text, err := renderScores(result)
	if err != nil {
		return err
	}
	out.Print(text + "\n")
	return nil
}

func closeCommand(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return usageError(invocation, "")
	}
	name := invocation.Positional[0]
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	result, err := commands.WriteRpc(ctx, out, commands.DaemonClientOf(services), wire.CouncilCloseCall(wire.CouncilCloseParams{Name: name, Cwd: cwd}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	closed := result.Closed
	if closed == nil {
		closed = []string{}
	}
	if invocation.Flags.Has("--json") {
		return commands.PrintJSON(out, struct {
			Council string   `json:"council"`
			Closed  []string `json:"closed"`
		}{Council: name, Closed: closed}, false)
	}
	if len(closed) == 0 {
		out.Print(fmt.Sprintf("Closed council %s. No member was still running.\n", name))
		return nil
	}
	out.Print(fmt.Sprintf("Closed council %s and its members: %s.\n", name, strings.Join(closed, ", ")))
	return nil
}

func printCouncilDeliveries[T any](out *output.Output, result T, deliveries []orchd.CouncilDelivery, asJSON bool, action shared.DeliveryAction) error {
	if asJSON {
		return commands.PrintJSON(out, result, false)
	}
	for _, delivery := range deliveries {
		if err := shared.WriteDelivery(out, deliveryOf(delivery.Key, delivery.Member, delivery.Id, delivery.Ack, action), shared.DeliveryOptions{JSON: false}); err != nil {
			return err
		}
	}
	return nil
}

// cmdCouncil runs `orch council <convene|round|message|scores|close>`.
func cmdCouncil(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, args []string) error {
	return commands.RunSubcommand(ctx, services, "council", args, commands.Subcommands{
		"convene": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return convene(ctx, out, reg, services, invocation)
		},
		"round": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return round(ctx, out, services, invocation)
		},
		"message": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return message(ctx, out, services, invocation)
		},
		"scores": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return scoresCommand(ctx, out, services, invocation)
		},
		"close": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return closeCommand(ctx, out, services, invocation)
		},
	})
}
