import re
def sub(path, old, new, count=1):
    s=open(path).read()
    n=s.count(old)
    if count is not None and n!=count:
        print("MISS", path, repr(old[:70]), n); return
    open(path,'w').write(s.replace(old,new))
sub("commands/clean.go", 'func indentLines(lines []string) string {\n	indented := make([]string, len(lines))\n	for i, line := range lines {\n		indented[i] = "  " + line', 'func indentLines[Line ~string](lines []Line) string {\n	indented := make([]string, len(lines))\n	for i, line := range lines {\n		indented[i] = "  " + string(line)')
sub("setup/smoke/smoke.go", 'orchlog.Text("key", key), orchlog.Int("timeoutMs"', 'orchlog.Text("key", string(key)), orchlog.Int("timeoutMs"')
sub("store/presence-rows.go", 'func (s *Store) SpawnerIds(ctx context.Context) ([]string, error) {\n	return queryRows(ctx, s.db, stmt("SELECT DISTINCT spawned_by FROM agents WHERE spawned_by IS NOT NULL"), scanValue[string])', 'func (s *Store) SpawnerIds(ctx context.Context) ([]orchd.AgentId, error) {\n	return queryRows(ctx, s.db, stmt("SELECT DISTINCT spawned_by FROM agents WHERE spawned_by IS NOT NULL"), scanValue[orchd.AgentId])')
sub("shared/drive-state.go", "func ViewLookup(views map[string]orchd.AgentView)", "func ViewLookup(views map[orchd.AgentId]orchd.AgentView)")
sub("shared/drive-state.go", "views[string(agentID)]", "views[agentID]")
sub("entities/census.go", "plexersInUse(settings types.OrchSettings, views map[string]orchd.AgentView)", "plexersInUse(settings types.OrchSettings, views map[orchd.AgentId]orchd.AgentView)")
sub("daemon/server/orchd/orchd.go", "server.RedeliverOpenRows(ctx, state, key, handlers.OutboxDeps(state))", "server.RedeliverOpenRows(ctx, state, string(key), handlers.OutboxDeps(state))")
sub("daemon/server/orchd/orchd.go", 'orchlog.Text("target", key), orchlog.Text("error", util.ErrorMessage(err)))\n				}\n			}()', 'orchlog.Text("target", string(key)), orchlog.Text("error", util.ErrorMessage(err)))\n				}\n			}()')
# tests
sub("agent/drive-state_parity_test.go", "map[string]orchd.AgentView{}", "map[orchd.AgentId]orchd.AgentView{}")
sub("entities/census_parity_test.go", "views := map[string]orchd.AgentView{}", "views := map[orchd.AgentId]orchd.AgentView{}")
sub("entities/census_test.go", "map[string]orchd.AgentView{", "map[orchd.AgentId]orchd.AgentView{", None)
sub("backends/pane-environment_parity_test.go", "id := parity.Arg[*string](t, call, 0)", "id := parity.Arg[*orchd.AgentId](t, call, 0)")
sub("backends/pane-environment_test.go", 'id := "not-an-agent"', 'id := orchd.AgentId("not-an-agent")')
sub("backends/shared-hud_test.go", 'case "isHudPaneActive":\n			id := parity.Arg[*string](t, call, 0)', 'case "isHudPaneActive":\n			id := parity.Arg[*orchd.AgentId](t, call, 0)')
sub("backends/headless/index_test.go", '[]string{"live"}, types.OrchDir(dir)', '[]orchd.AgentId{"live"}, types.OrchDir(dir)')
sub("notify/monitor_test.go", 'SpawnedBy: monitorString("me")', 'SpawnedBy: monitorAgentID("me")')
sub("notify/monitor_test.go", 'held.Holder = monitorString("someone-else")', 'held.Holder = monitorAgentID("someone-else")')
sub("daemon/server/orchd/lifecycle_test.go", "link.Attach(*key, func(proto.BridgeDelivery) {}, nil)", "id := proto.AgentId(*key)\n	link.Attach(*key, func(proto.BridgeDelivery) {}, nil)")
sub("daemon/server/orchd/lifecycle_test.go", "link.ReportStatus(ctx, *key,", "link.ReportStatus(ctx, id,", 2)
sub("daemon/server/orchd/lifecycle_test.go", "link.ReportResult(ctx, *key,", "link.ReportResult(ctx, id,")
# smoke test literals
for p in ["setup/smoke/smoke_test.go", "setup/smoke/smoke_parity_test.go"]:
    s=open(p).read()
    lines=s.split("\n")
    out=[]
    for l in lines:
        if re.search(r"SpawnHeadless\s*[:=]", l):
            l=re.sub(r"\) \(string, error\)", ") (orchd.AgentId, error)", l, count=1)
        elif re.search(r"AwaitResult\s*[:=]", l):
            l=re.sub(r"func\((key |_ |)string(, (waitMs |)int64)", r"func(\1orchd.AgentId\2", l, count=1)
        elif re.search(r"(ReadResultText|Cleanup)\s*[:=]", l):
            l=re.sub(r"func\((key |_ |)string\)", r"func(\1orchd.AgentId)", l, count=1)
        out.append(l)
    open(p,"w").write("\n".join(out))
