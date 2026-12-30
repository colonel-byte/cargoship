# Command strings in this package

## Do not write `<placeholder>` in any string here

Every string in this package is copied verbatim into `docs/commands/` by `mage generate:document`, and those files are chapters of the mdbook. A `Long` description becomes an ordinary markdown paragraph, so `<path>` in one is parsed as an HTML tag that is never closed:

```
WARN unclosed HTML tag `<path>` found in `commands/cargoship_schema.md` while exiting Paragraph
```

The chapter still renders, but everything from the tag to the end of the paragraph can be swallowed, and the warning stays in every build until someone chases it back to this package.

Name a placeholder in capitals instead, which is the convention Cobra already uses for positional arguments in the same strings:

```go
// Yes.
CmdSchemaLong = "... Point an editor at a written file with a '# yaml-language-server: $schema=PATH' comment on the first line."
CmdInstallLabelNodes = "Whether to check and add the node-role.kubernetes.io/PROFILE label on cluster nodes. ..."
```

```go
// No.
CmdSchemaLong = "... Point an editor at a written file with a '# yaml-language-server: $schema=<path>' comment on the first line."
CmdInstallLabelNodes = "Whether to check and add the node-role.kubernetes.io/<profile> label on cluster nodes. ..."
```

The rule covers every string in the package, not only the ones that currently render as prose. Where a string ends up in the generated chapter is a detail of how Cobra formats that command -- a flag description sits inside a fenced block today and is safe there, but a string moved from a flag to a description, or a chapter template that stops fencing, turns a safe angle bracket into a build warning with nothing in the diff to explain it. Capitals are safe everywhere.

Run `CARGOSHIP_MAGE_DOCS_CHILD=1 CARGOSHIP_CONFIG=hack/config.yaml go run ./magefiles/core generate:document` after editing a string here -- the pre-commit hook does it too -- and check that `mdbook build` reports no new warning.

## Name a guide by its published URL, not its path in this repository

Flag help that is over its 125-character cap ends by saying where the rest lives, and it says so with the published page:

```go
// Yes.
CmdPackageCreateFlagContentStore = "`PATH` of a content store to use, not the network. See https://colonel-byte.github.io/cargoship/guides/content-store.html"
```

```go
// No.
CmdPackageCreateFlagContentStore = "`PATH` of a content store to resolve images and files from instead of the network. See docs/guides/content-store.md."
```

A string here is read in a terminal by somebody who has the binary and nothing else. `docs/guides/content-store.md` is a path in a checkout they do not have, so it reads as a file they are meant to find on the machine in front of them, and there is none. The URL is the one form of the reference that is complete without the repository: it can be opened as it stands, copied to a machine that has a browser, or read off a terminal and typed.

Three things follow from choosing it:

- **The URL takes about 72 of the 125 characters.** What is left is a sentence of roughly 50, and less where Cobra appends a `(default ...)`. Write the short sentence first and measure the rendered line, as the root [`AGENTS.md`](../../AGENTS.md#flag-help-125-characters-hard-cap) describes; `--worker-concurrency` has 34 characters of sentence because of its default.
- **A guide's file name is now compiled into released binaries.** Renaming `docs/guides/NAME.md` breaks the help of every release that named it, and nothing fails. A rename needs the redirect [`docs/AGENTS.md`](../../docs/AGENTS.md#a-moved-page-keeps-a-redirect) describes, kept for as long as those releases are in use.
- **The page has to be published before the string is useful.** A guide added in the same change is a 404 until that change is released, which is expected; a URL naming a page that was never written is not. `ls docs/guides/NAME.md` before writing the string.

No trailing full stop after the URL. A terminal that makes links clickable takes the stop as part of the address.

This is for strings an operator reads. A code comment, a workflow comment or a generated example is read inside the repository, where the path is the useful form, and stays `docs/guides/NAME.md`.
