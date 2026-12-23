# Every permission in the audit log can be read: stories

The operator reads the audit log with `awrit audit events --json`; an app and its agents use HTTP; an outside service asks the broker what an agent's token carries; an auditor reads the database and checks the chain with their own code.

Permissions used below hold words the secret hider looks for, such as `read:data:secret=x`.

- S1 [PRECONDITION] An ordinary app and agent write the same entry text as before.
- S2 [ACCEPTANCE] An agent signs up with such a permission first and others after it. Its sign-up entry shows every permission an outside service sees on the agent's token, followed by the app id. The entries for registering and updating the app, the launch token and a delegation show the whole list too.
- S3 [ACCEPTANCE] Each kind of refusal that lists permissions (over the app's limit, over the launch token, over a narrowed app limit, delegation beyond what is held, an agent on an operator route) shows both lists in full.
- S4 [ACCEPTANCE] Text that is not a permission list is hidden as before: an agent name with `password: ...`, and a refused list holding something that is not a permission.
- S5 [ACCEPTANCE] After a restart the auditor finds an unbroken chain, and what the API returns matches its fingerprints. Entries saved by the earlier version are unchanged.
