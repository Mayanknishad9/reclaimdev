<div align="center">

# reclaimdev

**Find and free the disk space your developer tools use: package caches, old build folders, local AI models and WSL/Docker disks.**

A single binary for Windows, macOS and Linux. Scanning is read-only. Cleaning removes only what you name, after you confirm.

[![CI](https://img.shields.io/github/actions/workflow/status/Mayanknishad9/reclaimdev/ci.yml?branch=master&label=CI)](https://github.com/Mayanknishad9/reclaimdev/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Mayanknishad9/reclaimdev)](https://github.com/Mayanknishad9/reclaimdev/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/Mayanknishad9/reclaimdev)](go.mod)
[![License](https://img.shields.io/github/license/Mayanknishad9/reclaimdev)](LICENSE)
[![Platforms](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue)](#install)

</div>

## Why

WSL 2 and Docker Desktop store their Linux filesystem in a `.vhdx` file. The file grows as you write data and does not shrink when you delete it. The request to fix this, [microsoft/WSL#4699](https://github.com/microsoft/WSL/issues/4699), has over 1,200 upvotes and is still open. The Docker Desktop equivalent, [docker/for-win#244](https://github.com/docker/for-win/issues/244), has over 220. On top of that, npm, pnpm, Yarn, pip, uv, Go, Cargo, Gradle, Maven and NuGet each keep a cache in a different hidden folder, local models sit in Hugging Face, Ollama and LM Studio folders, and every project you ever cloned may still hold a `node_modules` or `.venv`.

reclaimdev lists all of it in one scan and frees the parts you choose, using each tool's own clean command where one exists.

## Demo

<!-- demo.gif: record with vhs, see docs -->

```text
$ reclaimdev scan

WSL / Docker disks  11.9 GB
  Ubuntu    11.9 GB   ~\AppData\Local\wsl\{8166748c-...}\ext4.vhdx
  Files deleted inside a distro stay allocated in its .vhdx. Compaction usually recovers the space deleted inside the distro:
  reclaimdev compact --distro NAME   (or --docker)

Caches  23.1 GB
  uv               5.8 GB   ~\AppData\Local\uv\cache
  npm              5.4 GB   ~\AppData\Local\npm-cache
  go-mod           5.0 GB   ~\go\pkg\mod
  go-build         4.8 GB   ~\AppData\Local\go-build
  gradle-cache     1.2 GB   ~\.gradle\caches
  maven          544.0 MB   ~\.m2\repository
  pnpm           420.0 MB   ~\AppData\Local\pnpm\store
  pip             27.2 MB   ~\AppData\Local\pip\Cache

Models (not counted as reclaimable)  604.5 MB
  huggingface   604.5 MB   ~\.cache\huggingface\hub

Reclaimable: 23.1 GB  (caches 23.1 GB + projects 0 B + duplicate models 0 B)
Free it with: reclaimdev clean all-caches node_modules ...   (shows the list and asks first)
```

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Commands and flags](#commands-and-flags)
- [What it finds](#what-it-finds)
- [Safety](#safety)
- [Compacting WSL and Docker disks](#compacting-wsl-and-docker-disks)
- [Limits and FAQ](#limits-and-faq)
- [Contributing](#contributing)
- [License](#license)

## Install

| Method | Platforms | Command |
|---|---|---|
| Scoop | Windows | `scoop bucket add mayank https://github.com/Mayanknishad9/scoop-bucket`<br>`scoop install reclaimdev` |
| Homebrew | macOS, Linux | `brew install Mayanknishad9/tap/reclaimdev` |
| Go | all | `go install github.com/Mayanknishad9/reclaimdev@latest` |
| Binary | all | Download from [Releases](https://github.com/Mayanknishad9/reclaimdev/releases/latest) |

`go install` needs Go 1.25 or later and puts the binary in `$(go env GOPATH)/bin`. A binary built this way reports its version as `dev`.

### Prebuilt binaries

Each release has a standalone executable for `windows`, `darwin` (macOS) and `linux` on `amd64` and `arm64`, plus a `checksums.txt` file with SHA-256 hashes. Files are named `reclaimdev_<version>_<os>_<arch>`, with `.exe` on Windows. There is nothing to unpack.

Windows (PowerShell):

```powershell
$v = "v0.1.2"; $f = "reclaimdev_${v}_windows_amd64.exe"
Invoke-WebRequest "https://github.com/Mayanknishad9/reclaimdev/releases/download/$v/$f" -OutFile $f
Invoke-WebRequest "https://github.com/Mayanknishad9/reclaimdev/releases/download/$v/checksums.txt" -OutFile checksums.txt

# Prints True if the file matches the published hash
$want = ((Select-String -Path checksums.txt -SimpleMatch $f).Line -split '\s+')[0]
(Get-FileHash $f -Algorithm SHA256).Hash.ToLower() -eq $want

Rename-Item $f reclaimdev.exe   # then move it to a folder on your PATH
```

Linux and macOS:

```sh
v=v0.1.2; f=reclaimdev_${v}_linux_amd64   # or linux_arm64, darwin_arm64, darwin_amd64
curl -LO "https://github.com/Mayanknishad9/reclaimdev/releases/download/$v/$f"
curl -LO "https://github.com/Mayanknishad9/reclaimdev/releases/download/$v/checksums.txt"

sha256sum --ignore-missing -c checksums.txt   # Linux, prints "<file>: OK"
grep "$f" checksums.txt | shasum -a 256 -c    # macOS

chmod +x "$f" && sudo mv "$f" /usr/local/bin/reclaimdev
```

The binaries are not code-signed. If macOS blocks a file you downloaded with a browser, run `xattr -d com.apple.quarantine <file>`.

## Quick start

```sh
reclaimdev scan                         # read-only report of everything it finds
reclaimdev clean all-caches --dry-run   # list what would be removed and how, change nothing
reclaimdev compact --distro Ubuntu      # Windows, elevated terminal: shrink a WSL disk
```

Drop `--dry-run` to clean for real. reclaimdev prints the list again and asks you to type `yes` first.

## Commands and flags

```text
reclaimdev [scan] [--json] [--root DIR]... [--older-than 30d]
reclaimdev clean TARGET... [--yes] [--dry-run] [--permanent] [--root DIR]... [--older-than 30d]
reclaimdev compact (--distro NAME | --docker) [--yes] [--dry-run]
reclaimdev version
reclaimdev help
```

| Command | Flag | Description |
|---|---|---|
| `scan` | | Report WSL/Docker disks, caches, models, old project folders and duplicate model files. Read-only. This is the default command, so `reclaimdev` alone runs a scan. |
| | `--json` | Print a JSON array instead of the table. Each item has `group`, `kind` (`vhd`, `cache`, `model`, `project` or `dupe`), `path` and `size` in bytes, plus `name` and `duplicates` where they apply. |
| | `--root DIR` | Folder to search for project folders. Repeat the flag for more than one. Replaces the default roots (see [Project folders](#project-folders)). |
| | `--older-than AGE` | Only report project folders whose project has not changed for this long. Accepts days (`30d`) or a Go duration (`12h`, `90m`). Default `30d`. |
| `clean TARGET...` | | Remove the named targets. Prints every folder, its size and the removal method, then asks for confirmation. Flags may come before or after the targets. |
| | `--dry-run` | Print the list and stop. |
| | `--yes` | Skip the confirmation prompt. |
| | `--permanent` | Delete instead of moving to the Recycle Bin. Only matters on Windows, since macOS and Linux always delete. |
| | `--root DIR`, `--older-than AGE` | Same as for `scan`. Only affect project targets. |
| `compact` | | Windows only. Shrink a WSL distro's or Docker Desktop's `.vhdx`. Needs an elevated terminal. |
| | `--distro NAME` | Distro to compact, as shown by `wsl -l`. Case-insensitive. |
| | `--docker` | Compact Docker Desktop's disk. Can be combined with `--distro`. |
| | `--dry-run` | Print the steps and stop. Does not need admin rights. |
| | `--yes` | Skip the confirmation prompt. |
| `version` | | Print the version. |
| `help` | | Print usage and the list of targets. |

Flags accept one or two dashes, so `-json` and `--json` are the same. `scan --help`, `clean --help` and `compact --help` print the flags for that command. The exit status is `0` on success, `1` on an error or a cancelled prompt, and `2` for an unknown command or flag.

**Targets for `clean`:** `npm`, `pnpm`, `yarn`, `pip`, `uv`, `go-build`, `go-mod`, `cargo`, `gradle-cache`, `maven`, `nuget`, `huggingface`, `ollama`, `lmstudio`, `node_modules`, `venv`, `cargo-target`, `gradle`, and two aliases:

- `all-caches`: every cache target. Model targets are not included.
- `all-projects`: `node_modules`, `venv`, `cargo-target` and `gradle`.

## What it finds

`~` is your home folder (`%USERPROFILE%` on Windows) and `%LOCALAPPDATA%` is `~\AppData\Local`. An environment variable, when set, replaces the default path. Folders that do not exist are skipped.

### Caches

| Target | Windows | macOS | Linux | Override | `clean` runs |
|---|---|---|---|---|---|
| `npm` | `%LOCALAPPDATA%\npm-cache` | `~/.npm` | `~/.npm` | `npm_config_cache` | `npm cache clean --force` |
| `pnpm` | `%LOCALAPPDATA%\pnpm\store` | `~/Library/pnpm/store` | `~/.local/share/pnpm/store` | `XDG_DATA_HOME` (Linux) | `pnpm store prune` |
| `yarn` | `%LOCALAPPDATA%\Yarn\Cache` | `~/Library/Caches/Yarn` | `~/.cache/yarn` | `YARN_CACHE_FOLDER` | `yarn cache clean` |
| `pip` | `%LOCALAPPDATA%\pip\Cache` | `~/Library/Caches/pip` | `~/.cache/pip` | `PIP_CACHE_DIR` | `pip cache purge` |
| `uv` | `%LOCALAPPDATA%\uv\cache` | `~/.cache/uv` | `~/.cache/uv` | `UV_CACHE_DIR`, `XDG_CACHE_HOME` (macOS, Linux) | `uv cache clean` |
| `go-build` | `go env GOCACHE` | `go env GOCACHE` | `go env GOCACHE` | `GOCACHE` | `go clean -cache` |
| `go-mod` | `go env GOMODCACHE` | `go env GOMODCACHE` | `go env GOMODCACHE` | `GOMODCACHE`, `GOPATH` | `go clean -modcache` |
| `cargo` | `registry`, `git\db` and `git\checkouts` in `~\.cargo` | `registry`, `git/db` and `git/checkouts` in `~/.cargo` | `registry`, `git/db` and `git/checkouts` in `~/.cargo` | `CARGO_HOME` | removes the folders |
| `gradle-cache` | `~\.gradle\caches` | `~/.gradle/caches` | `~/.gradle/caches` | `GRADLE_USER_HOME` | removes the folder |
| `maven` | `~\.m2\repository` | `~/.m2/repository` | `~/.m2/repository` | none | removes the folder |
| `nuget` | `~\.nuget\packages` | `~/.nuget/packages` | `~/.nuget/packages` | `NUGET_PACKAGES` | `dotnet nuget locals global-packages --clear` |

On Linux, `~/.cache` means `$XDG_CACHE_HOME` when that is set. If `go` is not installed, `go-build` falls back to the `go-build` folder in your user cache directory and `go-mod` to `~/go/pkg/mod`.

### Models

Model targets are reported but not counted as reclaimable. They are never part of `all-caches` and are removed only when you name them.

| Target | Default location | Override | `clean` runs |
|---|---|---|---|
| `huggingface` | `~/.cache/huggingface/hub` | `HF_HUB_CACHE`, `HF_HOME` (uses `$HF_HOME/hub`), `XDG_CACHE_HOME` | removes the folder |
| `ollama` | `~/.ollama/models`, plus `/usr/share/ollama/.ollama/models` for the Linux service install | `OLLAMA_MODELS` | removes the folder |
| `lmstudio` | `~/.lmstudio/models`, `~/.cache/lm-studio/models` | none | removes the folder |

`scan` also looks for identical model files larger than 500 MB across these folders. Files are compared by size, then by a hash of the first and last 1 MB, then by a full SHA-256. Hard links count once. Duplicates are reported only: reclaimdev never picks a copy to delete.

### Project folders

| Target | Matches |
|---|---|
| `node_modules` | a `node_modules` folder next to a `package.json` |
| `venv` | a `.venv` or `venv` folder that contains `pyvenv.cfg` |
| `cargo-target` | a `target` folder next to a `Cargo.toml` |
| `gradle` | a `build` or `.gradle` folder next to `build.gradle`, `build.gradle.kts`, `settings.gradle` or `settings.gradle.kts` |

Project folders are always removed directly, not through a tool command.

Search roots default to whichever of these exist: `~/source`, `~/code`, `~/projects`, `~/dev`, `~/Documents/GitHub`, `~/oss`. Pass `--root` to search somewhere else. The walk does not enter hidden folders, `node_modules` or the per-user app data folders (`AppData\Local` and `AppData\Roaming` on Windows, `~/Library/Caches` and `~/Library/Application Support` on macOS), and does not descend into a folder it has already matched.

A match is reported only if its project has not changed for `--older-than` (default 30 days). The project's age is the newest modification time among the entries directly inside the project folder, ignoring `node_modules`, `.venv`, `venv`, `target`, `build`, `.gradle` and `.git`. If nothing else is there, the project folder's own time is used.

### How folders are removed

When a target has a clean command (see the tables above) and that tool is on your `PATH`, reclaimdev runs the command instead of deleting files, so the tool keeps its cache consistent. The command runs from your home folder and, except for `pnpm`, is pointed at the folder in the list, even if the tool's config file names another one. Otherwise it removes the folder:

- **Windows:** moves it to the Recycle Bin. This does not free space until you empty the bin. Pass `--permanent` to delete directly. If a folder is too big for the bin, Windows warns before deleting it permanently.
- **macOS and Linux:** deletes it permanently.

`clean --dry-run` shows which method applies to each folder on your machine.

## Safety

- `scan` and every `--dry-run` only read. They never change, move or delete anything.
- `clean` acts only on folders that match the rules above for the targets you name. It does not accept arbitrary paths.
- Before it changes anything, `clean` prints each folder with its size and removal method and asks you to type `yes`. For a permanent delete you type the total size shown instead, for example `23.1 GB`. `--yes` skips the prompt.
- On Windows, removed folders go to the Recycle Bin unless you pass `--permanent`.
- Symbolic links and junctions are never followed, while sizing or while deleting. A target folder that is itself a link or junction is refused. A cache folder that is a link, for example a cache moved to another drive, is skipped.
- A filesystem root, your home folder, `Desktop`, `Documents`, `Downloads`, the default search roots, your user cache and config folders, and any parent of these are refused, even if an environment variable points there.
- A cache location that is not an absolute path is skipped.
- Models are never removed unless you name them, and duplicate model files are never removed.

## Compacting WSL and Docker disks

`scan` lists the `.vhdx` of every registered WSL distro (from `HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss`) and Docker Desktop's disk at `%LOCALAPPDATA%\Docker\wsl\disk\docker_data.vhdx` or `%LOCALAPPDATA%\Docker\wsl\data\ext4.vhdx`.

`compact` shrinks the disk file so space you freed inside the distro goes back to Windows. It runs:

1. `wsl --shutdown`, which stops every distro and Docker Desktop's engine.
2. `Optimize-VHD -Path <disk> -Mode Full` if the Hyper-V PowerShell module is installed. Otherwise a `diskpart` script with `select vdisk file="<disk>"`, `attach vdisk readonly`, `compact vdisk` and `detach vdisk`.
3. Prints each disk's size before and after.

It needs a terminal started with **Run as administrator**. It asks you to type `yes` after you save your work in WSL and quit Docker Desktop. Run `reclaimdev compact --distro NAME --dry-run` first to see the exact commands for your disk.

WSL 3.0 and later can compact a stopped distro without reclaimdev or an extra module:

```powershell
wsl --shutdown
wsl --manage <distro> --compact
```

You may see advice to run `wsl --manage <distro> --set-sparse true` so the disk shrinks by itself. WSL has kept that option behind an `--allow-unsafe` flag [since 2.5.6](https://github.com/microsoft/WSL/releases/tag/2.5.6), so reclaimdev does not recommend it.

On macOS and Linux, `compact` prints that it does not apply and exits.

Compaction is the newest part of reclaimdev. If it fails, or frees less than you expected, please [open an issue](https://github.com/Mayanknishad9/reclaimdev/issues/new/choose) with your Windows version, the output of `wsl --version` and the output of the command.

## Limits and FAQ

**Why does a cleaned folder still take space on Windows?**
It went to the Recycle Bin. Empty the bin, or clean again with `--permanent`.

**Why did `pnpm` free less than the size shown?**
`pnpm store prune` removes only packages that no project references, so links in existing projects stay valid.

**Why does the WSL disk size not match `df` inside the distro?**
reclaimdev cannot see free space inside a `.vhdx` without mounting it, so it reports the file size. Compaction usually recovers whatever you deleted inside the distro.

**Why are sizes larger than the size on disk that Explorer or `du` show?**
reclaimdev adds up file sizes, not allocated space, so compressed and sparse files may use less than reported. Sizes use 1024-based units, as Windows Explorer does.

**Why is a cache missing from the scan?**
The folder does not exist, is a symbolic link or junction, or is configured somewhere reclaimdev does not read. It reads environment variables, not tool config files such as `.npmrc` or `pip.conf`. Go is the exception: reclaimdev asks `go env`.

**Why was a project I have not touched in months not reported?**
It is not under a search root (use `--root`), it sits inside a hidden folder, or an entry directly inside the project changed recently. Only the modification times of top-level entries are checked. Adding, removing or editing a file at the top level counts as a change, while an edit deep inside `src/` may not.

**diskpart stopped half way. What now?**
The disk can stay attached read-only. Reboot, or run `diskpart` and enter `select vdisk file="<disk>"` followed by `detach vdisk`.

**Does it send any data anywhere?**
No. reclaimdev makes no network requests.

## Contributing

Bug reports, new targets and fixes are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to build, test and add a target. To report a security problem, follow [SECURITY.md](SECURITY.md) instead of opening a public issue.

## License

[MIT](LICENSE)
