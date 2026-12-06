CREATE TABLE `grant_challenges` (
	`nonce` text PRIMARY KEY,
	`request_id` text NOT NULL,
	`digest` text NOT NULL,
	`issued_at` integer NOT NULL,
	`expires_at` integer NOT NULL,
	CONSTRAINT `fk_grant_challenges_request_id_grant_requests_id_fk` FOREIGN KEY (`request_id`) REFERENCES `grant_requests`(`id`) ON DELETE CASCADE,
	CONSTRAINT "grant_challenges_expiry" CHECK("expires_at" > "issued_at")
);
--> statement-breakpoint
CREATE TABLE `grant_signatures` (
	`request_id` text PRIMARY KEY,
	`nonce` text NOT NULL UNIQUE,
	`signature` text NOT NULL,
	CONSTRAINT `fk_grant_signatures_request_id_grant_approvals_request_id_fk` FOREIGN KEY (`request_id`) REFERENCES `grant_approvals`(`request_id`) ON DELETE CASCADE,
	CONSTRAINT `fk_grant_signatures_nonce_grant_challenges_nonce_fk` FOREIGN KEY (`nonce`) REFERENCES `grant_challenges`(`nonce`)
);
