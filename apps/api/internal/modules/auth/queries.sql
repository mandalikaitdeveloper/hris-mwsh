-- An Account is open while its status is active and closes_at has not come: the job that closes it may run later
-- (ADR 0031). Each statement that opens something asks for both.

-- name: GetLiveSession :one
-- A closed Account matches nothing. The database compares both ends; only an employee session has no fixed one (BR7).
SELECT s.id, s.account_id
FROM sessions s
JOIN accounts a ON a.id = s.account_id AND a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp())
WHERE s.token_hash = @token_hash
  AND s.audience = @audience
  AND s.revoked_at IS NULL
  AND (s.expires_at IS NULL OR s.expires_at > now())
  AND s.last_seen_at > now() - make_interval(mins => @idle_minutes::int);

-- name: TouchSession :exec
-- At most one write per minute and session (S31).
UPDATE sessions SET last_seen_at = now(), updated_at = now()
WHERE id = @id AND last_seen_at < now() - interval '1 minute';

-- name: InsertSession :exec
-- Without a lifetime the sum is NULL: the session has no fixed end.
INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
VALUES (@id, @account_id, @audience, @token_hash, @password_at,
        now() + make_interval(mins => sqlc.narg(lifetime_minutes)::int));

-- name: GetBoundEmployee :one
-- The caller reads this as the Account, before the Company is known (ADR 0015).
SELECT company_id, employee_id FROM account_employees WHERE account_id = @account_id;

-- name: GetSignInAccount :one
-- A name is one of the two or neither. Neither still runs, so an unknown name costs the same as a known one.
SELECT id, password_hash,
    (status = 'active' AND (closes_at IS NULL OR closes_at > statement_timestamp()))::boolean AS active
FROM accounts
WHERE username = sqlc.narg(username)::text OR email = sqlc.narg(email)::text;

-- name: LockAccount :one
-- The Account row comes before its sessions (N2). A change that ran first is seen here.
SELECT password_hash, version, (status = 'closed')::boolean AS closed, (closes_at IS NOT NULL)::boolean AS closing,
    (status = 'active' AND (closes_at IS NULL OR closes_at > statement_timestamp()))::boolean AS active
FROM accounts WHERE id = @id FOR NO KEY UPDATE;

-- name: SetPasswordHash :exec
UPDATE accounts SET password_hash = @password_hash, updated_at = now() WHERE id = @id;

-- name: GetAccountProfile :one
SELECT username, display_name FROM accounts WHERE id = @id;

-- name: GetSessionEnds :one
SELECT expires_at, (last_seen_at + make_interval(mins => @idle_minutes::int))::timestamptz AS idle_ends_at
FROM sessions WHERE id = @id;

-- name: GetSessionToSignOut :one
-- The same conditions as a live session, for both audiences: a dead token ends nothing.
SELECT s.id, s.account_id, s.audience
FROM sessions s
JOIN accounts a ON a.id = s.account_id AND a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp())
WHERE s.token_hash = @token_hash
  AND s.revoked_at IS NULL
  AND (s.expires_at IS NULL OR s.expires_at > now())
  AND s.last_seen_at > now() - make_interval(mins =>
      CASE s.audience WHEN 'hr' THEN @hr_idle_minutes::int ELSE @employee_idle_minutes::int END);

-- name: RevokeSession :execrows
-- One winner: a second sign-out changes nothing.
UPDATE sessions SET revoked_at = now(), updated_at = now() WHERE id = @id AND revoked_at IS NULL;

-- The clean-up (D11). The age of a row counts from its first end; LEAST skips a NULL. ARRAY runs the sub-select
-- once, so a statement never takes more than the batch. A locked row waits for the next run.

-- name: DeleteEndedHandoffKeys :execrows
DELETE FROM handoff_keys WHERE id = ANY (ARRAY(
    SELECT h.id FROM handoff_keys h
    WHERE LEAST(h.used_at, h.expires_at) < now() - make_interval(mins => @kept_minutes::int)
    LIMIT @batch::int FOR UPDATE SKIP LOCKED));

