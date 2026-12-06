CREATE TABLE `grant_signers` (
	`host_id` text PRIMARY KEY,
	`kind` text NOT NULL,
	`key_name` text NOT NULL,
	`signer` text NOT NULL,
	`algorithm` text NOT NULL,
	`public_key` text NOT NULL,
	`always_verified` integer NOT NULL,
	`enrolled_at` integer NOT NULL,
	CONSTRAINT `fk_grant_signers_host_id_hosts_id_fk` FOREIGN KEY (`host_id`) REFERENCES `hosts`(`id`),
	CONSTRAINT "grant_signers_kind" CHECK("kind" IN ('tpm','pin','hello')),
	CONSTRAINT "grant_signers_algorithm" CHECK("algorithm" IN ('rsa-pkcs1-sha256','ecdsa-p256-sha256')),
	CONSTRAINT "grant_signers_verified" CHECK("always_verified" IN (0,1))
);
