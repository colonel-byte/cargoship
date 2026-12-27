# check-pins.yaml

**Triggers:** scheduled every 2 days at 06:00 UTC, and manual dispatch.

Two independent jobs that look for newer upstream versions and file a GitHub issue when they find one:

- **check-dnf-pins** - runs `mage dev:dnfPins` to check for newer AlmaLinux 10 DNF package versions used in containers and `.goreleaser.yaml`. If the run produces a diff, it opens or updates a tracking issue (keyed by an HTML comment marker) with the proposed diff.
- **check-engine-pins** - runs `mage generate:updatePins` to check for newer releases of every flavor pinned in `thirdparty-src/pins.json` - k3s, RKE2, upstream and k0s. It keeps one tracking issue per flavor, each keyed by its own marker and listing the tags that moved, and closes a flavor's issue once its pins have caught up. An issue cannot be assigned to a team, so each one mentions `@colonel-byte/maintainers` instead.

Neither job pushes a fix itself - both leave the change in an issue for a human to apply by running the named mage target locally. For the engine pins, `refresh-examples.yaml` opens a weekly pull request per flavor that carries the same pin moves.