-- name: DeleteEndedSessions :execrows
-- Only an employee session ends by the idle time here: an HR session has a fixed end. A session stays while a
-- handoff key names it.
DELETE FROM sessions WHERE id = ANY (ARRAY(
    SELECT s.id FROM sessions s
    WHERE LEAST(s.revoked_at, s.expires_at,
                CASE WHEN s.audience = 'employee' THEN s.last_seen_at + make_interval(mins => @idle_minutes::int) END)
          < now() - make_interval(mins => @kept_minutes::int)
      AND NOT EXISTS (SELECT 1 FROM handoff_keys h WHERE h.session_id = s.id)
    LIMIT @batch::int FOR UPDATE SKIP LOCKED));

-- name: DeleteEndedAccessLinks :execrows
DELETE FROM access_links WHERE id = ANY (ARRAY(
    SELECT l.id FROM access_links l
    WHERE LEAST(l.used_at, l.voided_at, l.expires_at) < now() - make_interval(mins => @kept_minutes::int)
    LIMIT @batch::int FOR UPDATE SKIP LOCKED));

-- name: DeleteEndedTrustedDevices :execrows
DELETE FROM trusted_devices WHERE id = ANY (ARRAY(
    SELECT d.id FROM trusted_devices d
    WHERE d.expires_at < now() - make_interval(mins => @kept_minutes::int)
    LIMIT @batch::int FOR UPDATE SKIP LOCKED));

-- name: DeleteEndedChallenges :execrows
DELETE FROM sign_in_challenges WHERE id = ANY (ARRAY(
    SELECT c.id FROM sign_in_challenges c
    WHERE LEAST(c.used_at, c.expires_at) < now() - make_interval(mins => @kept_minutes::int)
    LIMIT @batch::int FOR UPDATE SKIP LOCKED));

-- Access links

-- name: VoidOpenAccessLinks :execrows
-- Before an issue: an expired link is still open for the unique index.
UPDATE access_links SET voided_at = now(), updated_at = now()
WHERE account_id = @account_id AND used_at IS NULL AND voided_at IS NULL;

-- name: VoidLiveAccessLink :one
-- The void of HR ends a link that still works. An expired one is no open link.
UPDATE access_links SET voided_at = now(), updated_at = now()
WHERE account_id = @account_id AND used_at IS NULL AND voided_at IS NULL AND expires_at > now()
RETURNING id;

-- name: InsertAccessLink :one
INSERT INTO access_links (id, account_id, token_hash, purpose, rights, expires_at)
VALUES (@id, @account_id, @token_hash, @purpose, @rights, now() + make_interval(mins => @lifetime_minutes::int))
RETURNING expires_at;

-- name: GetOpenAccessLink :one
SELECT purpose, rights, expires_at FROM access_links
WHERE account_id = @account_id AND used_at IS NULL AND voided_at IS NULL AND expires_at > now();

-- name: GetRedeemableAccessLink :one
-- A closed Account matches nothing. has_factor decides the shortest password (BR16).
SELECT l.id, l.account_id, l.rights,
    EXISTS (SELECT 1 FROM second_factors f WHERE f.account_id = l.account_id AND f.confirmed_at IS NOT NULL) AS has_factor
FROM access_links l
JOIN accounts a ON a.id = l.account_id AND a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp())
WHERE l.token_hash = @token_hash AND l.used_at IS NULL AND l.voided_at IS NULL AND l.expires_at > now();

-- name: UseAccessLink :execrows
-- One winner: a second redeem of the link changes nothing (BR13).
UPDATE access_links l SET used_at = now(), updated_at = now()
FROM accounts a
WHERE l.id = @id AND a.id = l.account_id AND a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp())
  AND l.used_at IS NULL AND l.voided_at IS NULL AND l.expires_at > now();

-- name: VoidAccessLink :execrows
-- The end of one link whose person gained a right. One winner (D12).
UPDATE access_links SET voided_at = now(), updated_at = now()
WHERE id = @id AND used_at IS NULL AND voided_at IS NULL;

-- name: RevokeAccountSessions :execrows
UPDATE sessions SET revoked_at = now(), updated_at = now()
WHERE account_id = @account_id AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now());

-- name: DeleteAccountTrustedDevices :many
-- The ids are for one audit entry per removed device.
DELETE FROM trusted_devices WHERE account_id = @account_id RETURNING id;

-- name: DeleteAccountChallenges :exec
-- A sign-in that was started with the old password must not finish.
DELETE FROM sign_in_challenges WHERE account_id = @account_id;

-- HR sign-in

