// `orch council`: convene agents on different models to review one subject, send each round,
// read the scores, and close it. The CLI parses and reports; orchd launches the members, sends
// the rounds and scores each review.
package index

import (
	"bytes"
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
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

func usageError(invocation cli.Invocation, reason *string) error {
	return cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
}

func reasonText(text string) *string { return &text }

// councilCwd returns the directory a council is named from: `--dir`, or this one.
func councilCwd(invocation cli.Invocation) (string, error) {
	if dir := invocation.Flags.Value("--dir"); dir != nil {
		return *dir, nil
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

// stopOf reads the stop rule orchd answered with.
func stopOf(stop orchd.CouncilStop) (council.CouncilStopResult, error) {
	encoded, err := json.Marshal(stop)
	if err != nil {
		return council.CouncilStopResult{}, err
	}
	var result council.CouncilStopResult
	err = json.Unmarshal(encoded, &result)
	return result, err
}

func printJSON(value any) error {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return err
	}
	_, err := os.Stdout.Write(out.Bytes())
	return err
}

func deliveryOf(key, member, id string, ack orchd.DeliveryAck, action commands.DeliveryAction) commands.Delivery {
	return commands.Delivery{Target: key, Name: member, Action: action, ID: id, Ack: types.DeliveryAck(ack)}
}

// sendRound sends a round and reports each member's delivery.
func sendRound(ctx context.Context, client types.DaemonClient, params wire.CouncilRoundParams, asJSON bool) error {
	sent, err := commands.WriteRpc[wire.CouncilRoundResult](ctx, client, "council-round", params, types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(sent)
	}
	for _, delivery := range sent.Deliveries {
		if err := commands.WriteDelivery(deliveryOf(delivery.Key, delivery.Member, delivery.Id, delivery.Ack, commands.DeliveryActionDispatch), commands.DeliveryOptions{JSON: false}); err != nil {
			return err
		}
	}
	stop, err := stopOf(sent.Stop)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Round %d of council %s went to %d of its members. The council stops %s.\n", sent.Round, params.Name, len(sent.Deliveries), council.StopRule(stop))
	for _, refusal := range sent.Refused {
		fmt.Fprintf(os.Stdout, "Round %d did not reach %s: %s\n", sent.Round, refusal.Member, refusal.Reason)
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
		return members{}, cli.UsageErrorFor(flags.At.Command, flags.At.Path, reasonText("--model and --harness go with named members; name them, or drop the flag to convene the council.models lineup"))
	}
	lineup := council.CouncilLineup(name, current.Council.Models)
	if len(lineup) == 0 {
		return members{}, cli.UsageErrorFor(flags.At.Command, flags.At.Path, reasonText("no member to convene: the council.models setting is empty. Set it with orch settings council.models, or name the members"))
	}
	out := members{positional: make([]string, len(lineup)), modelFlags: make([]string, len(lineup)), harnessFlags: make([]string, len(lineup))}
	for i, member := range lineup {
		out.positional[i] = member.Name
		out.modelFlags[i] = member.Model
		out.harnessFlags[i] = string(member.Harness)
	}
	return out, nil
}

// conveneAnswer is what orchd answers a council-convene ask with.
type conveneAnswer struct {
	Outcome string             `json:"outcome"`
	Text    string             `json:"text"`
	Spawned spawnindex.Spawned `json:"spawned"`
}

func convene(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	client := commands.DaemonClientOf(services)
	if len(invocation.Positional) == 0 {
		return usageError(invocation, nil)
	}
	name, named := invocation.Positional[0], invocation.Positional[1:]
	prompt := invocation.Flags.Value("--prompt")
	if prompt == nil {
		return usageError(invocation, reasonText("a council reviews a subject; say what it is with --prompt"))
	}
	// The lineup, its allowlist and the launch read the council's directory's project settings.
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	install := settings.InstallManagerOf(services.Settings)
	project, err := settings.ProjectSettings(cwd, install, nil)
	if err != nil {
		return err
	}
	current := project.Settings
	flags, err := spawn.SpawnFlagsOf(invocation)
	if err != nil {
		return err
	}
	// The members launch as a spawn's agents do, so the same flags resolve them. The subject is
	// the round's, never a launch prompt: orchd sends it once every member is recorded.
	who, err := membersOf(flags, name, named, current)
	if err != nil {
		return err
	}
	flags.Positional, flags.ModelFlags, flags.HarnessFlags = who.positional, who.modelFlags, who.harnessFlags
	flags.PromptFlags, flags.WithPaths = []string{}, []string{}
	request, err := spawn.ResolveSpawnSettings(flags, current)
	if err != nil {
		return err
	}
	subject, err := subjectOf(invocation, *prompt)
	if err != nil {
		return err
	}
	params := request.Params
	tiles := make([]orchd.TileAgent, len(params.Agents))
	for i, agent := range params.Agents {
		tiles[i] = orchd.TileAgent{Name: agent.Name, Harness: agent.Harness, Model: agent.Model, Thinking: agent.Thinking}
	}
	budget := spawnindex.LaunchBudgetMs(current, len(params.Agents), false)
	convened, err := commands.WriteRpc[conveneAnswer](ctx, client, "council-convene", wire.CouncilConveneParams{
		Name: name, Cwd: params.Cwd, Form: params.Form, Plexer: params.Plexer, Tab: params.Tab, Space: params.Space, Members: tiles,
	}, types.WriteGovernance{}, &budget)
	if err != nil {
		return err
	}
	if convened.Outcome == "answer" {
		spawnindex.AnswerNoEnvironmentRole(request.JSON, convened.Text)
		return nil
	}
	if err := spawnindex.ReportSpawned(ctx, services, request, convened.Spawned); err != nil {
		return err
	}
	return sendRound(ctx, client, wire.CouncilRoundParams{Name: name, Cwd: params.Cwd, Subject: subject}, request.JSON)
}

func round(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) < 2 {
		return usageError(invocation, nil)
	}
	name, words := invocation.Positional[0], invocation.Positional[1:]
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	subject, err := subjectOf(invocation, strings.Join(words, " "))
	if err != nil {
		return err
	}
	return sendRound(ctx, commands.DaemonClientOf(services), wire.CouncilRoundParams{Name: name, Cwd: cwd, Subject: subject}, invocation.Flags.Has("--json"))
}

// message sends `orch council message`: one message to every member still writing the current round.
func message(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) < 2 {
		return usageError(invocation, nil)
	}
	name, words := invocation.Positional[0], invocation.Positional[1:]
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	sent, err := commands.WriteRpc[wire.CouncilMessageResult](ctx, commands.DaemonClientOf(services), "council-message", wire.CouncilMessageParams{Name: name, Cwd: cwd, Text: strings.Join(words, " ")}, types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		return printJSON(sent)
	}
	for _, delivery := range sent.Deliveries {
		if err := commands.WriteDelivery(deliveryOf(delivery.Key, delivery.Member, delivery.Id, delivery.Ack, commands.DeliveryActionMessage), commands.DeliveryOptions{JSON: false}); err != nil {
			return err
		}
	}
	for _, refusal := range sent.Refused {
		fmt.Fprintf(os.Stdout, "The message did not reach %s: %s\n", refusal.Member, refusal.Reason)
	}
	if len(sent.Finished) > 0 {
		fmt.Fprintf(os.Stdout, "Finished round %d already, so not messaged: %s. Say it to them in the text of the next round.\n", sent.Round, strings.Join(sent.Finished, ", "))
	}
	return nil
}

