# Installation Guide

This guide covers the prebuilt ScaryNet Evidence Manager (SEM) v1.0.0 release for supported platforms.

## Supported release binaries

| OS | Architecture | Archive |
| --- | --- | --- |
| Windows | x86-64 / amd64 | `sem_v1.0.0_windows_amd64.zip` |
| Linux | x86-64 / amd64 | `sem_v1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 | `sem_v1.0.0_linux_arm64.tar.gz` |

These are the official prebuilt targets for v1.0.0. Other operating systems and architectures are not covered by the release acceptance matrix.

## 1. Download the release

Open the [SEM v1.0.0 release page](https://github.com/01xRezasec/scarynet-evidence-manager/releases/tag/v1.0.0).

Download:
- the archive for your operating system and architecture;
- the `SHA256SUMS` checksum manifest.

Keep the checksum manifest alongside the downloaded archives while verifying them.

## 2. Verify the archive

A checksum confirms that the archive bytes match the digest listed in the manifest. It does not prove publisher identity if both the archive and checksum manifest were obtained through the same compromised channel. For stronger assurance, compare the manifest with a separately trusted copy.

### Linux

From the directory containing the archive and `SHA256SUMS`:

```sh
sha256sum -c SHA256SUMS
```

The command checks each filename recorded in the manifest. Keep the filenames unchanged or run the check from the directory expected by the manifest.

### Windows PowerShell

Calculate the digest:

```powershell
Get-FileHash .\sem_v1.0.0_windows_amd64.zip -Algorithm SHA256
```

Compare the `Hash` value with the Windows archive entry in `SHA256SUMS`. PowerShell's `Get-FileHash` calculates the digest; it does not automatically parse the manifest.

## 3. Install on Linux

For AMD64:

```sh
tar -xzf sem_v1.0.0_linux_amd64.tar.gz
chmod 0755 ./sem
./sem version
```

For ARM64, use the ARM64 archive name:

```sh
tar -xzf sem_v1.0.0_linux_arm64.tar.gz
chmod 0755 ./sem
./sem version
```

If you want the binary available system-wide, install it into a directory on your `PATH`:

```sh
sudo install -m 0755 ./sem /usr/local/bin/sem
sem version
```

The `install` command copies the executable and sets its mode. Use a system-wide location only if you administer the machine and intend all relevant users to be able to execute the tool.

## 4. Install on Windows

Extract the ZIP archive:

```powershell
Expand-Archive .\sem_v1.0.0_windows_amd64.zip -DestinationPath .\sem
.\sem\sem.exe version
```

To run SEM from any PowerShell directory, place `sem.exe` in a directory included in your user or system `PATH`, or invoke it using its full path. Review the security and access controls of the directory where you place the executable.

## 5. Initialize a workspace

After installation, initialize the local workspace:

Linux:

```sh
sem init
```

Windows:

```powershell
.\sem.exe init
```

To use a custom workspace path, set `SCARYNET_HOME` before initialization and before subsequent SEM commands.

Linux:

```sh
export SCARYNET_HOME="$HOME/sem-workspace"
sem init
```

Windows PowerShell:

```powershell
$env:SCARYNET_HOME = "$HOME\sem-workspace"
.\sem.exe init
```

Keep the workspace in a user-private location. On Windows, review the inherited ACLs of the workspace parent directory; SEM does not rewrite Windows ACLs.

## 6. Build from source

Requirements:
- Go 1.26 or newer;
- Git.

```sh
git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
cd scarynet-evidence-manager
go mod tidy
go test ./...
go build -trimpath -o sem .
```

The repository's default branch may not be the development branch. To build the feature branch explicitly:

```sh
git switch feat/evidence-manager-v1-foundation
```

On Windows:

```powershell
go build -trimpath -o sem.exe .
.\sem.exe version
```

Run the test suite before using a locally built binary.

## 7. Troubleshooting

### `sem` or `sem.exe` is not recognized

- Confirm the archive was extracted successfully.
- Run the binary from its directory using `./sem` or ` .\sem.exe`.
- If using `PATH`, open a new terminal after changing the environment variable.
- Confirm you downloaded the archive matching the machine architecture.

### Workspace initialization fails

- Confirm the selected directory and its parent are writable by the current account.
- On POSIX systems, SEM rejects unsafe permissions on existing managed directories rather than silently changing them.
- On Windows, review inherited ACLs on the workspace parent.
- Avoid symlink paths and shared/synchronized folders.

### A newer workspace schema is reported

Do not try to downgrade or edit the database manually. Use a SEM version that supports the workspace schema and preserve a backup before upgrading.

### Linux reports an execution or permission error

Confirm the binary is executable with `chmod 0755 ./sem`, and verify that the archive matches the CPU architecture.

## Related documentation

- [User Guide](USER_GUIDE.md)
- [Command Reference](COMMAND_REFERENCE.md)
- [Operations and Backup](OPERATIONS.md)
- [Release process](RELEASING.md)
