// Package council is the council: agents on different models that review one subject and score
// it, round by round. orchd convenes one, sends each round, scores a member's round file when its
// run finishes, and closes it. Every member is a read-only agent whose output directory is its own
// directory under the council's.
package council

import (
	"context"
	"encoding/json"
	"path/filepath"

	"fmt"
	"os"
	"strings"
	"time"

	lib "github.com/BryanCE/orch/packages/orch-go/internal/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	selfhandler "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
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

// closingBy is the request that closes one agent, made by who governs the council request.
func closingBy(by orchd.Governance, key string) wire.AgentClosedParams {
	return wire.AgentClosedParams{Caller: by.Caller, Actor: by.Actor, ActorSpace: by.ActorSpace, ActorIsOperator: by.ActorIsOperator, Steal: by.Steal, CrossSpace: by.CrossSpace, Key: key}
}

// memberAgent is a lineup member as the agent a council launches: read-only, with no prompt, and its
// own directory under the council's to write in.
func memberAgent(member orchd.TileAgent, directory string) orchd.SpawnAgent {
	out := filepath.Join(directory, member.Name)
	return orchd.SpawnAgent{Name: member.Name, Harness: member.Harness, Model: member.Model, Thinking: member.Thinking, ReadOnly: &orchd.ReadOnlySpawn{Out: orchd.Some(out)}}
}

// councilRef is what every council request names: the council, and the directory it was convened from.
type councilRef struct {
	name string
	cwd  string
}

// accepted is the write that carried a text to a member.
type accepted struct {
	ID  types.DispatchId  `json:"id"`
	Ack orchd.DeliveryAck `json:"ack"`
}

// councilSent is what sending one text to a council's members came to.
type councilSent struct {
	Deliveries []orchd.CouncilDelivery `json:"deliveries"`
	Refused    []orchd.CouncilRefusal  `json:"refused"`
}

// sittingMember is a member that still runs, with the name it sits under.
type sittingMember struct {
	Member types.CouncilMember
	view   orchd.AgentView
}

// dbOf is the store orchd holds.
func dbOf(state *server.DaemonState) *store.Store {
	return state.Store.Get()
}

// sendToEach sends to each member on its own, so one member's refusal never hides what reached the others.
func sendToEach(ctx context.Context, members []sittingMember, send func(ctx context.Context, sitting sittingMember) (accepted, error)) councilSent {
	deliveries, errs := util.Concurrently(members, func(_ int, sitting sittingMember) (orchd.CouncilDelivery, error) {
		member := sitting.Member
		taken, err := send(ctx, sitting)
		if err != nil {
			return orchd.CouncilDelivery{}, err
		}
		return orchd.CouncilDelivery{Member: member.Name, Key: string(member.AgentId), Id: string(taken.ID), Ack: taken.Ack}, nil
	})
	sent := councilSent{Deliveries: []orchd.CouncilDelivery{}, Refused: []orchd.CouncilRefusal{}}
	for index, delivery := range deliveries {
		if errs[index] == nil {
			sent.Deliveries = append(sent.Deliveries, delivery)
		} else {
			sent.Refused = append(sent.Refused, orchd.CouncilRefusal{Member: members[index].Member.Name, Reason: (errs[index]).Error()})
		}
	}
	return sent
}

// directoryOf is where the council a request names keeps its files.
func directoryOf(state *server.DaemonState, ref councilRef) (string, error) {
	project, err := state.Services.SettingsFor(orchd.Some(ref.cwd))
	if err != nil {
		return "", err
	}
	return js.ResolvePath(ref.cwd, project.Settings.Council.Directory, ref.name), nil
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
		return types.CouncilRecord{}, refusal.Die(fmt.Sprintf("no council named %s was convened here: %s belongs to none", ref.name, directory))
	}
	return *found, nil
}

// sittingMembers is a council's members that still run, each with the name it sits under.
func sittingMembers(ctx context.Context, db *store.Store, council types.CouncilRecord) ([]sittingMember, error) {
	members, err := db.CouncilMembersOf(ctx, council.Id)
	if err != nil {
		return nil, err
	}
	sitting := []sittingMember{}
	for _, member := range members {
		view, err := db.AgentView(ctx, member.AgentId)
		if err != nil {
			return nil, err
		}
		if view != nil && !view.EndedAt.Set {
			sitting = append(sitting, sittingMember{Member: member, view: *view})
		}
	}
	return sitting, nil
}

