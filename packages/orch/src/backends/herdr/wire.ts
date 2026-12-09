import { z } from "zod";

/** Handle owned by one herdr pane. */
export type HerdrHandle = string;

export const paneSchema = z.object({
  pane_id: z.string(),
  tab_id: z.string().optional(),
  workspace_id: z.string().optional(),
  agent_status: z.string().optional(),
  name: z.string().optional(),
  label: z.string().optional(),
  focused: z.boolean().optional(),
  agent: z.string().optional(),
  agent_session: z.object({ kind: z.string(), value: z.string() }).nullable().optional(),
  rect: z.object({ width: z.number(), height: z.number(), x: z.number(), y: z.number() }).optional(),
});

export type HerdrPane = z.infer<typeof paneSchema>;

export const tabSchema = z.object({
  tab_id: z.string(),
  label: z.string().optional(),
  workspace_id: z.string().optional(),
  focused: z.boolean().optional(),
  number: z.number().optional(),
  pane_count: z.number().optional(),
  agent_status: z.string().optional(),
});

export type HerdrTab = z.infer<typeof tabSchema>;

const workspaceSchema = z.object({
  workspace_id: z.string(),
  label: z.string().optional(),
  focused: z.boolean().optional(),
  number: z.number().optional(),
  tab_count: z.number().optional(),
  pane_count: z.number().optional(),
  agent_status: z.string().optional(),
});

export type HerdrWorkspace = z.infer<typeof workspaceSchema>;

export const paneListReplySchema = z.object({
  panes: z.array(paneSchema),
});

export const tabListReplySchema = z.object({
  tabs: z.array(tabSchema),
});

const agentSchema = z.object({
  pane_id: z.string().optional(),
  name: z.string().optional(),
});

export type HerdrAgent = z.infer<typeof agentSchema>;

export const agentListReplySchema = z.object({
  agents: z.array(agentSchema),
});

export const processInfoReplySchema = z.object({
  process_info: z.object({
    shell_pid: z.number().optional(),
    foreground_process_group_id: z.number().optional(),
    foreground_processes: z.array(z.object({ name: z.string().optional() })).optional(),
  }).optional(),
});

export function herdrReply<S extends z.ZodType>(schema: S): z.ZodType<z.output<S>> {
  return z.union([
    z.object({ result: z.unknown() }).transform(({ result }) => schema.parse(result)),
    schema,
  ]);
}

export const herdrNotificationAnswerSchema = herdrReply(
  z.object({ shown: z.boolean(), reason: z.string().optional() }),
).transform(({ shown, reason }) => ({ shown, reason: reason ?? null }));

export function readNotificationAnswer(output: string): z.output<typeof herdrNotificationAnswerSchema> | null {
  let value: unknown;
  try { value = JSON.parse(output); } catch { return null; }
  const parsed = herdrNotificationAnswerSchema.safeParse(value);
  return parsed.success ? parsed.data : null;
}

export const tabOpenReplySchema = z.object({
  tab: tabSchema,
  root_pane: paneSchema,
});

export const moveReplySchema = z.object({
  move_result: z.object({
    changed: z.boolean().optional(),
    reason: z.string().optional(),
    pane: z.object({ pane_id: z.string().optional() }).optional(),
  }).optional(),
});

export const paneOpenReplySchema = z.object({
  pane: paneSchema.optional(),
  root_pane: paneSchema.optional(),
});

export const layoutReplySchema = z.object({
  layout: z.object({
    tab_id: z.string(),
    panes: z.array(z.object({
      pane_id: z.string(),
      rect: z.object({ width: z.number(), height: z.number(), x: z.number(), y: z.number() }),
    })),
  }),
});

export const workspaceOpenReplySchema = z.object({
  workspace: workspaceSchema.optional(),
  root_pane: paneSchema.optional(),
});

export const workspaceListReplySchema = z.object({
  workspaces: z.array(workspaceSchema),
});

/** The parts of `api snapshot` that name what each workspace shows: its active tab, and each tab's focused pane. */
export const shownPanesReplySchema = z.object({
  snapshot: z.object({
    workspaces: z.array(z.object({ workspace_id: z.string(), active_tab_id: z.string().optional() })),
    layouts: z.array(z.object({ tab_id: z.string(), focused_pane_id: z.string().optional() })),
  }),
});
