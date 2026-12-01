CREATE TABLE `agent_workers` (
	`agent_id` text PRIMARY KEY,
	`set_at` integer NOT NULL,
	CONSTRAINT `fk_agent_workers_agent_id_agents_id_fk` FOREIGN KEY (`agent_id`) REFERENCES `agents`(`id`) ON DELETE CASCADE
);
