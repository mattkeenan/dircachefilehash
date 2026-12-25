# ssh+shell:// mode

`ssh+shell://user@host/path` is the no-deployment audit variant. Instead of
requiring `dcfh remote` on the remote host, the invoker drives the audit
through standard Unix tools over ssh — suitable for locked-down boxes where
you can't upload binaries.

## When to choose it

| scheme                         | needs remote binary | speed    | use when |
|--------------------------------|---------------------|----------|----------|
| `ssh://` (alias `ssh+wire://`) | yes (`dcfh remote`) | fastest  | default; audit with upload rights |
| `ssh+shell://`                 | no                  | slower   | locked-down host, zero deploy     |

## Remote requirements

- **GNU find** with `-printf`, `-readable`, `-executable` and
  `-ignore_readdir_race`. BSD/macOS find does not work.
- **coreutils** (`sha1sum`, `sha256sum`, `sha512sum`).
- A POSIX shell (`/bin/sh`); the remote login shell runs the pipeline via
  `sh -c`, so anything that supports `cd && find` is sufficient.

## Invoker recommendations

Every audit primitive spawns its own ssh connection in shell mode. Without
connection reuse the audit pays ssh handshake cost (50–500 ms) *per file* in
the hashing phase. Enable OpenSSH connection sharing in `~/.ssh/config`, with
an alias that only dcfh uses:

```
Host audit-myhost
    HostName       myhost.example.org
    ControlMaster  auto
    ControlPath    ~/.ssh/dcfh-%C
    ControlPersist 60s
```

After the first connection, subsequent ssh invocations reuse the multiplexed
channel and complete in ~5 ms. The address is then
`ssh+shell://user@audit-myhost/path`.

Put the block before any `Host *` block: ssh takes the first value it finds.
`ssh -G audit-myhost` shows the `controlpath` that applies. Do not share it
with your own ssh sessions, and do not use the alias by hand: whoever opens the
shared connection decides which `known_hosts` file is checked (see
[Host-key TOFU](#host-key-tofu)).

## Limitations

- **A file name with a newline fails the command.** Such a name cannot be
  passed safely to the hash tools through every login shell. This is a known
  shell-mode-only constraint — use `ssh://` (wire mode) if you need to audit
  such paths.
- **Directories that cannot be read are left as they are.** A directory that
  the remote user may not list or enter keeps its entries in the index, is not
  reported as deleted, and gives a warning. Name it in the ignore file to drop
  it.
- **Files that cannot be read are left as they are.** A file that the remote
  user may not read, or that disappears before it is hashed, keeps its entry in
  the index and gives a warning. A new one gets no entry.
- **A hash command that does not run to its end fails the command**, for
  example if the connection ends or `sha256sum` is missing. The error holds the
  end of what the hash command wrote to stderr.
- **Any other error of `find` fails the command**, and its message is shown:
  dcfh cannot tell what was missed. An example is a file server that refuses
  what the permissions allow, or a directory that is removed during the scan.
  `find` goes through ignored directories too, so the ignore file does not
  help against such an error.
- **Nothing is kept on the remote side.** Each RPC is a fresh ssh invocation.
  The hashes are in the local `.dcfh`, as with `ssh://`, so a repeated scan
  hashes only what has changed.
- **Ignores are applied invoker-side.** All `.dcfh/ignore` filtering happens
  after the remote returns its listing, costing bandwidth on very-wide
  repositories with many ignored entries.

## Host and user names

In `ssh://` and `ssh+shell://` addresses, the host and user may contain only
letters, digits and `_ : - . + %`, and cannot start with `- . + %`. Other
characters could make ssh run a command on your machine. For a user name such
as `DOMAIN\user`, set `User` for a host alias in `~/.ssh/config` and use the
alias in the address.

## Host-key TOFU

dcfh keeps its ssh host fingerprints in `~/.config/dcfh/known_hosts`,
separate from `~/.ssh/known_hosts`, so interactive ssh and automated
audit runs cannot poison each other. That holds only if they do not share a
connection: over one that is already open, ssh checks no host key, and dcfh
sets no `ControlPath` of its own. First contact records the host's
key; a later run against the same host whose key has changed fails
loudly (ssh exits 255, dcfh surfaces the error). This applies to both
`ssh://` and `ssh+shell://`.

Authentication is delegated to `ssh` and `ssh-agent` — dcfh inherits
`SSH_AUTH_SOCK` and never reads key material itself. Configure the
remote's authorised keys via your normal ssh workflow.

## Verifying

Check the remote meets the shell-mode requirements before your first audit:

```sh
ssh -o ControlPath=none host 'find --version | head -1; sha256sum --version | head -1'
```

`ControlPath=none` keeps this check from opening a connection that dcfh would
then reuse without a look at its own `known_hosts`.

Both lines should start with `find (GNU findutils)` / `sha256sum (GNU
coreutils)`.
