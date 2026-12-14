// Package council is the council: agents on different models that review one subject and score
// it, round by round. orchd convenes one, sends each round, scores a member's round file when its
// run finishes, and closes it. Every member is a read-only agent whose output directory is its own
// directory under the council's.
package council

import (
	"context"
	"encoding/json"

	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"strings"
	"time"

	lib "github.com/BryanCE/orch/packages/orch-go/internal/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	selfhandler "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// askerKeys are the governed fields of a council request: who asks, as orchd stamped it.
var askerKeys = []string{"caller", "actor", "actorSpace", "actorIsOperator", "steal", "crossSpace"}

// Asker is the governed fields of a council request that the request carried, by their JSON names.
type Asker map[string]json.RawMessage

// reshape turns one value into another through the JSON both carry.

// asker is the governed fields a request carries.
// carriedField reads one field the asker carried, and refuses with missing when the request carried none.
func carriedField[T any](from Asker, key, missing string) (T, error) {
	var value T
	raw, found := from[key]
	if !found {
		return value, refusal.Die(missing)
	}
	err := json.Unmarshal(raw, &value)
	return value, err
}

func asker(params any) (Asker, error) {
	all, err := orchjson.Reshape[map[string]json.RawMessage](params)
	if err != nil {
		return nil, err
	}
	picked := Asker{}
	for _, key := range askerKeys {
		if value, carried := all[key]; carried && string(value) != "null" {
			picked[key] = value
		}
	}
	return picked, nil
}

// requestFrom is a request of the asker's, with fields set over the asker's own.
func requestFrom[T any](from Asker, fields map[string]any) (T, error) {
	merged := make(map[string]json.RawMessage, len(from)+len(fields))
	for key, value := range from {
		merged[key] = value
	}
	for key, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			var zero T
			return zero, err
		}
		merged[key] = encoded
	}
	return orchjson.Reshape[T](merged)
}

// councilRef is what every council request names: the council, and the directory it was convened from.
type councilRef struct {
	Name string
	Cwd  string
}

// accepted is the write that carried a text to a member.
type accepted struct {
	ID  string            `json:"id"`
	Ack orchd.DeliveryAck `json:"ack"`
}

// councilSent is what sending one text to a council's members came to.
type councilSent struct {
	Deliveries []orchd.CouncilDelivery `json:"deliveries"`
	Refused    []orchd.CouncilRefusal  `json:"refused"`
}

// SittingMember is a member that still runs, with the name it sits under.
type SittingMember struct {
	Member types.CouncilMember
	View   orchd.AgentView
}

// dbOf is the store orchd holds.
func dbOf(state *server.DaemonState) *store.Store {
	return state.Store.Get()
}

// sendToEach sends to each member on its own, so one member's refusal never hides what reached the others.
func sendToEach(ctx context.Context, members []SittingMember, send func(ctx context.Context, sitting SittingMember) (accepted, error)) councilSent {
	deliveries, errs := util.Concurrently(members, func(_ int, sitting SittingMember) (orchd.CouncilDelivery, error) {
		member := sitting.Member
		taken, err := send(ctx, sitting)
		if err != nil {
			return orchd.CouncilDelivery{}, err
		}
		return orchd.CouncilDelivery{Member: member.Name, Key: member.AgentId, Id: taken.ID, Ack: taken.Ack}, nil
	})
	sent := councilSent{Deliveries: []orchd.CouncilDelivery{}, Refused: []orchd.CouncilRefusal{}}
	for index, delivery := range deliveries {
		if errs[index] == nil {
			sent.Deliveries = append(sent.Deliveries, delivery)
		} else {
			sent.Refused = append(sent.Refused, orchd.CouncilRefusal{Member: members[index].Member.Name, Reason: util.ErrorMessage(errs[index])})
		}
	}
	return sent
}

