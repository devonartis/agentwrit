# Caller text in the audit log: stories

Values a caller chooses are sent to the running broker. The operator uses `awrit`; an app and its agents use HTTP; an auditor reads the database and checks the chain with their own code.

- S1 [PRECONDITION] An ordinary app, agent and delegation write the same entry text as before (no quotes added).
- S2 [ACCEPTANCE] A refused request whose permission name looks like another result: the refusal entry shows the whole name inside quotes, and the outcome stays `denied`.
- S3 [ACCEPTANCE] Agent names, client ids, revoke targets, delegation targets and request paths with spaces, `|`, `=` or line breaks: each entry stays one line and the chosen text stays inside quotes, also in the `awrit` table.
- S4 [ACCEPTANCE] An agent name holding a word the secret hider looks for: the entry still shows permissions, `max_ttl`, creator and app id, and what follows the word is not stored.
- S5 [ACCEPTANCE] After a restart the auditor finds every entry with an unbroken chain, and what the API returns matches its fingerprints.
