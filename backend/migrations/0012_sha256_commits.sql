-- 0012_sha256_commits: a version's commit is a full git object id, and a
-- repository made with git's SHA-256 object format has ids of 64 hex digits,
-- not 40 (docs/ARCHITECTURE.md "Submission pipeline"). 0001 took 40 only.
--
-- It only widens what the column takes: every row that is there passes, and a
-- release from before this file runs on it.

ALTER TABLE app_versions DROP CONSTRAINT app_versions_commit_sha_check;
ALTER TABLE app_versions ADD CONSTRAINT app_versions_commit_sha_check
    CHECK (commit_sha ~ '^[0-9a-f]{40}([0-9a-f]{24})?$');
