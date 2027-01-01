# Renovate

Source: [`renovate.yaml`](https://github.com/colonel-byte/cargoship/blob/main/.github/workflows/renovate.yaml). Runs hourly on a cron, on a manual dispatch with a log level and a dry-run toggle, and when the Renovate config itself lands on `main`.

This repository runs Renovate self-hosted rather than through the hosted app: the job mints an installation token from the same GitHub App release-please uses and runs `renovatebot/github-action` against this repository only, reading [`renovate.json5`](https://github.com/colonel-byte/cargoship/blob/main/.github/renovate.json5). The cron is the whole schedule - Renovate only looks at the repository when the workflow fires.

Renovate owns every updater Dependabot used to run here - `gomod` (with the vendored tree re-vendored per branch), the `docker` digests in `containers/*/Dockerfile`, `github-actions` pins, `pre-commit` hook revs, the commitlint `npm` lockfile - plus the annotated custom-regex pins, of which the load-bearing ones are the `ansible-core` and `bash-completion` RPM versions in `containers/ansible/Dockerfile` and `containers/ubi/Dockerfile`. Discovered pins (distro tags, image checksums) stay with the mage targets per [`magefiles/AGENTS.md`](https://github.com/colonel-byte/cargoship/blob/main/magefiles/AGENTS.md).

Go pseudo-versions are the exception: `digest` updates are disabled for `gomod`, because each one is a jump to an arbitrary upstream commit with no release behind it. `go mod tidy` still raises a pseudo-version when another module requires a newer one, and a tagged release is still offered.

Two gates hold an update back after its release. A `gomod` or `github-actions` release is offered only once it is three days old (`minimumReleaseAge`, what Dependabot calls a cooldown), and the `openapi` group's branch is only raised on a Monday (UTC), because go-openapi releases in a ripple over several days that otherwise arrives as a pull request per release. The Dependency Dashboard checkbox raises either early.

Three things are load-bearing:

- **The RPM pins read AlmaLinux 10 repodata directly.** The annotations use Renovate's `rpm` datasource, and a `packageRules` entry points it at the AlmaLinux 10 AppStream and BaseOS `repodata/` directories, so the version-release Renovate writes is one the image build can install. Every copy of a pin is annotated - the `ARG` defaults in both Dockerfiles and the `build_args` in `.goreleaser.yaml` - so one branch moves them together. An earlier arrangement tracked CentOS Stream 10 through repology and had `mage dev:dnfPins` correct the result in `postUpgradeTasks`; the correction only ran on branches that had Go, so the pin pull request wrote a version AlmaLinux had not shipped and the next `gomod` pull request reverted it.
- **`postUpgradeTasks` repairs the vendored tree.** `mage dev:writeOSVOverrides` re-writes the generated `osv-scanner.toml` files that Renovate's own `go mod vendor` deletes. The command must stay allowlisted in `RENOVATE_ALLOWED_COMMANDS` in the workflow - Renovate refuses to read allowed commands from a repository file, and a command that stops matching is skipped with only a log warning; [fix-vendor-osv](fix-vendor-osv.md) backstops that failure.
- **The GitHub App needs Workflows write.** Without it GitHub refuses any change to a file under `.github/workflows/`, so every action-pin update fails while every other update succeeds.

This overlaps [check-pins](check-pins.md), which runs the same `dev:dnfPins` on its own cron and opens an issue with the diff; Renovate upgrades that notification to a pull request.
