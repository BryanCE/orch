ALTER TABLE `agent_integrations` RENAME TO `agent_extensions`;--> statement-breakpoint
ALTER TABLE `agent_extensions` RENAME COLUMN `integration` TO `extension`;