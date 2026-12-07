# Why vendor/ carries four generated osv-scanner.toml files

`go mod vendor` copies four files into `vendor/` that have nothing to do with Go: a `package-lock.json` under `golang.org/x/telemetry`, and a `requirements` file each under `github.com/theupdateframework/go-tuf`, `github.com/txn2/txeh` and `go.opentelemetry.io/otel`. Next to each of them now sits a generated `osv-scanner.toml` that tells a scanner to skip that ecosystem. This document records why those four files exist, why they are generated rather than committed by hand, and what they deliberately do not cover.

## What forced it

The [OpenSSF Scorecard](https://securityscorecards.dev/viewer/?uri=github.com/colonel-byte/cargoship) Vulnerabilities check runs osv-scanner recursively over the whole checkout and scores it in `checks/evaluation/vulnerabilities.go` as `MaxResultScore - numVulnsFound`, floored at zero. There is no severity weighting and no reachability analysis: every finding is one point, so ten findings and four hundred score the same. The check read 0 against 42 findings, and `vendor/` supplied 40 of them.

| Manifest                                                            | Ecosystem | Findings | What it pins                                                       |
| ------------------------------------------------------------------- | --------- | -------- | ------------------------------------------------------------------ |
| `vendor/golang.org/x/telemetry/package-lock.json`                   | npm       | 34       | The devDependencies of the web UI x/telemetry serves from its repo |
| `vendor/github.com/theupdateframework/go-tuf/requirements-test.txt` | PyPI      | 5        | The Python harness go-tuf runs its own conformance tests under     |
| `vendor/github.com/txn2/txeh/requirements-docs.txt`                 | PyPI      | 1        | The MkDocs toolchain that builds txeh's documentation site         |
| `vendor/go.opentelemetry.io/otel/requirements.txt`                  | PyPI      | 0        | A `codespell` pin for otel's own spelling check                    |

None of it is a cargoship dependency. Nothing in those files is compiled, executed, installed or shipped; they are in the tree because they happen to sit in the directory of a module cargoship imports Go packages from, and `go mod vendor` copies directories. `govulncheck -mode=source ./...` -- which resolves what the binaries actually call -- reports zero.

So the advisories are true statements about postcss and mkdocs-material, and false statements about cargoship. The check was not measuring this repository.

The otel row is zero findings today and has an override anyway. A `requirements.txt` with one package in it is one CVE away from costing a point, and the whole purpose of the arrangement is that a new advisory upstream is not an event here.

## Deleting the files does not work, and neither does un-vendoring

`rm -rf vendor && go mod vendor` puts all four back; they are part of what the vendoring step produces. Removing them by hand means removing them again after every dependency bump, and a run of `go mod vendor` between the removal and the Scorecard run silently undoes it.

Dropping `vendor/` entirely would have removed the problem at the root and was never a candidate. The tree is vendored so the repository builds on a management node with no route to a module proxy; that constraint is the reason `vendor/` exists at all, and it is not negotiable for a scorecard point.

## The config has to sit beside the manifest

osv-scanner resolves configuration relative to the file it is scanning, not to the root of the scan, and it only consults a single root config when the caller passes `ConfigPath`. Scorecard's `clients/osv.go` builds `osvscanner.ScannerActions` without one. A single `osv-scanner.toml` in the repository root therefore changes nothing at all -- measured, not assumed:

| Arrangement                                   | Score | Findings |
| --------------------------------------------- | ----- | -------- |
| No config                                     | 0     | 42       |
| One `osv-scanner.toml` at the repository root | 0     | 42       |
| One beside each of the four manifests         | 8     | 2        |

That is the entire reason the files are scattered through `vendor/` instead of sitting in one obvious place at the top of the repository, which is what anyone would try first.

## Ecosystem-wide overrides, not lists of advisory IDs

`[[IgnoredVulns]]` suppresses named advisories and works -- it took the count from 42 to 41 when pointed at the one txeh finding. It was rejected because the claim being made here is not "these particular advisories are harmless". It is "this ecosystem is not part of the build", which is a property of the manifest and stays true as the advisory list changes. An ID list would need a commit every time a new CVE landed against a lockfile nobody here reads, and each of those commits would look like a security decision while being pure bookkeeping.

`[[PackageOverrides]]` with only `ecosystem` and `ignore = true` says the intended thing once. Each generated file carries a `reason` and a comment explaining itself to whoever finds it while reading vendored third-party source.

## Generated by mage, not committed by hand

`magefiles/pkg/devtools/osv/osv.go` holds the four entries and the text they render to; `Dev.WriteOSVOverrides` writes them immediately after `go mod vendor` recreates the tree, so the normal way of updating dependencies leaves them in place without anybody remembering. Committing them as ordinary files was the alternative, and it fails the first time somebody runs `mage dev:vendor` and commits the result.

`Dev.VerifyVendor` is the guard, wired into `check-go-mod.yaml`. It fails if a declared override is missing or has drifted from the generator, and -- the half that matters more -- it fails if `vendor/` contains a non-Go dependency manifest that no entry covers. Without that second check, a dependency bump that happens to pull in a module carrying a `Gemfile.lock` would drop the score on some later Scorecard run with nothing in the diff to point at. It fails on the commit that caused it instead.

`Dev.VerifyVendor` also fails when a manifest an entry names has gone away, which is what turns a stale entry into a build error rather than a file quietly doing nothing.

## The dependency updater deletes them, so they are put back

Generating the overrides from `Dev.Vendor` assumed the normal way of updating a dependency goes through mage. It does not. The dependency updater (Dependabot then, Renovate now) re-runs `go mod vendor` itself for every gomod update, the recreated tree arrives without the four files, and `Dev.VerifyVendor` fails the pull request. #464 and #465 each needed a hand-written `ci: readd the osv scanner artifacts` commit on the Dependabot branch, and #463 exported `Dev.WriteOSVOverrides` so that commit could be made without a pointless re-vendor. Renovate's `postUpgradeTasks` in `.github/renovate.json5` now run that target on every branch before the pull request opens, so the files normally never go missing at all.

`.github/workflows/fix-vendor-osv.yaml` is the backstop for when that task is skipped (an `allowedCommands` mismatch logs a warning and nothing else). It is the one workflow here that runs on `pull_request_target`, because it needs a token that can push to the pull request branch and a bot's `pull_request` runs are handed a read-only one. That trigger is also why the job never fetches the pull request at all: it checks out the base branch, runs `Dev.WriteOSVOverrides` against that tree, and writes the four results onto the pull request branch through the git data API -- a blob per changed override, a tree on top of the branch's own tree, a commit, and a fast-forward update of the ref. Putting a freshly bumped dependency's tree on a runner that holds a write token is the specific failure `pull_request_target` is known for, and the API route means it never lands there to begin with. Generating from base is sound because the file contents come from `Overrides` in `magefiles/pkg/devtools/osv/osv.go`, and a dependency bump never touches that file.

An earlier version checked the pull request out beside the base branch and pushed with `git`. It never ran anything out of that checkout either, but Scorecard's Dangerous-Workflow check cannot see that: its `validateUntrustedCodeCheckout` flags any `actions/checkout` in a `pull_request_target` workflow whose `ref` mentions `github.event.pull_request`, which caught both the head checkout and the base one that named `base.sha` -- a trusted commit. The check scored 0 and dropped the overall score by about a point. Dropping `ref` from the base checkout is not a workaround: on `pull_request_target` the default checkout is already the base branch tip, so naming it bought nothing and claimed something the job does not do.

The commit is built with explicit author and committer fields rather than `git commit`, so the `[bot]` identity and the `Signed-off-by` trailer the DCO check wants are carried the same way they were. The ref update is a plain PATCH with no force: the parent is whatever `git/ref/heads/<branch>` returned moments earlier, so a bot push that lands mid-run makes the update fail instead of overwriting the newer commit.

The push uses the release-please GitHub App rather than `GITHUB_TOKEN`, which is not a preference: a push authenticated with `GITHUB_TOKEN` raises no `pull_request` event, so `validate-go-mod` would stay red on the superseded commit and the pull request would still not be mergeable.

Two cases are deliberately left to fail. A bump that drops a module entirely leaves no directory to copy into, and a bump that pulls in a module carrying an uncovered lockfile trips the second half of `Dev.VerifyVendor`. Both need `Overrides` edited by a person, so the workflow skips them and lets the check report.

## What this does not do

It does not raise the check to 10. What remains is Go, and Go is where an override would be wrong: an advisory against a module that is actually in the binary is the thing this check exists to report.

| Advisory        | Module                | Status                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| --------------- | --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GO-2026-5932`  | `golang.org/x/crypto` | Matched on version, not on reachability. The advisory files two ranges: the package `golang.org/x/crypto/openpgp` at every version with no fix, and the module `golang.org/x/crypto` below `v0.58.1-0.20261009181718-2f1f834330b2`. Nothing here imports `openpgp` - `go mod why` reports the main module does not need it, and it is not in `vendor/` - but twenty other x/crypto packages are (`ssh`, `ssh/agent`, `ssh/knownhosts`, `chacha20poly1305`, `argon2` among them), so the module range matches `v0.58.0` on its version alone. Fixed in: an untagged commit above `v0.58.0`, so there is nothing to bump to; it clears on the first tagged release that carries the fix |
| `CVE-2026-1229` | `cloudflare/circl`    | Already fixed upstream. `GO-2026-4550`, the same advisory in the Go database, records the fix in v1.6.3 and the dependency is at v1.6.5; the CVE record carries only a commit range, so the match is a defect in the advisory rather than in the dependency                                                                                                                                                                                                                                                                                                                                                                                                                           |

Neither has a fixed version to move to, so the ceiling is 9. Expect it to move between 8 and 9 without anything here changing: the circl entry is only matched when the OSV snapshot a given Scorecard run downloaded happens to carry it, and it appeared and disappeared between two scans an hour apart while this was being written. The row has already been rewritten once for that reason: it named `CVE-2025-8556` -- a different circl advisory, against FourQ rather than secp384r1 -- which stopped matching and was replaced by `CVE-2026-1229`. Both are commit-range-only records against a module whose version range says it is fixed, so expect the identifier in that row to keep changing while the row itself stays true. A score that oscillates by one for that reason is not a signal, and chasing it with an `[[IgnoredVulns]]` entry for a Go advisory would be the wrong trade -- the honest fix is to get the version range filed against the advisory.

The table carried a third row until the rows were re-verified against the tree: `GO-2026-6225` against `docker-credential-acr-env`, described there as genuinely linked by way of cosign's CLI options. That stopped being true in [#847](https://github.com/colonel-byte/cargoship/pull/847), which dropped keyless signing and took the module with it. It is now absent from `go.mod`, `go.sum`, the module graph and `vendor/modules.txt`, so the advisory has nothing to match and the row was removed rather than rewritten. Both remaining rows are claims about advisory metadata rather than about this repository's code, which is exactly the kind of claim that goes stale without anything here changing - so re-derive them from `go.mod` and the advisory ranges before quoting the ceiling, rather than trusting the numbers in this section.

More broadly, none of this makes anything safer. `govulncheck -mode=source ./...` reported zero before the overrides existed and reports zero after; what changed is that a check which was describing x/telemetry's frontend is now describing cargoship. That is worth the four files and the mage target, and it is worth being clear that it is a measurement fix and not a security fix. The maintenance cost is real and lands on whoever next adds a dependency that carries a lockfile -- `Dev.VerifyVendor` exists so that person gets a clear failure rather than a mystery.
