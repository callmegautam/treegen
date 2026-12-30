# treegen

Generate a clean, markdown-friendly folder tree of a directory and copy it to your clipboard. Then turn one back into real folders and files.

Fast. Deterministic. Cross-platform.

---

## Installation

### Linux and macOS

```bash
curl -fsSL https://gautamsuthar.in/projects/treegen/install | sh
```

### Windows (PowerShell)

```powershell
irm https://gautamsuthar.in/projects/treegen/install | iex
```

Both scripts detect your OS and architecture, download the matching release archive, verify it against `checksums.txt`, and drop a single static binary on your PATH. No Go toolchain needed.

That URL serves the shell script by default and the PowerShell one when PowerShell asks for it. To be explicit, or if you would rather read the script before running it, use `/projects/treegen/install.sh` and `/projects/treegen/install.ps1`, which are also the raw files in this repo.

The shell script honours two environment variables:

```bash
curl -fsSL https://gautamsuthar.in/projects/treegen/install -o install.sh
VERSION=v0.1.0 INSTALL_DIR=~/bin sh install.sh
```

On Windows the equivalents are `TREEGEN_VERSION` and `TREEGEN_INSTALL_DIR`.

### Homebrew

```bash
brew install callmegautam/tap/treegen
```

### Scoop

```powershell
scoop bucket add callmegautam https://github.com/callmegautam/scoop-bucket
scoop install treegen
```

### Manual download

