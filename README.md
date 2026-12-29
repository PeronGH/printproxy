# printproxy

Prints the system proxy settings as POSIX-shell `export` lines on Windows,
macOS and Linux, so tools like `curl`, `git`, and `wget` honor them. Originally
built for [busybox-w32](https://frippery.org/busybox/) ash.

## Usage

POSIX shells (bash, ash, zsh, …):

```sh
eval "$(printproxy)"      # or printproxy.exe on Windows
```

PowerShell:

```powershell
printproxy.exe -shell pwsh | Invoke-Expression
```

When no proxy is enabled, the program prints `unset` / `Remove-Item` lines
instead, so the same command clears the variables.

## Example

```console
$ printproxy
export http_proxy='http://127.0.0.1:2080'
export https_proxy='http://127.0.0.1:2080'
export ftp_proxy='http://127.0.0.1:2080'
export no_proxy='localhost,127.0.0.1,::1'
```

Settings are read from:

- **Windows**: `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
- **macOS**: `SCDynamicStoreCopyProxies` (SystemConfiguration framework)
- **Linux**: `org.gnome.system.proxy` through `gsettings` (GNOME and desktops that share its settings)

## Install

Use `brew install PeronGH/tap/printproxy`, [winget](https://github.com/PeronGH/homebrew-tap#readme) or
`go install github.com/PeronGH/printproxy@latest`, or download a binary from
[Releases](../../releases/latest).

## Build

```sh
# Windows and Linux (any host)
GOOS=windows GOARCH=amd64 go build .

# macOS (requires cgo + Xcode CLT)
GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build .
```