-- name: GetSecondFactor :one
SELECT secret, confirmed_at FROM second_factors WHERE account_id = @account_id;

-- name: InsertChallenge :exec
-- Without a time, the password was typed now. A challenge from the other app copies the time of its session (BR9).
INSERT INTO sign_in_challenges (id, account_id, kind, token_hash, needs_password, password_at, expires_at)
VALUES (@id, @account_id, @kind, @token_hash, @needs_password, COALESCE(sqlc.narg(password_at)::timestamptz, now()),
        now() + make_interval(mins => @lifetime_minutes::int));

-- name: GetChallengeByToken :one
SELECT id, account_id, needs_password FROM sign_in_challenges WHERE token_hash = @token_hash;

-- name: CountChallengeAttempt :execrows
-- The limit stands in the WHERE, so parallel calls cannot pass it (D08, S15).
UPDATE sign_in_challenges SET attempts = attempts + 1, updated_at = now()
WHERE id = @id AND used_at IS NULL AND expires_at > now() AND attempts < @max_attempts::int;

-- name: LockChallenge :one
-- The caller holds the lock of the Account row (N2).
SELECT attempts, password_at FROM sign_in_challenges
WHERE id = @id AND kind = @kind AND used_at IS NULL AND expires_at > now()
FOR UPDATE;

-- name: UseChallenge :execrows
UPDATE sign_in_challenges SET used_at = now(), updated_at = now() WHERE id = @id AND used_at IS NULL;

-- name: SaveUnconfirmedFactor :execrows
-- A confirmed factor is never replaced here: no row means that the Account has one (D12).
INSERT INTO second_factors (account_id, secret) VALUES (@account_id, @secret)
ON CONFLICT (account_id) DO UPDATE SET secret = EXCLUDED.secret, updated_at = now()
WHERE second_factors.confirmed_at IS NULL;

-- name: ConfirmFactor :execrows
UPDATE second_factors SET confirmed_at = now(), last_step = @step, updated_at = now()
WHERE account_id = @account_id AND confirmed_at IS NULL;

-- name: UseFactorStep :execrows
-- A time step works once: only a later one than the stored one passes (D12).
UPDATE second_factors SET last_step = @step, updated_at = now()
WHERE account_id = @account_id AND confirmed_at IS NOT NULL AND (last_step IS NULL OR last_step < @step::bigint);

-- name: DeleteRecoveryCode :execrows
DELETE FROM recovery_codes WHERE account_id = @account_id AND code_hash = @code_hash;

-- name: DeleteRecoveryCodes :exec
DELETE FROM recovery_codes WHERE account_id = @account_id;

-- name: InsertRecoveryCodes :exec
INSERT INTO recovery_codes (account_id, code_hash)
SELECT @account_id, unnest(@code_hashes::bytea[]);

-- Trusted devices (BR23)

-- name: InsertTrustedDevice :exec
INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
VALUES (@id, @account_id, @token_hash, @label, now() + make_interval(mins => @lifetime_minutes::int));

-- name: UseTrustedDevice :execrows
-- The token opens only the Account that it belongs to, and a use never moves the end (AB10).
UPDATE trusted_devices SET last_used_at = now(), updated_at = now()
WHERE token_hash = @token_hash AND account_id = @account_id AND expires_at > now();

-- name: ListTrustedDevices :many
-- Each device takes a code and lives 30 days, so the limit is only a bound on the answer (S22).
SELECT id, label, created_at, last_used_at, expires_at FROM trusted_devices
WHERE account_id = @account_id AND expires_at > now()
ORDER BY last_used_at DESC, id DESC
LIMIT 100;

-- name: DeleteTrustedDevice :execrows
DELETE FROM trusted_devices WHERE id = @id AND account_id = @account_id;

-- Change between the apps

-- name: InsertHandoffKey :exec
INSERT INTO handoff_keys (id, session_id, token_hash, audience, expires_at)
VALUES (@id, @session_id, @token_hash, @audience, now() + make_interval(mins => @lifetime_minutes::int));

-- name: GetHandoffKey :one
SELECT h.id, h.session_id, s.account_id
FROM handoff_keys h
JOIN sessions s ON s.id = h.session_id
WHERE h.token_hash = @token_hash AND h.audience = @audience;