Grab the archive for your platform from the [releases page](https://github.com/callmegautam/treegen/releases), extract it, and put the `treegen` binary anywhere on your PATH.

### Using Go

If you already have Go 1.25.5 or newer:

```bash
go install github.com/callmegautam/treegen@latest
```

---

## Usage

Generate a tree for the current directory:

```bash
treegen
```

Or for another directory:

```bash
treegen ./src
```

Limit depth:

```bash
treegen --depth 2
```

Ignore additional folders or files, by name or glob:

```bash
treegen --ignore build,dist,*.log
```

Add patterns from a file, in `.gitignore` syntax:

```bash
treegen --ignore-file .treegenignore
```

Show only some files. Directories without a match are dropped:

```bash
treegen --include '*.go,*.md'
```

Hide dotfiles and dot directories:

```bash
treegen --no-hidden
```

Change the order. `mtime` puts the newest first and `size` the largest:

```bash
treegen --sort ext
treegen --sort size --dirs-first=false
```

Show sizes and a count of what was printed:

```bash
treegen --size --summary
```

```text
project (8.5K)
├── cmd (8.1K)
│   └── root.go (8.1K)
└── go.mod (412B)

2 directories, 2 files
```

A directory's size is the total of the entries shown under it, so ignored files and anything below `--depth` are not counted. The project directory itself is included in the directory count. In `json` and `yaml`, `--size` adds `size` in bytes and `--summary` adds top level `directories` and `files`.

Draw with plain characters, for old terminals and fonts:

```bash
treegen --ascii
```

```text
project
|-- cmd
|   `-- root.go
`-- go.mod
```

Skip everything your `.gitignore` already skips:

```bash
treegen --gitignore
```

Emit machine-readable output:

```bash
treegen --format json
treegen --format yaml
```

Write to a file instead of the clipboard:

```bash
treegen --output structure.md --fence
```

Pipe just the tree somewhere:

```bash
treegen --quiet --no-clipboard | pbcopy
```

---

## Keeping a README up to date

Put a pair of markers, each on its own line, where the tree should go:

```md
<!-- treegen:start -->
<!-- treegen:end -->
```

Then fill it in:

```bash
treegen --inject README.md
```

Only the text between the markers changes, and the file keeps its line endings. Markers shown inside a code fence are ignored.

`--check` writes nothing. It prints what differs and exits non-zero when the block is stale, which makes it a CI step:

```yaml
- uses: actions/checkout@v4
- uses: actions/setup-go@v5
  with:
    go-version: stable
- run: go run github.com/callmegautam/treegen@latest --inject README.md --check --gitignore
```

Set the flags once in `.treegenrc` so your machine and CI build the block the same way. CI only has committed files, so use `--gitignore` to leave your local ones out. `--sort mtime` is rejected here because a fresh checkout changes every timestamp.

---

## Creating a tree: `treegen new`

The reverse of everything above. Give it a tree and it builds the folders and files.

```bash
treegen new structure.md
pbpaste | treegen new -
treegen new structure.md --into ./scratch --dry-run
```

Paste a structure from a blog post, a README, or a chat with an LLM, and get the skeleton on disk. It reads the same output treegen prints, and also plain ASCII trees using `|--` and `` `-- ``.

What becomes a directory:

- anything ending in `/`
- anything with children under it

Everything else becomes an empty file. Code fences, trailing `# comments`, `--size` annotations, and ` -> symlink` targets are stripped, so you can paste a block straight out of a document.

Existing files are never touched unless you pass `--force`, and `--dry-run` shows the plan without writing anything.

| Flag | Description |
| --- | --- |
| `-C, --into` | Directory to build the tree in (default `.`) |
| `--dry-run` | Print what would be created, touch nothing |
| `--force` | Overwrite files that already exist |

---

## Config file: `treegen init`

Stop retyping the same flags in the same repo.

```bash
treegen init
```

That writes a commented `.treegenrc`:

```yaml
depth: 0
ignore:
  - dist
  - build
  - "*.log"
gitignore: true
format: text
fence: false
clipboard: true
```

Every flag below except `--quiet`, `--output`, `--config` and `--no-config` can also be set in the file, using the same name (`--no-clipboard` is `clipboard: false`, `--no-hidden` is `hidden: false`). `include` takes a list. Paths in `ignore-file` and `inject` are relative to the config file.

treegen searches upward from the target directory for `.treegenrc`, `.treegenrc.yaml`, `.treegenrc.yml`, `treegen.yaml` or `treegen.yml`, and uses the closest one.

**Flags always win over the file.** The one exception is `ignore`, where the file's list and the flag's list are combined, since both are additions to the built-in defaults. Use `--config <path>` to point at a specific file, or `--no-config` to skip the search entirely.

---

## Flags

| Flag               | Description                                              |
| ------------------ | -------------------------------------------------------- |
| `--depth`          | Limit recursion depth (0 = unlimited)                    |
| `--ignore`         | Comma-separated names or globs to ignore, added to the defaults |
| `--gitignore`      | Also skip anything the repository's `.gitignore` files skip |
| `--ignore-file`    | Read more ignore patterns, in `.gitignore` syntax, from a file |
| `--include`        | Show only files matching these names or globs            |
| `--hidden`, `--no-hidden` | Show (default) or hide dotfiles and dot directories |
| `--sort`           | Order by `name` (default), `ext`, `mtime` or `size`      |
| `--dirs-first`     | List directories before files (default `true`)           |
| `--size`           | Show file sizes and directory totals                     |
| `--summary`        | Add a count of directories and files                     |
| `--ascii`          | Draw the tree with plain ASCII characters                |
| `--inject`         | Replace the tree between the markers in a file           |
| `--check`          | With `--inject`, write nothing and fail if stale         |
| `-f, --format`     | Output format: `text`, `json` or `yaml`                  |
| `-o, --output`     | Write the tree to a file instead of the clipboard        |
| `--fence`          | Wrap text output in a markdown code fence                |
| `--no-clipboard`   | Print the tree without copying it                        |
| `-q, --quiet`      | Print only the tree, no status lines                     |
| `--config`         | Use a specific config file                               |
| `--no-config`      | Ignore any config file                                   |
| `-v, --version`    | Print the version                                        |

---

## Default Ignored

The following are ignored automatically:

- `.git`
- `node_modules`
- `.DS_Store`
- `.idea`
- `.vscode`

`--ignore` extends this list rather than replacing it. Patterns are matched against each entry's name at every level, and support the usual glob syntax (`*.log`, `tmp?`).

Filters apply in this order: the default ignores, `--gitignore`, `--ignore-file`, `--ignore`, then `--include` on whatever is left. A `!pattern` in the ignore file can bring back something `--gitignore` skipped, but not something skipped by the defaults or `--ignore`.

`--gitignore` is separate and additive. It reads the `.gitignore` in the target directory and in every subdirectory it walks, and applies real git semantics: negation with `!`, directory-only patterns with a trailing `/`, anchoring with a leading `/`, `**`, and last-match-wins. The implementation is differential-tested against `git check-ignore`.

---

## Example Output

Run inside this repository:

```console
$ treegen --ignore '*_test.go'
treegen
├── .github
│   ├── ISSUE_TEMPLATE
│   │   ├── bug_report.yml
│   │   ├── config.yml
│   │   └── feature_request.yml
│   └── PULL_REQUEST_TEMPLATE.md
├── cmd
│   ├── init.go
│   ├── inject.go
│   ├── new.go
│   ├── root.go
│   └── settings.go
├── internal
│   ├── clipboard
│   │   └── clipboard.go
│   ├── config
│   │   └── config.go
│   ├── gitignore
│   │   └── gitignore.go
│   ├── inject
│   │   └── inject.go
│   ├── scaffold
│   │   └── scaffold.go
│   └── tree
│       ├── format.go
│       ├── generator.go
│       ├── ignore.go
│       ├── render.go
│       └── sort.go
├── .gitignore
├── CHANGELOG.md
├── CODE_OF_CONDUCT.md
├── CONTRIBUTING.md
├── go.mod
├── go.sum
├── install.ps1
├── install.sh
├── LICENSE
├── main.go
├── packaging.sh
├── README.md
├── release.sh
└── SECURITY.md
Copied to clipboard.
Generated in 3ms
```

By default directories are listed before files, and entries are sorted case-insensitively, so the same directory always produces the same tree. That determinism is what makes `treegen | treegen new` round-trip exactly.

With `--format json` the same walk comes out as structured data:

```json
{
  "name": "treegen",
  "type": "directory",
  "children": [
    { "name": "main.go", "type": "file" }
  ]
}
```

Nodes carry `type` (`directory`, `file` or `symlink`), a `target` for symlinks, and an `error` when a directory could not be read.

---

## Behaviour notes

- Symlinks are listed with their target (`link -> ../real`) and are never followed, so symlink loops terminate.
- A directory that cannot be read is marked `[unreadable]` in the tree and reported on stderr; the rest of the walk continues.
- If no clipboard is available (headless, ssh, CI), treegen prints a warning on stderr and still exits 0. Use `--no-clipboard` to skip the copy entirely.
- The binary is fully static with no runtime dependencies. The clipboard is the one exception on Linux, where it shells out to `xclip`, `xsel`, or `wl-copy`. Windows uses the native clipboard API and macOS uses `pbcopy`, both built in.

---

## Development

```bash
go build ./...
go test -race ./...
```

Releases are cut from a working copy, there is no CI:

```bash
./release.sh v0.1.0
./release.sh v0.1.0 --publish
```

The first form cross-compiles all six targets into `dist/` and writes `checksums.txt`. It also writes the Homebrew formula and Scoop manifest into `dist/packaging/`. The second creates the GitHub release with `gh`, uploads the archives, and pushes those two files to `callmegautam/homebrew-tap` and `callmegautam/scoop-bucket`. The archive names are what the install scripts download, so they have to stay in step.

---

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
for how to get set up and what to run before you open one, and
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for the ground rules.

Found a security issue? Please report it privately, see [SECURITY.md](SECURITY.md).

Release history lives in [CHANGELOG.md](CHANGELOG.md).

---

## Community

Questions, ideas, or just want to see what else I'm building? Come by [The Basement](https://discord.gg/DTPcwVNN79), my Discord server for devs.

## License

MIT, see [LICENSE](LICENSE).