// scoreCell returns one review as a table cell: its score, `running` until its run finishes, `?` when its file carried none.
func scoreCell(review *orchd.CouncilReview) string {
	if review == nil {
		return "-"
	}
	if review.Score != nil {
		return fmt.Sprint(*review.Score)
	}
	if review.ScoredAt == nil {
		return "running"
	}
	return "?"
}

func reviewScores(reviews []orchd.CouncilReview) []council.ReviewScore {
	scores := make([]council.ReviewScore, len(reviews))
	for i, review := range reviews {
		if review.Score != nil {
			score := float64(*review.Score)
			scores[i].Score = &score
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
		if review.Cost != nil {
			sum += *review.Cost
			hasCost = true
		}
	}
	if !hasCost {
		return commands.FormatCost(nil)
	}
	return commands.FormatCost(&sum)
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

// RenderScores renders a council's scores: a row per member, a column per round, and under the table what was
// wrong with each round file that carried no score.
func RenderScores(scores orchd.CouncilScoresResult) (string, error) {
	seen := map[int64]struct{}{}
	rounds := []int64{}
	for _, review := range scores.Reviews {
		if _, ok := seen[review.Round]; !ok {
			seen[review.Round] = struct{}{}
			rounds = append(rounds, review.Round)
		}
	}
	sort.Slice(rounds, func(i, j int) bool { return rounds[i] < rounds[j] })
	state := "closed"
	if scores.ClosedAt == nil {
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
	if scores.Stopped != nil {
		stopped = append(stopped, fmt.Sprintf("Council %s %s.", scores.Name, *scores.Stopped))
	}
	rows := make([][]string, 0, len(scores.Members)+1)
	for _, member := range scores.Members {
		own := []orchd.CouncilReview{}
		for _, review := range scores.Reviews {
			if review.Member == member {
				own = append(own, review)
			}
		}
		model := "-"
		for _, review := range own {
			if review.Model != nil {
				model = *review.Model
			}
		}
		row := []string{member, model}
		for _, number := range rounds {
			var found *orchd.CouncilReview
			for i := range own {
				if own[i].Round == number {
					found = &own[i]
					break
				}
			}
			row = append(row, scoreCell(found))
		}
		rows = append(rows, append(row, totalCost(own)))
	}
	mean := []string{"mean", ""}
	for _, number := range rounds {
		mean = append(mean, meanCell(reviewsOfRound(scores.Reviews, number)))
	}
	rows = append(rows, append(mean, totalCost(scores.Reviews)))
	headers := []string{"MEMBER", "MODEL"}
	caps := []int{30, 40}
	for _, number := range rounds {
		headers = append(headers, fmt.Sprintf("R%d", number))
		caps = append(caps, 8)
	}
	headers = append(headers, "COST")
	caps = append(caps, 10)
	lines := []string{title, table.RenderTable(headers, rows, caps)}
	for _, review := range scores.Reviews {
		if review.Problem != nil {
			lines = append(lines, fmt.Sprintf("Round %d, %s: %s.", review.Round, review.Member, *review.Problem))
		}
	}
	return strings.Join(append(lines, stopped...), "\n"), nil
}

func scoresCommand(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return usageError(invocation, nil)
	}
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	result, err := commands.ReadRpc[wire.CouncilScoresResult](ctx, commands.DaemonClientOf(services), "council-scores", wire.CouncilScoresParams{Name: invocation.Positional[0], Cwd: cwd}, nil)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		encoded, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, string(encoded))
		return err
	}
	text, err := RenderScores(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, text)
	return err
}