// directoryOf is where the council a request names keeps its files.
func directoryOf(state *server.DaemonState, ref councilRef) (string, error) {
	project, err := state.Services.SettingsFor(&ref.Cwd)
	if err != nil {
		return "", err
	}
	return lib.CouncilDirectory(ref.Cwd, project.Settings.Council.Directory, ref.Name), nil
}

// councilNamed is the council a request names. One that was never convened from that directory is refused.
func councilNamed(ctx context.Context, state *server.DaemonState, ref councilRef) (types.CouncilRecord, error) {
	directory, err := directoryOf(state, ref)
	if err != nil {
		return types.CouncilRecord{}, err
	}
	found, err := dbOf(state).CouncilAt(ctx, directory)
	if err != nil {
		return types.CouncilRecord{}, err
	}
	if found == nil {
		return types.CouncilRecord{}, refusal.Die(fmt.Sprintf("no council named %s was convened here: %s belongs to none", ref.Name, directory))
	}
	return *found, nil
}

// sittingMembers is a council's members that still run, each with the name it sits under.
func sittingMembers(ctx context.Context, db *store.Store, council types.CouncilRecord) ([]SittingMember, error) {
	members, err := db.CouncilMembersOf(ctx, council.Id)
	if err != nil {
		return nil, err
	}
	sitting := []SittingMember{}
	for _, member := range members {
		view, err := db.AgentView(ctx, member.AgentId)
		if err != nil {
			return nil, err
		}
		if view != nil && view.EndedAt == nil {
			sitting = append(sitting, SittingMember{Member: member, View: *view})
		}
	}
	return sitting, nil
}

// stillWriting is the members of a council's last round still writing it.
func stillWriting(reviews []types.ReviewRecord, last int64) []string {
	writing := []string{}
	for _, review := range reviews {
		if review.Round == last && review.ScoredAt == nil {
			writing = append(writing, review.Member)
		}
	}
	return writing
}

// openCouncilState is an open council a request names, with its last round and every review.
type openCouncilState struct {
	council types.CouncilRecord
	last    int64
	reviews []types.ReviewRecord
	// writing is every member still writing the last round.
	writing []string
}

// openCouncil is an open council a request names, with its last round and every review. A closed one is refused.
func openCouncil(ctx context.Context, state *server.DaemonState, ref councilRef) (openCouncilState, error) {
	council, err := councilNamed(ctx, state, ref)
	if err != nil {
		return openCouncilState{}, err
	}
	if council.ClosedAt != nil {
		return openCouncilState{}, refusal.Die(fmt.Sprintf("council %s is closed", council.Name))
	}
	last, err := dbOf(state).LastRound(ctx, council.Id)
	if err != nil {
		return openCouncilState{}, err
	}
	reviews, err := dbOf(state).CouncilReviewsOf(ctx, council.Id)
	if err != nil {
		return openCouncilState{}, err
	}
	return openCouncilState{council: council, last: last, reviews: reviews, writing: stillWriting(reviews, last)}, nil
}

// councilSettingsOf is the settings the stop rule reads.
func councilSettingsOf(settings types.OrchSettingsCouncil) lib.CouncilSettings {
	return lib.CouncilSettings{Stop: string(settings.Stop), Rounds: int(settings.Rounds), TargetScore: settings.TargetScore, Patience: int(settings.Patience)}
}

func wireStop(stop lib.CouncilStopResult) (orchd.CouncilStop, error) {
	if stop.Stop == string(types.CouncilStopModeRounds) {
		return orchd.NewCouncilStopRounds(orchd.CouncilStopRounds{Stop: orchd.CouncilStopRoundsStop(stop.Stop), Rounds: int64(stop.Rounds)})
	}
	return orchd.NewCouncilStopScore(orchd.CouncilStopScore{Stop: orchd.CouncilStopScoreStop(stop.Stop), TargetScore: stop.TargetScore, Patience: int64(stop.Patience)})
}

