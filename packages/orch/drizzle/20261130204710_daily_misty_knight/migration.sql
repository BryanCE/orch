CREATE TABLE `agent_integrations` (
	`agent_id` text PRIMARY KEY,
	`integration` text NOT NULL,
	`set_at` integer NOT NULL,
	CONSTRAINT `fk_agent_integrations_agent_id_agents_id_fk` FOREIGN KEY (`agent_id`) REFERENCES `agents`(`id`) ON DELETE CASCADE
);