func closeCommand(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return usageError(invocation, nil)
	}
	name := invocation.Positional[0]
	cwd, err := councilCwd(invocation)
	if err != nil {
		return err
	}
	result, err := commands.WriteRpc[wire.CouncilCloseResult](ctx, commands.DaemonClientOf(services), "council-close", wire.CouncilCloseParams{Name: name, Cwd: cwd}, types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	closed := result.Closed
	if closed == nil {
		closed = []string{}
	}
	if invocation.Flags.Has("--json") {
		return printJSON(struct {
			Council string   `json:"council"`
			Closed  []string `json:"closed"`
		}{Council: name, Closed: closed})
	}
	if len(closed) == 0 {
		fmt.Fprintf(os.Stdout, "Closed council %s. No member was still running.\n", name)
		return nil
	}
	fmt.Fprintf(os.Stdout, "Closed council %s and its members: %s.\n", name, strings.Join(closed, ", "))
	return nil
}

// CmdCouncil runs `orch council <convene|round|message|scores|close>`.
func CmdCouncil(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("council", args)
	if err != nil {
		return err
	}
	switch invocation.Command.Name {
	case "convene":
		return convene(ctx, services, invocation)
	case "round":
		return round(ctx, services, invocation)
	case "message":
		return message(ctx, services, invocation)
	case "scores":
		return scoresCommand(ctx, services, invocation)
	case "close":
		return closeCommand(ctx, services, invocation)
	default:
		return usageError(invocation, nil)
	}
}
