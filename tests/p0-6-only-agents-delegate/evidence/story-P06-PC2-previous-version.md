# P06-PC2 — The previous broker version is available [PRECONDITION]

**Who:** The developer preparing the test run.

**What:** Two stories are about things that happened *before* this fix: an app registered with an operator permission in its limit, and an agent token that was given operator permissions. To test them honestly we need the real broker from before the fix. The developer builds the last version before the fix (`develop` commit 6a3c10b) as a program and as a container image, from a separate copy of the code so the working copy is not touched.

**Why:** Without the real previous version we would be faking the history the fix has to cope with, and the upgrade stories would prove nothing.

**How to run:** Source the environment file and run the build helper. Then check the program runs and the image is listed.

**Expected:** "previous source at commit 6a3c10b", "built ./bin/broker-prev", "built image agentwrit-broker:prev", and the image appears in the list.

## Test Output

### Build the previous version (once, both modes)
```
$ p6_build_prev; docker image ls agentwrit-broker:prev --format "{{.Repository}}:{{.Tag}} {{.ID}} {{.CreatedSince}}"
previous source at commit 6a3c10b
built ./bin/broker-prev (go1.26.12)
built image agentwrit-broker:prev
agentwrit-broker:prev 4320956db913 22 minutes ago
[command exit status: 0]
```

## Verdict

PASS — the previous version (develop 6a3c10b, the last commit before P0-6) was checked out in a separate worktree and built as ./bin/broker-prev (Go 1.26.12) and as image agentwrit-broker:prev. The image shows '22 minutes ago' because Docker reused the identical layers from the P0-4 re-check build of the same code (6a3c10b is that merge); the content is the previous version.
