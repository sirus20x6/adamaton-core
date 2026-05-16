# credentialstore threat model

Updated 2026-05-13 as part of the sqlite → postgres migration (phase 1d).

## What this store protects

Each credential row stores opaque ciphertext sealed with AES-256-GCM.
The (id, name, type) tuple is length-prefix-encoded into the AEAD's
additional-authenticated-data, so an attacker with DB-write access who
copies the `encrypted_data` column from one row to another sees the
swapped row's `GetDecrypted` return `ErrCredentialUnavailable` (the AEAD
tag check fails against the new row's AAD).

The encryption key (32 bytes, base64-encoded) is supplied via the
`CREDENTIAL_ENCRYPTION_KEY` env var, read once via `sync.Once`, and
immediately `unsetenv`'d so it does not linger in `/proc/<pid>/environ`,
core dumps, or accidental log dumps. The decrypted AEAD is cached
process-wide so a second store opened in the same process can reuse it
without re-reading the env var (which is gone by then).

Decrypt failures collapse to a single sentinel — `ErrCredentialUnavailable`
— rather than reporting which step failed (base64, length, tag, AAD).
This denies an attacker a side channel to probe the store. The error
contract documented on the sentinel preserves the sqlite-era distinction
between "row absent" (`sql.ErrNoRows`) and "row present but
undecryptable" (`ErrCredentialUnavailable`); under postgres the pgx
`ErrNoRows` is translated to `sql.ErrNoRows` at the boundary so callers
need no change.

## What CHANGED in the postgres migration

The sqlite implementation set `PRAGMA secure_delete=ON`, which makes
DELETE statements overwrite the freed pages so deleted ciphertext is not
left readable on a forensic disk image. **Postgres has no per-row
equivalent.** Deleted rows become dead tuples in the heap page. VACUUM
reclaims the space but does not overwrite it; `VACUUM FULL` rewrites
the table but does not touch WAL segments. WAL archival retains every
written ciphertext for the configured retention window even after the
visible row is gone.

The sqlite implementation also chmod'd the DB file and its WAL/SHM
sidecars to 0600 so the credential file was not group/world readable.
With postgres, the on-disk data directory is owned by the postgres
service account with mode 0700, and access is gated by GRANT/role
membership rather than per-file ACL.

These two changes shift the residual on-disk-exposure ceiling. The
mitigations that replace them — and that the operator MUST configure —
are listed below.

## New ceiling (postgres-era)

Defense in depth: **all four** of the following must be in place for the
threat model to hold.

1. **AES-256-GCM at the column level (unchanged).** The store still
   never reads or writes plaintext to disk. An attacker with raw heap /
   WAL access sees ciphertext only.

2. **Role isolation.** Operators must create a dedicated `creds_rw`
   role with `GRANT` only on `creds.*`, and run the apiserver / worker
   under that role. Other gogents services (budget, workflowstore,
   delegator) use distinct roles with grants on their own schemas; a
   SQLi or privilege-escalation bug in those services cannot read the
   `creds` schema.

3. **At-rest encryption of the postgres data directory.** LUKS on the
   underlying filesystem is the canonical answer. Without it, an
   attacker who exfiltrates the raw heap or WAL files reads the
   ciphertext column unencrypted-at-the-fs-layer. With AES-GCM column
   encryption on top, they still don't get plaintext — but defense in
   depth says we encrypt at both layers, not one.

4. **Periodic DEK rotation + VACUUM.** When rotating
   `CREDENTIAL_ENCRYPTION_KEY`, the rotation routine re-encrypts every
   row under the new key (writes a new ciphertext, bumps `key_version`,
   then DELETEs the row, then COMMITs and runs `VACUUM creds.credentials`).
   Combined with WAL retention bounded to days rather than weeks, this
   gives a finite window during which residual ciphertext from the old
   DEK could be recovered — but recovering it requires the OLD DEK,
   which has already been overwritten in memory and was never on disk.

The rotation routine itself is **deferred work** — the schema records
`key_version` and `cipher_suite` per row in preparation, and
`GetDecrypted` rejects rows with `key_version != currentKeyVersion`
under the version_skew metric label. When the rotation lands it
becomes the dispatch point for a versioned key ring.

## What this DOESN'T protect against

- An attacker who reads the live process memory: the cached AEAD lives
  there. (`mlock` is not used; rationale: the kernel can still page
  it out, and Linux's `protect_kernel_with_lock` would be needed to
  make the protection meaningful.)
- An attacker who can patch the binary or inject a goroutine: trivial.
- An attacker with the encryption key: trivial (it's the key).
- Side-channel timing attacks on the AEAD: AES-GCM via crypto/aes uses
  AES-NI where available, which mitigates cache-timing attacks; pure
  software paths (e.g. on hosts without AES-NI) leak slightly more.
- Replay attacks on the credential payload itself: not the store's job
  — the consumer is responsible for treating each `GetDecrypted` as a
  fresh use of the secret and rotating issued tokens via the upstream
  service.

## Open items

- DEK rotation routine + key-ring dispatch in `GetDecrypted`. Tracked
  on the audit-pass-15 list.
- `pgcrypto` column-level encryption layered under the existing
  application-side AEAD. Adds nothing if the application-side AEAD
  holds, but provides defense in depth if a future bug widens the
  application-side ciphertext to leak. Low priority.
- A `secure_delete`-equivalent app-level shred: write a random blob
  into `encrypted_data` before the DELETE so dead tuples and WAL
  segments don't carry the original ciphertext through reclaim. Cheap
  to add; probably worth it on the next pass.
