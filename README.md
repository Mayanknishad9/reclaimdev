# reclaimdev

Find the 50–200 GB your dev tools quietly ate, and get it back. Windows first, works on macOS and Linux too.

```
$ reclaimdev scan --root ~\Desktop --root ~\Downloads

WSL / Docker disks  11.9 GB
  Ubuntu    11.9 GB   ~\AppData\Local\wsl\{8166748c-...}\ext4.vhdx
  Files deleted inside a distro stay allocated in its .vhdx. Compaction usually recovers the space deleted inside the distro:
  reclaimdev compact --distro NAME   (or --docker)

Caches  23.0 GB
  uv               5.8 GB   ~\AppData\Local\uv\cache
  npm              5.4 GB   ~\AppData\Local\npm-cache
  go-mod           5.0 GB   ~\go\pkg\mod
  go-build         4.7 GB   ~\AppData\Local\go-build
  gradle-cache     1.2 GB   ~\.gradle\caches
  maven          544.0 MB   ~\.m2\repository
  pnpm           420.0 MB   ~\AppData\Local\pnpm\store
  pip             27.2 MB   ~\AppData\Local\pip\Cache

Models (not counted as reclaimable)  604.5 MB
  huggingface   604.5 MB   ~\.cache\huggingface\hub

Project folders untouched for 30d+  1.0 GB
  node_modules     1.0 GB   3 folders, biggest:
                 822.5 MB     ~\Downloads\shop-app\node_modules
                 150.9 MB     ~\Desktop\react-demo\node_modules

Reclaimable: 24.0 GB  (caches 23.0 GB + projects 1.0 GB + duplicate models 0 B)
```

## Why

