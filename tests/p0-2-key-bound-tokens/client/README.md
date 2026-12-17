# P0-2 test program and demo

`p02_client.py` is a small Python program that acts like an AgentWrit agent that **keeps its key**.
It registers agents, then renews, releases and hands on their tokens. Each of those three actions
sends a fresh "proof" signed with the agent's own key, in the format RFC 9449 (DPoP) describes,
signed with Ed25519. It also plays a thief holding a copied token, an old-style caller that sends
only the token (as today's published SDK does), and a separate service that accepts agent tokens.

It is a test tool, not the SDK. The acceptance stories in `../user-stories.md` run it one command
at a time; the demo page runs the same steps.

## What the demo shows

The demo page runs one walk-through against a broker of your choice and shows each step as a row:

1. **Agents A → B → C hand work along.** Each agent proves its own key. Each handed-on token names
   the key of the agent that received it. Green rows.
2. **A thief with a copied token** tries to renew it, cancel it and hand it on, once with the
   token alone and once with a key of its own.
3. **The real agents carry on** with their own tokens and keys.
4. **An app still on today's SDK** sends the token alone.

A switch picks the broker:

- **Before the fix** (the previous version, commit `b3dee2f`): the thief's tries go through (orange,
  "the hole"), the real agents are locked out, and the old-style app works.
- **After the fix** (this version): every thief try is refused with HTTP 401 `invalid_key_proof`
  (red), the real agents carry on (green), and the old-style app gets the same clear refusal.

Tokens, keys and proofs are only ever shown as their first 10 characters and their length.

## What you need

`go`, `git`, `curl`, `jq`, `openssl` and [`uv`](https://docs.astral.sh/uv/). The first `uv` run
downloads the program's two packages (`httpx`, `cryptography`) from PyPI.

## Start the demo

From the repo root, in one shell (`env.sh` defines the helpers; each step is one command):

```bash
export P02_WORK="$TMPDIR/p02-demo"                  # a fresh folder outside the repo
source tests/p0-2-key-bound-tokens/env.sh
p02_mode vps
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
p02_broker new                                      # this version, 127.0.0.1:18082
p02_app_register                                    # operator registers the demo app (awrit)
p02_build_prev                                      # previous version b3dee2f, ./bin/broker-p02prev
p02_prev_up                                         # previous version, 127.0.0.1:18083
p02_prev_app_register
p02 demo --port 8099
```

Open <http://127.0.0.1:8099/>. Both brokers should show "answers". Pick "Before the fix" or
"After the fix" and press **Run the walk-through** (about ten seconds).

`p02_build_prev` also builds a Docker image of the previous version (`agentwrit-broker:p02prev`),
used by the container-mode stories. Every broker binds to 127.0.0.1 only, and the work folder holds
its own database, signing key and admin secret, so nothing else on the machine is touched.

## Stop and clean up

Stop the demo with Ctrl-C, then:

```bash
p02_teardown
```

This stops both brokers, removes the previous version's worktree and `./bin/broker-p02prev`, and
deletes the keys, tokens and proofs the program kept in the work folder. Remove the
`agentwrit-broker:p02prev` image with `docker image rm agentwrit-broker:p02prev` if
`p02_build_prev` built it.

## Safety notes

- The page answers on 127.0.0.1 only. It refuses other Host headers, and it takes JSON only on
  `POST /run`.
- App credentials come from environment variables that `env.sh` sets from the operator's file in
  the work folder. The program never writes them anywhere.
- The program refuses to run without a work folder (`P02_CLIENT_WORK`, set by `env.sh`, or
  `--work`), so keys and tokens never land in the repo folder.
- `p02 scan PATH…` checks files for any token, proof or key the program held, and prints counts
  only.
