CREATE TABLE `grant_choice` (
	`id` integer PRIMARY KEY,
	`layer` text NOT NULL,
	`chosen_at` integer NOT NULL,
	CONSTRAINT "grant_choice_one_row" CHECK("id" = 1),
	CONSTRAINT "grant_choice_layer" CHECK("layer" IN ('orch','garm'))
);
--> statement-breakpoint
CREATE TABLE `grant_decisions` (
	`request_id` text PRIMARY KEY,
	`decision` text NOT NULL,
	`decided_at` integer NOT NULL,
	`expires_at` integer,
	CONSTRAINT `fk_grant_decisions_request_id_grant_requests_id_fk` FOREIGN KEY (`request_id`) REFERENCES `grant_requests`(`id`) ON DELETE CASCADE,
	CONSTRAINT "grant_decisions_decision" CHECK("decision" IN ('approve','deny')),
	CONSTRAINT "grant_decisions_expiry" CHECK(("decision" = 'approve' AND "expires_at" > "decided_at") OR ("decision" = 'deny' AND "expires_at" IS NULL))
);
--> statement-breakpoint
CREATE TABLE `grant_request_params` (
	`request_id` text NOT NULL,
	`name` text NOT NULL,
	`value` text NOT NULL,
	CONSTRAINT `grant_request_params_pk` PRIMARY KEY(`request_id`, `name`),
	CONSTRAINT `fk_grant_request_params_request_id_grant_requests_id_fk` FOREIGN KEY (`request_id`) REFERENCES `grant_requests`(`id`) ON DELETE CASCADE
);
--> statement-breakpoint
CREATE TABLE `grant_requests` (
	`id` text PRIMARY KEY,
	`digest` text NOT NULL,
	`kind` text NOT NULL,
	`requested_by` text,
	`requested_at` integer NOT NULL
);
--> statement-breakpoint
CREATE TABLE `grant_spends` (
	`request_id` text PRIMARY KEY,
	`spent_by` text,
	`spent_at` integer NOT NULL,
	CONSTRAINT `fk_grant_spends_request_id_grant_decisions_request_id_fk` FOREIGN KEY (`request_id`) REFERENCES `grant_decisions`(`request_id`) ON DELETE CASCADE
);
--> statement-breakpoint
CREATE INDEX `grant_requests_by_digest` ON `grant_requests` (`digest`);