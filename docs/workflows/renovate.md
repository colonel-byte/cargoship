# Renovate

Source: [`renovate.yaml`](https://github.com/colonel-byte/cargoship/blob/main/.github/workflows/renovate.yaml). Runs hourly on a cron, on a manual dispatch with a log level and a dry-run toggle, and when the Renovate config itself lands on `main`.

This repository runs Renovate self-hosted rather than through the hosted app: the job mints an installation token from the same GitHub App release-please uses and runs `renovatebot/github-action` against this repository only, reading [`renovate.json5`](https://github.com/colonel-byte/cargoship/blob/main/.github/renovate.json5). The cron is the whole schedule - Renovate only looks at the repository when the workflow fires.

Unlike the sibling repositories, Renovate here is scoped to a single pin: `enabledManagers` turns on only the custom regex manager, and the only annotated pin is the `ansible-core` RPM version in `containers/ansible/Dockerfile`. Everything else stays with Dependabot and the mage targets per [`magefiles/AGENTS.md`](https://github.com/colonel-byte/cargoship/blob/main/magefiles/AGENTS.md).

Two things are load-bearing:

- **The update signal is a proxy.** repology does not index AlmaLinux 10, so the annotation tracks `centos_stream_10/ansible-core` - the same el10 package stream - and repology reports the bare upstream version without the RPM release suffix.
- **`postUpgradeTasks` runs the pin's real owner.** On every Renovate branch, `mage dev:dnfPins` queries AlmaLinux 10 repodata and rewrites the full version-release into `containers/ansible/Dockerfile`, `containers/ubi/Dockerfile` and `.goreleaser.yaml`, replacing Renovate's bare-version edit. If AlmaLinux has not yet shipped the Stream version that opened the branch, dnfPins reverts the edit and the empty branch is dropped. The command must stay allowlisted in `RENOVATE_ALLOWED_COMMANDS` in the workflow - Renovate refuses to read allowed commands from a repository file, and a command that stops matching is skipped with only a log warning.

This overlaps [check-pins](check-pins.md), which runs the same `dev:dnfPins` on its own cron and opens an issue with the diff; Renovate upgrades that notification to a pull request for the ansible-core pin.