// stillWriting is the members of a council's last round still writing it.
func stillWriting(reviews []types.ReviewRecord, last int64) []string {
	writing := []string{}
	for _, review := range reviews {
		if review.Round == last && !review.ScoredAt.Set {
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
	if council.ClosedAt.Set {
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
func stoppedBecause(reviews []types.ReviewRecord, last int64, stop lib.CouncilStopResult) orchd.Optional[string] {
	if len(stillWriting(reviews, last)) > 0 {
		return orchd.Optional[string]{}
	}
	scores := make([]lib.CouncilRoundScore, len(reviews))
	for index, review := range reviews {
		scores[index] = lib.CouncilRoundScore{Round: int(review.Round), Score: review.Score}
	}
	return lib.StopReason(stop, int(last), lib.RoundMeans(scores))
}

// unseat closes the members a convene launched before it failed, so a council that was never
// recorded leaves no agent behind.
func unseat(ctx context.Context, state *server.DaemonState, by orchd.Governance, seated []spawnindex.SpawnedFleet) error {
	for _, fleet := range seated {
		for _, agent := range fleet.Agents {
			if _, err := handlers.CloseAnywhere(ctx, state, closingBy(by, agent.Key)); err != nil {
				return err
			}
		}
	}
	return nil
}

// ConveneCouncil answers `council-convene`: launch the members and record the council. The
// members sit in the council's tab, and in numbered tabs after it when they outnumber
// `fleet.max_agents_per_tab`. A launch that fails closes the members already seated and records
// no council.
func governanceOf(caller *orchd.Caller, actor, actorSpace string, actorIsOperator, steal, crossSpace orchd.Optional[bool]) orchd.Governance {
	return orchd.Governance{Caller: caller, Actor: actor, ActorSpace: actorSpace, ActorIsOperator: actorIsOperator, Steal: steal, CrossSpace: crossSpace}
}

func ConveneCouncil(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.CouncilConveneParams) (wire.CouncilConveneResult, error) {
	var none wire.CouncilConveneResult
	project, err := state.Services.SettingsFor(orchd.Some(params.Cwd))
	if err != nil {
		return none, err
	}
	settings := project.Settings
	scale := settings.Council.Scale
	directory, err := directoryOf(state, councilRef{name: params.Name, cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	db := dbOf(state)
	if err := refuseNamedCouncil(ctx, db, params.Name, directory); err != nil {
		return none, err
	}
	by := governanceOf(params.Caller, params.Actor, params.ActorSpace, params.ActorIsOperator, params.Steal, params.CrossSpace)
	if params.Actor == "" {
		return none, refusal.Die("a council names its convener, and this request carried no caller")
	}
	convenedBy := params.Actor
	perTab := settings.Fleet.MaxAgentsPerTab
	tabs := lib.MemberTabs(seatingTabOf(params), params.Members, int(perTab))
	seated := []spawnindex.SpawnedFleet{}
	names := []string{}
	for _, seat := range tabs {
		names = append(names, seat.Tab)
		fleet, answer, answered, err := seatTab(ctx, state, process, by, params, directory, seated, seat.Tab, seat.Members)
		if err != nil {
			return none, err
		}
		if answered {
			return answer, nil
		}
		seated = append(seated, fleet)
	}
	notes := seatedNotes(seated)
	if len(names) > 1 {
		notes = append(notes, fmt.Sprintf("Council %s sits in %d tabs, %s: one tab holds %d agents, the fleet.max_agents_per_tab setting.", params.Name, len(names), strings.Join(names, " and "), perTab))
	}
	spawned, err := spawnindex.JoinSpawned(seated, notes)
	if err != nil {
		return none, err
	}
	id := util.RandomUUID()
	record := types.CouncilRecord{Id: types.CouncilId(id), Name: params.Name, Directory: directory, ConvenedBy: convenedBy, Scale: float64(scale), ConvenedAt: state.Clock().UnixMilli()}
	if err := db.InsertCouncil(ctx, record, councilMembersOf(spawned)); err != nil {
		return none, err
	}
	return orchd.NewCouncilConveneResultConvened(orchd.CouncilConveneResultConvened{
		Outcome:   orchd.Convened,
		Directory: directory,
		Scale:     int64(scale),
		Spawned:   spawned,
	})
}

// refuseNamedCouncil refuses a council whose directory already holds a council.
func refuseNamedCouncil(ctx context.Context, db *store.Store, name string, directory string) error {
	existing, err := db.CouncilAt(ctx, directory)
	if err != nil {
		return err
	}
	if existing != nil {
		return refusal.Die(fmt.Sprintf("a council named %s already has %s. Pick another name", name, directory))
	}
	return nil
}

// seatingTabOf is the tab the council's members sit in first: the one the request names, or the council's own.
func seatingTabOf(params wire.CouncilConveneParams) string {
	if params.Tab.Set {
		return params.Tab.Value
	}
	return params.Name
}

// seatTab launches the members of one tab after the tabs already seated. A launch that fails closes
// the members seated so far. An answer in place of a launch closes them too, and comes back as the
// answer with answered set.
func seatTab(ctx context.Context, state *server.DaemonState, process spawn.Process, by orchd.Governance, params wire.CouncilConveneParams, directory string, seated []spawnindex.SpawnedFleet, tab string, members []orchd.TileAgent) (spawnindex.SpawnedFleet, orchd.CouncilConveneResult, bool, error) {
	var none spawnindex.SpawnedFleet
	var noResult orchd.CouncilConveneResult
	agents := make([]orchd.SpawnAgent, 0, len(members))
	for _, member := range members {
		agents = append(agents, memberAgent(member, directory))
	}
	spawnParams := wire.SpawnParams{
		Caller: by.Caller, Actor: by.Actor, ActorSpace: by.ActorSpace, ActorIsOperator: by.ActorIsOperator, Steal: by.Steal, CrossSpace: by.CrossSpace,
		Form: params.Form, Agents: agents, Plexer: params.Plexer, Cwd: params.Cwd, Tab: orchd.Some(tab), Space: params.Space,
	}
	fleet, err := spawnindex.SpawnAgents(ctx, state, process, spawnParams)
	if err != nil {
		return none, noResult, false, closeSeated(ctx, state, by, seated, err)
	}
	variant, err := fleet.Variant()
	if err != nil {
		return none, noResult, false, closeSeated(ctx, state, by, seated, err)
	}
	switch seating := variant.(type) {
	case orchd.EnvironmentAnswer:
		if err := unseat(ctx, state, by, seated); err != nil {
			return none, noResult, false, err
		}
		result, err := orchd.NewCouncilConveneResultAnswer(seating)
		return none, result, true, err
	case orchd.Spawned:
		return seating, noResult, false, nil
	}
	return none, noResult, false, closeSeated(ctx, state, by, seated, fmt.Errorf("spawn result is not a known variant"))
}

// closeSeated closes the members seated so far when a seating fails, and returns the failure. A close
// that fails is returned instead.
func closeSeated(ctx context.Context, state *server.DaemonState, by orchd.Governance, seated []spawnindex.SpawnedFleet, cause error) error {
	if unseatErr := unseat(ctx, state, by, seated); unseatErr != nil {
		return unseatErr
	}
	return cause
}

// seatedNotes gathers the notes of every tab seated.
func seatedNotes(seated []spawnindex.SpawnedFleet) []string {
	notes := []string{}
	for _, fleet := range seated {
		notes = append(notes, fleet.Notes...)
	}
	return notes
}

// councilMembersOf is the council's record of each member the convene spawned.
func councilMembersOf(spawned spawnindex.SpawnedFleet) []types.CouncilMember {
	members := make([]types.CouncilMember, len(spawned.Agents))
	for index, agent := range spawned.Agents {
		members[index] = types.CouncilMember{AgentId: types.AgentId(agent.Key), Name: agent.Name}
	}
	return members
}

// CouncilRound answers `council-round`: send the next round onto each sitting member's
// conversation, and record the review each dispatch asks for. A round waits for the one before it
// to finish, and a council takes no round past the stop its `council.stop` setting gives. With
// `council.context` fresh, each member's session is cleared before round 2 and later. Who may
// send one is the dispatch gate's ruling: whoever may drive the members.
func CouncilRound(ctx context.Context, state *server.DaemonState, params wire.CouncilRoundParams) (wire.CouncilRoundResult, error) {
	var none wire.CouncilRoundResult
	db := dbOf(state)
	open, err := openCouncil(ctx, state, councilRef{name: params.Name, cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	council, last, reviews := open.council, open.last, open.reviews
	running := open.writing
	if len(running) > 0 {
		return none, refusal.Die(fmt.Sprintf("round %d of council %s is still running. Not finished: %s", last, council.Name, strings.Join(running, ", ")))
	}
	project, err := state.Services.SettingsFor(orchd.Some(params.Cwd))
	if err != nil {
		return none, err
	}
	settings := project.Settings
	stop := lib.CouncilStop(councilSettingsOf(settings.Council))
	if stopped := stoppedBecause(reviews, last, stop); stopped.Set {
		return none, refusal.Die(fmt.Sprintf("council %s %s", council.Name, stopped.Value))
	}
	sitting, err := sittingMembers(ctx, db, council)
	if err != nil {
		return none, err
	}
	if len(sitting) == 0 {
		return none, refusal.Die(fmt.Sprintf("council %s has no member still running", council.Name))
	}
	round := last + 1
	if params.Caller == nil {
		return none, refusal.Die("a council's round names its convener, and this request carried no caller")
	}
	callerParams := selfhandler.CallerSelfParams{Caller: *params.Caller}
	self, err := selfhandler.CallerSelf(ctx, state.Here, db, state.Presence, callerParams)
	if err != nil {
		return none, err
	}
	dispatch := roundDispatch{state: state, db: db, params: params, council: council, round: round, contextMode: settings.Council.Context, settings: settings, self: self, sitting: sitting}
	sent := sendToEach(ctx, sitting, dispatch.dispatchTo)
	if len(sent.Deliveries) == 0 {
		return none, noDeliveryError(round, council.Name, sent.Refused)
	}
	wireStop, err := wireStop(stop)
	if err != nil {
		return none, err
	}
	return orchd.CouncilRoundResult{Round: round, Stop: wireStop, Deliveries: sent.Deliveries, Refused: sent.Refused}, nil
}

// roundDispatch is one round of a council as it goes out to each sitting member.
type roundDispatch struct {
	state       *server.DaemonState
	db          *store.Store
	params      wire.CouncilRoundParams
	council     types.CouncilRecord
	round       int64
	contextMode types.CouncilContext
	settings    types.OrchSettings
	self        orchd.SelfResult
	sitting     []sittingMember
}

// dispatchTo sends the round to one sitting member, and records the review the dispatch asks for.
func (r roundDispatch) dispatchTo(ctx context.Context, seat sittingMember) (accepted, error) {
	member, view := seat.Member, seat.view
	if r.contextMode == types.CouncilContextFresh && r.round > 1 {
		if err := clearMemberSession(ctx, r.state, r.params, member); err != nil {
			return accepted{}, err
		}
	}
	text := lib.MemberPrompt(lib.MemberRound{
		Context: r.contextMode,
		Council: r.council.Directory,
		Member:  member.Name,
		Others:  othersOf(r.sitting, member.Name),
		Round:   int(r.round),
		Scale:   int(r.council.Scale),
		Subject: r.params.Subject,
	})
	place := placement.WorkerPlace{}
	place.Environment.Cwd = view.Environment.Cwd
	place.Environment.Branch = view.Environment.Branch
	worker := orchd.WorkerRequest{Context: placement.WorkerHeaderContextOf(r.self, r.settings, &place)}
	if shared.IsAdapterId(view.HarnessId) {
		harness := orchd.AdapterId(view.HarnessId)
		worker.Harness = orchd.Some(harness)
	}
	dispatching := wire.DispatchParams{Caller: r.params.Caller, Actor: r.params.Actor, ActorSpace: r.params.ActorSpace, ActorIsOperator: r.params.ActorIsOperator, Steal: r.params.Steal, CrossSpace: r.params.CrossSpace, Target: string(member.AgentId), Text: text, Worker: &worker}
	taken, err := handlers.Dispatch(ctx, r.state, dispatching)
	if err != nil {
		return accepted{}, err
	}
	result := accepted{ID: types.DispatchId(taken.Id), Ack: taken.Ack}
	if err := r.db.AskReview(ctx, store.ReviewRequest{DispatchID: result.ID, CouncilID: r.council.Id, Round: r.round, Member: member.Name, AskedAt: r.state.Clock().UnixMilli()}); err != nil {
		return accepted{}, err
	}
	return result, nil
}

// clearMemberSession clears the session of one member before a fresh round.
func clearMemberSession(ctx context.Context, state *server.DaemonState, params wire.CouncilRoundParams, member types.CouncilMember) error {
	clearing := wire.ClearSessionParams{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace, Target: string(member.AgentId)}
	_, err := handlers.ClearSession(ctx, state, clearing)
	return err
}

// othersOf names the members sitting beside the one named.
func othersOf(sitting []sittingMember, name string) []string {
	others := []string{}
	for _, other := range sitting {
		if other.Member.Name != name {
			others = append(others, other.Member.Name)
		}
	}
	return others
}

// noDeliveryError is the refusal of a round that reached no member, with why each member was not reached.
func noDeliveryError(round int64, councilName string, refused []orchd.CouncilRefusal) error {
	reasons := make([]string, len(refused))
	for index, notReached := range refused {
		reasons[index] = notReached.Member + ": " + notReached.Reason
	}
	return refusal.Die(fmt.Sprintf("round %d of council %s reached no member. %s", round, councilName, strings.Join(reasons, ". ")))
}

// CouncilMessage answers `council-message`: one message to every member still writing the
// current round. A member that finished the round is named and not messaged: the next round's
// text is where it hears it. Who may message a member is the message verb's ruling.
func CouncilMessage(ctx context.Context, state *server.DaemonState, params wire.CouncilMessageParams) (wire.CouncilMessageResult, error) {
	var none wire.CouncilMessageResult
	open, err := openCouncil(ctx, state, councilRef{name: params.Name, cwd: params.Cwd})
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
	targets := []sittingMember{}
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
	sent := sendToEach(ctx, targets, func(ctx context.Context, seat sittingMember) (accepted, error) {
		messaging := wire.MessageParams{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace, Target: string(seat.Member.AgentId), Text: params.Text}
		sentMessage, err := handlers.Message(ctx, state, messaging)
		if err != nil {
			return accepted{}, err
		}
		return accepted{ID: types.DispatchId(sentMessage.Id), Ack: sentMessage.Ack}, nil
	})
	return orchd.CouncilMessageResult{Round: round, Deliveries: sent.Deliveries, Refused: sent.Refused, Finished: finished}, nil
}

// mapCouncilReview builds the wire review from its stored row and run.
func mapCouncilReview(review types.ReviewRecord, run *orchd.RunRecord) orchd.CouncilReview {
	var score orchd.Optional[int64]
	if review.Score.Set {
		score = orchd.Some(int64(review.Score.Value))
	}
	var scoredAt orchd.Optional[float64]
	if review.ScoredAt.Set {
		scoredAt = orchd.Some(float64(review.ScoredAt.Value))
	}
	mapped := orchd.CouncilReview{Round: review.Round, Member: review.Member, Score: score, Problem: review.Problem, ScoredAt: scoredAt}
	if run != nil {
		mapped.Model = orchd.NonEmpty(run.Model)
		mapped.Cost = run.Cost
	}
	return mapped
}

// CouncilScores answers `council-scores`: every review of a council, with the model and cost of the run behind each.
func CouncilScores(ctx context.Context, state *server.DaemonState, params wire.CouncilScoresParams) (wire.CouncilScoresResult, error) {
	var none wire.CouncilScoresResult
	db := dbOf(state)
	council, err := councilNamed(ctx, state, councilRef{name: params.Name, cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	records, err := db.CouncilReviewsOf(ctx, council.Id)
	if err != nil {
		return none, err
	}
	reviews := make([]orchd.CouncilReview, len(records))
	for index, review := range records {
		run, err := db.SelectRun(ctx, review.DispatchId)
		if err != nil {
			return none, err
		}
		reviews[index] = mapCouncilReview(review, run)
	}
	project, err := state.Services.SettingsFor(orchd.Some(params.Cwd))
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
	var closedAt orchd.Optional[float64]
	if council.ClosedAt.Set {
		converted := float64(council.ClosedAt.Value)
		closedAt = orchd.Some(converted)
	}
	return orchd.CouncilScoresResult{Name: council.Name, Directory: council.Directory, Scale: int64(council.Scale), Stop: wireStop, Stopped: stopped, ClosedAt: closedAt, Members: names, Reviews: reviews}, nil
}

// CloseCouncilNamed answers `council-close`: close every member still running, then the council.
// Who may close a member is the close verb's ruling.
func CloseCouncilNamed(ctx context.Context, state *server.DaemonState, params wire.CouncilCloseParams) (wire.CouncilCloseResult, error) {
	var none wire.CouncilCloseResult
	council, err := councilNamed(ctx, state, councilRef{name: params.Name, cwd: params.Cwd})
	if err != nil {
		return none, err
	}
	sitting, err := sittingMembers(ctx, dbOf(state), council)
	if err != nil {
		return none, err
	}
	by := governanceOf(params.Caller, params.Actor, params.ActorSpace, params.ActorIsOperator, params.Steal, params.CrossSpace)
	closed := []string{}
	for _, seat := range sitting {
		if _, err := handlers.CloseAnywhere(ctx, state, closingBy(by, string(seat.Member.AgentId))); err != nil {
			return none, err
		}
		closed = append(closed, seat.Member.Name)
	}
	if err := dbOf(state).CloseCouncil(ctx, council.Id, state.Clock().UnixMilli()); err != nil {
		return none, err
	}
	state.Wake.Wake()
	return orchd.CouncilCloseResult{Closed: closed}, nil
}

// problemOutcome is a review that could not be scored, and why.
func problemOutcome(problem string) types.ReviewOutcomeProblemValue {
	return types.ReviewOutcomeProblemValue{Problem: problem}
}

// reviewOutcome is what a finished member's round file comes to. The file is on the host the member runs on.
func reviewOutcome(ctx context.Context, thisHost hosts.Here, db *store.Store, agentID types.AgentId, review types.ReviewRecord, council types.CouncilRecord) (types.ReviewOutcome, error) {
	here, err := processplace.HereAgentIfAny(ctx, thisHost, db, string(agentID))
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
func ScoreFinishedRun(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, run orchd.RunRecord, now time.Time) error {
	if run.State != "done" && !run.FinishedAt.Set {
		return nil
	}
	waiting, err := db.WaitingReview(ctx, types.DispatchId(run.DispatchId))
	if err != nil {
		return err
	}
	if waiting == nil {
		return nil
	}
	review, council := waiting.Review, waiting.Council
	var outcome types.ReviewOutcome
	if run.State == "done" {
		outcome, err = reviewOutcome(ctx, thisHost, db, types.AgentId(run.AgentKey), review, council)
		if err != nil {
			return err
		}
	} else {
		outcome = problemOutcome(fmt.Sprintf("the member's run ended %s", run.State))
	}
	at := now.UnixMilli()
	if err := db.ScoreReview(ctx, types.DispatchId(run.DispatchId), at, outcome); err != nil {
		return err
	}
	record, err := scoreRecord(outcome, run, council.Name, review, at)
	if err != nil {
		return err
	}
	book.AppendScore(run.AgentKey, record)
	return nil
}

// scoreRecord is the line a scored review writes to its member's history: the score or the problem, then
// when it was scored and the run, council, round and member it belongs to.
func scoreRecord(outcome types.ReviewOutcome, run orchd.RunRecord, council string, review types.ReviewRecord, scoredAt int64) (types.PresenceRecord, error) {
	line := server.NewPresenceLine()
	switch held := outcome.(type) {
	case types.ReviewOutcomeScored:
		line.Field("score")(json.Marshal(held.Score))
	case types.ReviewOutcomeProblemValue:
		line.Field("problem")(json.Marshal(held.Problem))
	default:
		return nil, fmt.Errorf("a review outcome of kind %s has no history line", outcome.Kind())
	}
	line.Field("ts")(json.Marshal(scoredAt))
	line.Field("key")(json.Marshal(run.AgentKey))
	line.Field("dispatchId")(json.Marshal(run.DispatchId))
	line.Field("council")(json.Marshal(council))
	line.Field("round")(json.Marshal(review.Round))
	line.Field("member")(json.Marshal(review.Member))
	return line.Record()
}
