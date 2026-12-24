# Settings for this live test. Holds no secrets: live.py makes a random admin
# secret for each run. Source it to drive the same broker by hand.
export COMPOSE_PROJECT_NAME=row19renew
export AA_HOST_PORT=18219
export AA_PUBLIC_URL=http://127.0.0.1:18219
export AACTL_BROKER_URL=http://127.0.0.1:18219
export AA_MAX_SESSION_TTL=300