-- name: LockLiveSession :one
-- The session that made a key must still live. The lock holds back a sign-out until the new session exists.
SELECT password_at FROM sessions
WHERE id = @id
  AND audience = @audience
  AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > now())
  AND last_seen_at > now() - make_interval(mins => @idle_minutes::int)
FOR SHARE;

-- name: UseHandoffKey :execrows
-- One winner (D12).
UPDATE handoff_keys SET used_at = now(), updated_at = now()
WHERE id = @id AND used_at IS NULL AND expires_at > now();

-- name: GetPasswordHash :one
SELECT password_hash FROM accounts WHERE id = @id;

-- Own account and end of access

-- name: RevokeOtherSessions :execrows
-- The session in use stays (BR20).
UPDATE sessions SET revoked_at = now(), updated_at = now()
WHERE account_id = @account_id AND id <> @keep_id AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now());

-- name: DeleteSecondFactor :exec
DELETE FROM second_factors WHERE account_id = @account_id;

-- name: CountActiveAccounts :one
SELECT count(*) FROM accounts a WHERE a.id = ANY(@ids::uuid[])
    AND a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp());

-- name: CountStayingAccounts :one
-- A planned close counts as gone: later, nobody asks again whether another holder is left (BR28).
SELECT count(*) FROM accounts WHERE id = ANY(@ids::uuid[]) AND status = 'active' AND closes_at IS NULL;

-- name: SetAccountClosed :exec
UPDATE accounts SET status = 'closed', updated_at = now() WHERE id = @id;

-- A new Account

-- name: ListUsernames :many
-- There are at most 17 576 of them (BR21).
SELECT username FROM accounts;

-- name: InsertAccount :exec
INSERT INTO accounts (id, username, email, display_name)
VALUES (@id, @username, sqlc.narg(email), @display_name);

-- name: InsertNewAccount :execrows
-- No row means that another Account has the username. Only that rule is skipped: a taken email stays an error.
INSERT INTO accounts (id, username, email, display_name)
VALUES (@id, @username, sqlc.narg(email), @display_name)
ON CONFLICT (username) DO NOTHING;

-- The people of the HR app

-- name: GetAccountForHR :one
SELECT id, username, email, display_name, (password_hash IS NOT NULL)::boolean AS has_password, version,
    (status = 'active' AND (closes_at IS NULL OR closes_at > statement_timestamp()))::boolean AS active
FROM accounts WHERE id = @id;

-- name: ListAccountNames :many
SELECT id, username, display_name FROM accounts WHERE id = ANY(@ids::uuid[]);

-- name: UpdateAccountProfile :one
UPDATE accounts SET display_name = @display_name, email = sqlc.narg(email), version = version + 1, updated_at = now()
WHERE id = @id AND version = @version
RETURNING version;

-- name: RaiseAccountVersion :one
-- A change of a role is a change of the person, so an open page of the person becomes stale (D12).
UPDATE accounts SET version = version + 1, updated_at = now() WHERE id = @id AND version = @version RETURNING version;

-- The Account of an Employee. Each change runs under the lock of the row.

-- name: InsertAccountEmployee :exec
INSERT INTO account_employees (account_id, company_id, employee_id) VALUES (@account_id, @company_id, @employee_id);

-- name: GetAccountOfEmployee :one
SELECT account_id FROM account_employees WHERE company_id = @company_id AND employee_id = @employee_id;

-- name: ListAccountsOfEmployees :many
SELECT b.employee_id, a.id, a.username, (a.password_hash IS NOT NULL)::boolean AS has_password,
    (a.status = 'active' AND (a.closes_at IS NULL OR a.closes_at > statement_timestamp()))::boolean AS active
FROM account_employees b JOIN accounts a ON a.id = b.account_id
WHERE b.company_id = @company_id AND b.employee_id = ANY(@employee_ids::uuid[]);

-- name: RenameAccount :execrows
UPDATE accounts SET display_name = @display_name, version = version + 1, updated_at = now()
WHERE id = @id AND display_name <> @display_name;

-- name: SetAccountClosesAt :exec
UPDATE accounts SET closes_at = sqlc.narg(closes_at), updated_at = now() WHERE id = @id;

-- name: SetAccountReopened :exec
UPDATE accounts SET status = 'active', closes_at = NULL, password_hash = NULL, updated_at = now() WHERE id = @id;
