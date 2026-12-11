CREATE TABLE `orch_pairs` (
	`low` text NOT NULL,
	`high` text NOT NULL,
	`paired_at` integer NOT NULL,
	CONSTRAINT `orch_pairs_pk` PRIMARY KEY(`low`, `high`),
	CONSTRAINT `fk_orch_pairs_low_agents_id_fk` FOREIGN KEY (`low`) REFERENCES `agents`(`id`) ON DELETE CASCADE,
	CONSTRAINT `fk_orch_pairs_high_agents_id_fk` FOREIGN KEY (`high`) REFERENCES `agents`(`id`) ON DELETE CASCADE,
	CONSTRAINT "orch_pairs_ordered" CHECK("low" < "high")
);
--> statement-breakpoint
CREATE INDEX `orch_pairs_by_high` ON `orch_pairs` (`high`);