- WSL 2 and Docker Desktop keep their Linux filesystem in an `ext4.vhdx` file. It grows when you write data and never shrinks when you delete it. [microsoft/WSL#4699](https://github.com/microsoft/WSL/issues/4699) ("WSL 2 should automatically release disk space back to the host OS") has 1,200 👍 and is still open. [docker/for-win#244](https://github.com/docker/for-win/issues/244) has 221 👍.
- Package and build caches (npm, pnpm, yarn, pip, uv, Go, cargo, Gradle, Maven, NuGet) and local AI models (Hugging Face, Ollama, LM Studio) sit in a dozen hidden folders. Old `node_modules` and `.venv` folders pile up in every project you ever cloned.

reclaimdev shows all of it in one read-only scan, then cleans only what you name.

## Install

```
go install github.com/Mayanknishad9/reclaimdev@latest
```

Or grab a binary for Windows, macOS or Linux (amd64/arm64) from [Releases](https://github.com/Mayanknishad9/reclaimdev/releases).

## Use

```
reclaimdev                              # same as: reclaimdev scan
reclaimdev scan --json                  # machine-readable
reclaimdev scan --root D:\work --older-than 14d

reclaimdev clean npm uv node_modules    # lists what goes, asks first
reclaimdev clean all-caches --dry-run   # show only
reclaimdev clean all-projects --yes     # no prompt

reclaimdev compact --distro Ubuntu      # shrink a WSL disk (admin)
reclaimdev compact --docker             # shrink Docker Desktop's disk (admin)
```

## What it looks at

| Target | Where | `clean` does |
|---|---|---|
| `npm` | `npm_config_cache`, else `%LOCALAPPDATA%\npm-cache` / `~/.npm` | `npm cache clean --force` |
| `pnpm` | `%LOCALAPPDATA%\pnpm\store`, `~/Library/pnpm/store`, `~/.local/share/pnpm/store` | `pnpm store prune` |
| `yarn` | `YARN_CACHE_FOLDER`, else the Yarn cache folder | `yarn cache clean` |
| `pip` | `PIP_CACHE_DIR`, else the pip cache folder | `pip cache purge` |
| `uv` | `UV_CACHE_DIR`, else the uv cache folder | `uv cache clean` |
| `go-build` | `GOCACHE` / `go env GOCACHE` | `go clean -cache` |
| `go-mod` | `GOMODCACHE` / `go env GOMODCACHE` | `go clean -modcache` |
| `cargo` | `CARGO_HOME` (`~/.cargo`) `registry` and `git` | remove folder |
| `gradle-cache` | `GRADLE_USER_HOME` (`~/.gradle`) `caches` | remove folder |
| `maven` | `~/.m2/repository` | remove folder |
| `nuget` | `NUGET_PACKAGES`, else `~/.nuget/packages` | `dotnet nuget locals global-packages --clear` |
| `huggingface` | `HF_HUB_CACHE`, else `HF_HOME/hub`, else `~/.cache/huggingface/hub` | remove folder |
| `ollama` | `OLLAMA_MODELS`, else `~/.ollama/models` | remove folder |
| `lmstudio` | `~/.lmstudio/models`, `~/.cache/lm-studio/models` | remove folder |
| `node_modules` | in projects under `--root` | remove folder |
| `venv` | `.venv` / `venv` with a `pyvenv.cfg` | remove folder |
| `cargo-target` | `target` next to a `Cargo.toml` | remove folder |
| `gradle` | `build` / `.gradle` next to a Gradle build file | remove folder |

- `all-caches` means every cache row above except models. Models are only removed when you name them.
- `all-projects` means `node_modules`, `venv`, `cargo-target` and `gradle`.
- The tool's own command is used when the tool is installed, otherwise the folder is removed.
- Project folders are searched under `~/source`, `~/code`, `~/projects`, `~/dev`, `~/Documents/GitHub` and `~/oss` (or every `--root` you pass). A project is skipped if any of its top-level files changed in the last 30 days (`--older-than`).
- Duplicate model files (over 500 MB) across Ollama, LM Studio and Hugging Face are found by size, then a hash of the first and last 1 MB, then a full SHA-256. They are reported only; pick which copy to delete yourself.
- WSL disks come from `HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss\*\BasePath`. Docker Desktop disks from `%LOCALAPPDATA%\Docker\wsl\disk\docker_data.vhdx` and `%LOCALAPPDATA%\Docker\wsl\data\ext4.vhdx`.

## compact

`compact` runs the documented steps, and only after you type `yes` in an elevated terminal:

1. `wsl --shutdown` (stops every distro and Docker Desktop's engine)
2. `Optimize-VHD -Path <disk> -Mode Full` if the Hyper-V PowerShell module is installed, otherwise a `diskpart` script: `select vdisk file=...`, `attach vdisk readonly`, `compact vdisk`, `detach vdisk`
3. Prints the size before and after

Use `--dry-run` to only print the steps. To make a distro give space back by itself (WSL 2.0+): `wsl --manage <distro> --set-sparse true`.

On macOS and Linux `compact` says it is not applicable; `scan` and `clean` work for caches and projects.

## Safety

- `scan` never changes anything.
- `clean` only touches folders matched by the rules above. It prints every folder with its size and how it will be removed, then asks.
- On Windows, removed folders go to the Recycle Bin. That does not free space until you empty it, so use `--permanent` when you mean it. On macOS and Linux deletion is permanent. Permanent deletion asks you to type the total size shown (or pass `--yes`).
- Symlinks and junctions are never followed, while sizing or deleting. A target that is itself a link is refused.
- A folder that is a filesystem root, your home folder or a parent of it is refused, even if an env var points there.

## Limits

- It cannot see free space inside a `.vhdx` without mounting it. It reports the file size; compaction usually recovers whatever you deleted inside the distro.
- Sizes are file sizes, not size on disk, so compressed or sparse files may read larger than they use.
- Cache folders that are themselves symlinks (for example moved to another drive) are skipped.
- `pnpm store prune` only removes packages no project uses, so it may free less than the size shown.
- If `diskpart` fails half way, the disk can stay attached read-only; reboot or run `detach vdisk`.

## License

MIT
