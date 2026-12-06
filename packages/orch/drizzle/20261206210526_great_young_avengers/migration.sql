ALTER TABLE `grant_signers` RENAME COLUMN `enrolled_at` TO `chosen_at`;--> statement-breakpoint
PRAGMA foreign_keys=OFF;--> statement-breakpoint
CREATE TABLE `__new_grant_signers` (
	`host_id` text PRIMARY KEY,
	`kind` text NOT NULL,
	`key_name` text,
	`signer` text,
	`algorithm` text,
	`public_key` text,
	`always_verified` integer,
	`chosen_at` integer NOT NULL,
	CONSTRAINT `fk_grant_signers_host_id_hosts_id_fk` FOREIGN KEY (`host_id`) REFERENCES `hosts`(`id`),
	CONSTRAINT "grant_signers_kind" CHECK("kind" IN ('off','tpm','pin','hello')),
	CONSTRAINT "grant_signers_key" CHECK(("kind" = 'off' AND "key_name" IS NULL AND "signer" IS NULL AND "algorithm" IS NULL AND "public_key" IS NULL AND "always_verified" IS NULL) OR ("kind" <> 'off' AND "key_name" IS NOT NULL AND "signer" IS NOT NULL AND "algorithm" IS NOT NULL AND "public_key" IS NOT NULL AND "always_verified" IS NOT NULL)),
	CONSTRAINT "grant_signers_algorithm" CHECK("algorithm" IN ('rsa-pkcs1-sha256','ecdsa-p256-sha256')),
	CONSTRAINT "grant_signers_verified" CHECK("always_verified" IN (0,1))
);
--> statement-breakpoint
INSERT INTO `__new_grant_signers`(`host_id`, `kind`, `key_name`, `signer`, `algorithm`, `public_key`, `always_verified`, `chosen_at`) SELECT `host_id`, `kind`, `key_name`, `signer`, `algorithm`, `public_key`, `always_verified`, `chosen_at` FROM `grant_signers`;--> statement-breakpoint
DROP TABLE `grant_signers`;--> statement-breakpoint
ALTER TABLE `__new_grant_signers` RENAME TO `grant_signers`;--> statement-breakpoint
PRAGMA foreign_keys=ON;