// stoppedBecause is why a council takes no next round, or nil while it goes on. A round still
// running has stopped nothing yet.
func stoppedBecause(reviews []types.ReviewRecord, last int64, stop lib.CouncilStopResult) *string {
	if len(stillWriting(reviews, last)) > 0 {
		return nil
	}
	scores := make([]lib.CouncilRoundScore, len(reviews))
	for index, review := range reviews {
		scores[index] = lib.CouncilRoundScore{Round: int(review.Round), Score: review.Score}
	}
	return lib.StopReason(stop, int(last), lib.RoundMeans(scores))
}

// unseat closes the members a convene launched before it failed, so a council that was never
// recorded leaves no agent behind.
func unseat(ctx context.Context, state *server.DaemonState, from Asker, seated []spawnindex.SpawnedFleet) error {
	for _, fleet := range seated {
		for _, agent := range fleet.Agents {
			closing, err := requestFrom[wire.AgentClosedParams](from, map[string]any{"key": agent.Key})
			if err != nil {
				return err
			}
			if _, err := handlers.CloseAnywhere(ctx, state, closing); err != nil {
				return err
			}
		}
	}
	return nil
}

// memberObject is a lineup member as the JSON object its fields make.
func memberObject(member any) (map[string]json.RawMessage, string, error) {
	object, err := orchjson.Reshape[map[string]json.RawMessage](member)
	if err != nil {
		return nil, "", err
	}
	var name string
	if err := json.Unmarshal(object["name"], &name); err != nil {
		return nil, "", fmt.Errorf("a council member names itself: %w", err)
	}
	return object, name, nil
}

// ConveneCouncil answers `council-convene`: launch the members and record the council. The
// members sit in the council's tab, and in numbered tabs after it when they outnumber
// `fleet.max_agents_per_tab`. A launch that fails closes the members already seated and records
// no council.
func ConveneCouncil(ctx context.Context, state *server.DaemonState, deps spawnindex.Deps, params wire.CouncilConveneParams) (wire.CouncilConveneResult, error) {
	var none wire.CouncilConveneResult
	project, err := state.Services.SettingsFor(&params.Cwd)
	if err != nil {
		return none, err
	}
	settings := project.Settings
	scale := settings.Council.Scale
	directory, err := directoryOf(state, councilRef{Name: params.Name, Cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	db := dbOf(state)
	existing, err := db.CouncilAt(ctx, directory)
	if err != nil {
		return none, err
	}
	if existing != nil {
		return none, refusal.Die(fmt.Sprintf("a council named %s already has %s. Pick another name", params.Name, directory))
	}
	from, err := asker(params)
	if err != nil {
		return none, err
	}
	convenedBy, err := carriedField[string](from, "actor", "a council names its convener, and this request carried no caller")
	if err != nil {
		return none, err
	}
	perTab := settings.Fleet.MaxAgentsPerTab
	tab := params.Name
	if params.Tab != nil {
		tab = *params.Tab
	}
	tabs := lib.MemberTabs(tab, params.Members, int(perTab))
	seated := []spawnindex.SpawnedFleet{}
	for _, seat := range tabs {
		agents := make([]map[string]any, 0, len(seat.Members))
		for _, member := range seat.Members {
			object, name, err := memberObject(member)
			if err != nil {
				return none, err
			}
			agent := make(map[string]any, len(object)+2)
			for key, value := range object {
				agent[key] = value
			}
			agent["prompt"] = nil
			agent["readOnly"] = map[string]any{"out": lib.MemberDirectory(directory, name)}
			agents = append(agents, agent)
		}
		spawnParams, err := requestFrom[wire.SpawnParams](from, map[string]any{
			"form":     params.Form,
			"plexer":   params.Plexer,
			"tab":      seat.Tab,
			"space":    params.Space,
			"cwd":      params.Cwd,
			"host":     nil,
			"worktree": nil,
			"lane":     nil,
			"agents":   agents,
		})
		if err != nil {
			return none, err
		}
		fleet, err := spawnindex.SpawnAgents(ctx, state, deps, spawnParams)
		if err != nil {
			if unseatErr := unseat(ctx, state, from, seated); unseatErr != nil {
				return none, unseatErr
			}
			return none, err
		}
		kind, err := fleet.Kind()
		if err != nil {
			if unseatErr := unseat(ctx, state, from, seated); unseatErr != nil {
				return none, unseatErr
			}
			return none, err
		}
		if kind == orchd.SpawnResultKindAnswer {
			if err := unseat(ctx, state, from, seated); err != nil {
				return none, err
			}
			answer, err := fleet.AsAnswer()
			if err != nil {
				return none, err
			}
			return orchd.NewCouncilConveneResultAnswer(answer)
		}
		spawnedFleet, err := fleet.AsSpawned()
		if err != nil {
			if unseatErr := unseat(ctx, state, from, seated); unseatErr != nil {
				return none, unseatErr
			}
			return none, err
		}
		seated = append(seated, spawnedFleet)
	}
	notes := []string{}
	for _, fleet := range seated {
		notes = append(notes, fleet.Notes...)
	}
	if len(tabs) > 1 {
		names := make([]string, len(tabs))
		for index, seat := range tabs {
			names[index] = seat.Tab
		}
		notes = append(notes, fmt.Sprintf("Council %s sits in %d tabs, %s: one tab holds %d agents, the fleet.max_agents_per_tab setting.", params.Name, len(tabs), strings.Join(names, " and "), perTab))
	}
	spawned, err := spawnindex.JoinSpawned(seated, notes)
	if err != nil {
		return none, err
	}
	id := util.RandomUUID()
	members := make([]types.CouncilMember, len(spawned.Agents))
	for index, agent := range spawned.Agents {
		members[index] = types.CouncilMember{AgentId: agent.Key, Name: agent.Name}
	}
	record := types.CouncilRecord{Id: id, Name: params.Name, Directory: directory, ConvenedBy: convenedBy, Scale: float64(scale), ConvenedAt: time.Now().UnixMilli(), ClosedAt: nil}
	if err := db.InsertCouncil(ctx, record, members); err != nil {
		return none, err
	}
	return orchd.NewCouncilConveneResultConvened(orchd.CouncilConveneResultConvened{
		Outcome:   orchd.Convened,
		Directory: directory,
		Scale:     int64(scale),
		Spawned:   spawned,
	})
}

// CouncilRound answers `council-round`: send the next round onto each sitting member's
// conversation, and record the review each dispatch asks for. A round waits for the one before it
// to finish, and a council takes no round past the stop its `council.stop` setting gives. With
// `council.context` fresh, each member's session is cleared before round 2 and later. Who may
// send one is the dispatch gate's ruling: whoever may drive the members.
func CouncilRound(ctx context.Context, state *server.DaemonState, params wire.CouncilRoundParams) (wire.CouncilRoundResult, error) {
	var none wire.CouncilRoundResult
	db := dbOf(state)
	open, err := openCouncil(ctx, state, councilRef{Name: params.Name, Cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	council, last, reviews := open.council, open.last, open.reviews
	running := open.writing
	if len(running) > 0 {
		return none, refusal.Die(fmt.Sprintf("round %d of council %s is still running. Not finished: %s", last, council.Name, strings.Join(running, ", ")))
	}
	project, err := state.Services.SettingsFor(&params.Cwd)
	if err != nil {
		return none, err
	}
	settings := project.Settings
	stop := lib.CouncilStop(councilSettingsOf(settings.Council))
	if stopped := stoppedBecause(reviews, last, stop); stopped != nil {
		return none, refusal.Die(fmt.Sprintf("council %s %s", council.Name, *stopped))
	}
	contextMode := settings.Council.Context
	sitting, err := sittingMembers(ctx, db, council)
	if err != nil {
		return none, err
	}
	if len(sitting) == 0 {
		return none, refusal.Die(fmt.Sprintf("council %s has no member still running", council.Name))
	}
	round := last + 1
	from, err := asker(params)
	if err != nil {
		return none, err
	}
	callerValue, err := carriedField[orchd.Caller](from, "caller", "a council's round names its convener, and this request carried no caller")
	if err != nil {
		return none, err
	}
	callerParams := selfhandler.CallerSelfParams{Caller: callerValue}
	self, err := selfhandler.CallerSelf(ctx, db, callerParams)
	if err != nil {
		return none, err
	}
	sent := sendToEach(ctx, sitting, func(ctx context.Context, seat SittingMember) (accepted, error) {
		member, view := seat.Member, seat.View
		if contextMode == types.CouncilContextFresh && round > 1 {
			clearing, err := requestFrom[wire.ClearSessionParams](from, map[string]any{"target": member.AgentId})
			if err != nil {
				return accepted{}, err
			}
			if _, err := handlers.ClearSession(ctx, state, clearing); err != nil {
				return accepted{}, err
			}
		}
		others := []string{}
		for _, other := range sitting {
			if other.Member.Name != member.Name {
				others = append(others, other.Member.Name)
			}
		}
		text := lib.MemberPrompt(lib.MemberRound{
			Context: contextMode,
			Council: council.Directory,
			Member:  member.Name,
			Others:  others,
			Round:   int(round),
			Scale:   int(council.Scale),
			Subject: params.Subject,
		})
		place := placement.WorkerPlace{}
		place.Environment.Cwd = view.Environment.Cwd
		place.Environment.Branch = view.Environment.Branch
		var harness *string
		if shared.IsAdapterId(view.HarnessId) {
			harness = &view.HarnessId
		}
		worker := map[string]any{"harness": harness, "context": placement.WorkerHeaderContextOf(self, settings, &place)}
		dispatching, err := requestFrom[wire.DispatchParams](from, map[string]any{"target": member.AgentId, "text": text, "worker": worker})
		if err != nil {
			return accepted{}, err
		}
		taken, err := handlers.Dispatch(ctx, state, dispatching)
		if err != nil {
			return accepted{}, err
		}
		result := accepted{ID: taken.Id, Ack: taken.Ack}
		if err := db.AskReview(ctx, store.ReviewRequest{DispatchID: result.ID, CouncilID: council.Id, Round: round, Member: member.Name, AskedAt: time.Now().UnixMilli()}); err != nil {
			return accepted{}, err
		}
		return result, nil
	})
	if len(sent.Deliveries) == 0 {
		reasons := make([]string, len(sent.Refused))
		for index, refused := range sent.Refused {
			reasons[index] = refused.Member + ": " + refused.Reason
		}
		return none, refusal.Die(fmt.Sprintf("round %d of council %s reached no member. %s", round, council.Name, strings.Join(reasons, ". ")))
	}
	wireStop, err := wireStop(stop)
	if err != nil {
		return none, err
	}
	return orchd.CouncilRoundResult{Round: round, Stop: wireStop, Deliveries: sent.Deliveries, Refused: sent.Refused}, nil
}

// CouncilMessage answers `council-message`: one message to every member still writing the
// current round. A member that finished the round is named and not messaged: the next round's
// text is where it hears it. Who may message a member is the message verb's ruling.
func CouncilMessage(ctx context.Context, state *server.DaemonState, params wire.CouncilMessageParams) (wire.CouncilMessageResult, error) {
	var none wire.CouncilMessageResult
	open, err := openCouncil(ctx, state, councilRef{Name: params.Name, Cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	council, round := open.council, open.last
	writing := map[string]bool{}
	for _, name := range open.writing {
		writing[name] = true
	}
	sitting, err := sittingMembers(ctx, dbOf(state), council)
	if err != nil {
		return none, err
	}
	finished := []string{}
	targets := []SittingMember{}
	for _, seat := range sitting {
		if writing[seat.Member.Name] {
			targets = append(targets, seat)
		} else {
			finished = append(finished, seat.Member.Name)
		}
	}
	if len(targets) == 0 {
		return none, refusal.Die(fmt.Sprintf("no member of council %s is still writing round %d. Say it in the text of the next round", council.Name, round))
	}
	from, err := asker(params)
	if err != nil {
		return none, err
	}
	sent := sendToEach(ctx, targets, func(ctx context.Context, seat SittingMember) (accepted, error) {
		messaging, err := requestFrom[wire.MessageParams](from, map[string]any{"target": seat.Member.AgentId, "text": params.Text})
		if err != nil {
			return accepted{}, err
		}
		sentMessage, err := handlers.Message(ctx, state, messaging)
		if err != nil {
			return accepted{}, err
		}
		return accepted{ID: sentMessage.Id, Ack: sentMessage.Ack}, nil
	})
	return orchd.CouncilMessageResult{Round: round, Deliveries: sent.Deliveries, Refused: sent.Refused, Finished: finished}, nil
}

// councilReview is one member's review of one round, with what its run cost.
type councilReview struct {
	Round    int64    `json:"round"`
	Member   string   `json:"member"`
	Score    *float64 `json:"score"`
	Problem  *string  `json:"problem"`
	ScoredAt *int64   `json:"scoredAt"`
	Model    *string  `json:"model"`
	Cost     *float64 `json:"cost"`
}

// CouncilScores answers `council-scores`: every review of a council, with the model and cost of the run behind each.
func CouncilScores(ctx context.Context, state *server.DaemonState, params wire.CouncilScoresParams) (wire.CouncilScoresResult, error) {
	var none wire.CouncilScoresResult
	db := dbOf(state)
	council, err := councilNamed(ctx, state, councilRef{Name: params.Name, Cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	records, err := db.CouncilReviewsOf(ctx, council.Id)
	if err != nil {
		return none, err
	}
	reviews := make([]councilReview, len(records))
	for index, review := range records {
		run, err := db.SelectRun(ctx, review.DispatchId)
		if err != nil {
			return none, err
		}
		reviews[index] = councilReview{Round: review.Round, Member: review.Member, Score: review.Score, Problem: review.Problem, ScoredAt: review.ScoredAt}
		if run != nil {
			reviews[index].Model = run.Model
			reviews[index].Cost = run.Cost
		}
	}
	project, err := state.Services.SettingsFor(&params.Cwd)
	if err != nil {
		return none, err
	}
	stop := lib.CouncilStop(councilSettingsOf(project.Settings.Council))
	last, err := db.LastRound(ctx, council.Id)
	if err != nil {
		return none, err
	}
	stopped := stoppedBecause(records, last, stop)
	members, err := db.CouncilMembersOf(ctx, council.Id)
	if err != nil {
		return none, err
	}
	names := make([]string, len(members))
	for index, member := range members {
		names[index] = member.Name
	}
	wireStop, err := wireStop(stop)
	if err != nil {
		return none, err
	}
	wireReviews := make([]orchd.CouncilReview, len(reviews))
	for index, review := range reviews {
		var score *int64
		if review.Score != nil {
			converted := int64(*review.Score)
			score = &converted
		}
		var scoredAt *float64
		if review.ScoredAt != nil {
			converted := float64(*review.ScoredAt)
			scoredAt = &converted
		}
		wireReviews[index] = orchd.CouncilReview{Round: review.Round, Member: review.Member, Score: score, Problem: review.Problem, ScoredAt: scoredAt, Model: review.Model, Cost: review.Cost}
	}
	var closedAt *float64
	if council.ClosedAt != nil {
		converted := float64(*council.ClosedAt)
		closedAt = &converted
	}
	return orchd.CouncilScoresResult{Name: council.Name, Directory: council.Directory, Scale: int64(council.Scale), Stop: wireStop, Stopped: stopped, ClosedAt: closedAt, Members: names, Reviews: wireReviews}, nil
}

// CloseCouncilNamed answers `council-close`: close every member still running, then the council.
// Who may close a member is the close verb's ruling.
func CloseCouncilNamed(ctx context.Context, state *server.DaemonState, params wire.CouncilCloseParams) (wire.CouncilCloseResult, error) {
	var none wire.CouncilCloseResult
	council, err := councilNamed(ctx, state, councilRef{Name: params.Name, Cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	sitting, err := sittingMembers(ctx, dbOf(state), council)
	if err != nil {
		return none, err
	}
	from, err := asker(params)
	if err != nil {
		return none, err
	}
	closed := []string{}
	for _, seat := range sitting {
		closing, err := requestFrom[wire.AgentClosedParams](from, map[string]any{"key": seat.Member.AgentId})
		if err != nil {
			return none, err
		}
		if _, err := handlers.CloseAnywhere(ctx, state, closing); err != nil {
			return none, err
		}
		closed = append(closed, seat.Member.Name)
	}
	if err := dbOf(state).CloseCouncil(ctx, council.Id, time.Now().UnixMilli()); err != nil {
		return none, err
	}
	state.Wake.Wake()
	return orchd.CouncilCloseResult{Closed: closed}, nil
}

// problemOutcome is a review that could not be scored, and why.
func problemOutcome(problem string) types.ReviewOutcome {
	return types.ReviewOutcomeProblemValue{Problem: problem}
}

// reviewOutcome is what a finished member's round file comes to. The file is on the host the member runs on.
func reviewOutcome(ctx context.Context, db *store.Store, agentID string, review types.ReviewRecord, council types.CouncilRecord) (types.ReviewOutcome, error) {
	here, err := processplace.HereAgentIfAny(ctx, db, agentID)
	if err != nil {
		return nil, err
	}
	if here == nil {
		return problemOutcome("the member does not run on this host, so its round file cannot be read here"), nil
	}
	file := lib.RoundFilePath(council.Directory, review.Member, int(review.Round))
	text, err := os.ReadFile(file)
	if err != nil {
		return problemOutcome(fmt.Sprintf("the member wrote no %s", file)), nil
	}
	parsed := lib.ParseRoundFile(string(text), int(council.Scale))
	if parsed.OK && parsed.Review != nil {
		return types.ReviewOutcomeScored{Score: float64(parsed.Review.Score)}, nil
	}
	return problemOutcome(parsed.Problem), nil
}

// ScoreFinishedRun scores the review a finished run was asked for. A run that is no council round,
// or one still going, is left alone. The score goes to the store and to the member's history.
func ScoreFinishedRun(ctx context.Context, orchDir types.OrchDir, db *store.Store, run orchd.RunRecord, now time.Time) error {
	if run.State != "done" && run.FinishedAt == nil {
		return nil
	}
	waiting, err := db.WaitingReview(ctx, run.DispatchId)
	if err != nil {
		return err
	}
	if waiting == nil {
		return nil
	}
	review, council := waiting.Review, waiting.Council
	var outcome types.ReviewOutcome
	if run.State == "done" {
		outcome, err = reviewOutcome(ctx, db, run.AgentKey, review, council)
		if err != nil {
			return err
		}
	} else {
		outcome = problemOutcome(fmt.Sprintf("the member's run ended %s", run.State))
	}
	at := now.UnixMilli()
	if err := db.ScoreReview(ctx, run.DispatchId, at, outcome); err != nil {
		return err
	}
	record, err := orchjson.Reshape[types.PresenceRecord](outcome)
	if err != nil {
		return err
	}
	for key, value := range map[string]any{"ts": at, "key": run.AgentKey, "dispatchId": run.DispatchId, "council": council.Name, "round": review.Round, "member": review.Member} {
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		record[key] = encoded
	}
	presence.AppendScore(run.AgentKey, orchDir, record)
	return nil
}
