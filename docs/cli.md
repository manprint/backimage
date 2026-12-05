# Riferimento CLI

_File generato da `go run ./cmd/gendocs`; non modificare a mano._

## backimage

store backups inside runnable, encrypted OCI images

### Synopsis

backimage archives, compresses, encrypts and stores your files inside a multi-arch OCI image that can be restored with plain docker run.

### Options

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
  -h, --help[=true|false]       help for backimage
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage backup]()	 - archive, encrypt and push a backup to an OCI registry
* [backimage doctor]()	 - check privileges and runtime environment before a backup
* [backimage find]()	 - search archived paths by glob pattern
* [backimage genpass]()	 - generate a strong passphrase for a backup
* [backimage inspect]()	 - show the public metadata of a backup image
* [backimage listen-remote]()	 - receive encrypted backup streams and publish them to a registry
* [backimage login]()	 - store registry credentials for backimage
* [backimage logout]()	 - remove stored registry credentials
* [backimage ls]()	 - list the files archived inside a backup image
* [backimage repo]()	 - inspect and clean up an OCI backup repository
* [backimage restore]()	 - restore a backup image to disk or to a tar file
* [backimage verify]()	 - check that a backup image is complete and intact
* [backimage version]()	 - print version information


## backimage backup

archive, encrypt and push a backup to an OCI registry

### Synopsis

archive, encrypt and push a backup to an OCI registry.

PATH is one or more files or directories; they are archived together in
the order given. The result is a multi-arch OCI image that restores
itself with a plain `docker run`.

Sizes accept binary units (512MiB, 2GiB); a bare number means bytes.

  # local pipeline, encrypted, timestamped tag
  backimage backup /srv/data --repo ghcr.io/me/dumps --tag daily --timestamp \
    --passphrase-file ./pass

  # delegate archiving and push to a remote server (little local disk)
  backimage backup /srv/data --repo ghcr.io/me/dumps --tag nightly \
    --remote backup.example:7575 --tls-pin <PIN> --passphrase-file ./pass

  # see the plan without writing anything
  backimage backup /srv/data --repo ghcr.io/me/dumps --dry-run

```
backimage backup <PATH...> --repo IMAGE [flags]
```

### Options

```
      --age-identity string                 age identity file used to reuse a deduplication key
      --allow-degraded[=true|false]         continue despite unreadable files
      --auth-token string                   pre-shared remote authentication token
      --auth-token-file string              read the remote authentication token from a file
      --compression string                  layer codec: zstd|gzip|xz|lz4|none (xz and lz4 require --runnable=false) (default "zstd")
      --compression-level int               codec compression level; 0 = codec default, higher = smaller and slower
      --created string                      fixed image creation time in RFC3339, e.g. 2026-08-10T03:15:00Z (reproducible builds)
      --dedup[=true|false]                  enable content-defined incremental deduplication (reveals chunk equality)
      --dedup-chunk-avg string              advanced CDC average chunk size, e.g. 1MiB (default: codec choice)
      --dedup-chunk-max string              advanced CDC maximum chunk size, e.g. 4MiB (default: codec choice)
      --dedup-chunk-min string              advanced CDC minimum chunk size, e.g. 256KiB (default: codec choice)
      --dedup-polynomial string             advanced Rabin polynomial (0x...) for CDC
      --dry-run[=true|false]                print the plan and exit without writing
      --encrypt[=true|false]                encrypt chunks (default) (default true)
      --exclude strings                     glob pattern to exclude (repeatable)
      --forward-static-token[=true|false]   send the registry credential to the remote server even when it is not a limited delegation (the server receives the whole account)
  -h, --help[=true|false]                   help for backup
      --jobs int                            number of concurrent blob uploads (default 3)
      --local-repo[=true|false]             output to the Docker daemon instead of a registry
      --max-layer-size string               target size of each OCI layer, e.g. 512MiB, 2GiB; at least 16MiB (a smaller value is raised, with a warning) (default "1GiB")
      --no-encrypt[=true|false]             disable encryption (exclusive with --encrypt)
      --no-metadata[=true|false]            omit source paths from labels
      --numeric-owner[=true|false]          do not resolve user/group names
      --one-file-system[=true|false]        do not cross mount points
      --output string                       registry|daemon|oci-layout|tar (default "registry")
      --output-path string                  destination for oci-layout/tar
      --passphrase-file string              read the passphrase from the first line of a file
      --passphrase-stdin[=true|false]       read the passphrase from the first line of stdin
      --password string                     passphrase (visible in shell history and process listings)
      --platform strings                    self-extract platforms (repeatable) (default [linux/amd64,linux/arm64])
      --recipient strings                   age public key, X25519 (age1...) or post-quantum hybrid (age1pq1...) (repeatable)
      --remote string                       delegate the backup to a remote backimage server, HOST:PORT
      --remote-mode string                  stream: the server runs the whole pipeline (default); layers: legacy client-side pipeline (default "stream")
      --repo string                         target repository without a tag, e.g. ghcr.io/me/dumps (required)
      --resume[=true|false]                 resume from the checkpoint if present (default true)
      --rotate-key[=true|false]             generate fresh key material instead of reusing the previous one (re-uploads every blob once)
      --runnable[=true|false]               build runnable images (false allows non-standard codecs) (default true)
      --server-side-compress[=true|false]   deprecated alias of --remote-mode stream (already the default)
      --tag string                          tag to publish; combine with --timestamp for one tag per run (default "latest")
      --temp-dir string                     spool directory (default $TMPDIR)
      --timestamp[=true|false]              append a UTC timestamp to --tag, e.g. daily-20260810T031500Z
      --timestamp-format string             Go time layout used by --timestamp (reference date 2006-01-02 15:04:05) (default "20060102T150405Z")
      --tls-ca string                       PEM CA bundle for the remote server
      --tls-cert string                     PEM client certificate for mTLS
      --tls-key string                      PEM client private key for mTLS
      --tls-pin string                      remote server certificate SHA-256 fingerprint, hex only (drop the SHA256: prefix printed by the server)
      --udp[=true|false]                    use QUIC instead of TCP for --remote
      --upload-chunk-size string            split each blob upload into HTTP chunks of this size, e.g. 32MiB; 0 sends one request per blob (fastest, use a value only for a registry that refuses large bodies) (default "0")
      --verify-after-push string            read back the published image: quick (blob and manifest digests, no download), full (re-download every layer and recompute each stored digest), off; with --remote the receiver publishes and always reads back quick (default "quick")
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage doctor

check privileges and runtime environment before a backup

### Synopsis

check privileges and runtime environment before a backup.

With PATH arguments it reports whether those sources can be read whole
(ownership, xattrs, ACLs, sparse files); without arguments it checks the
environment only. Each unavailable capability comes with a remedy.

  backimage doctor
  sudo backimage doctor /srv/data /var/lib/postgresql

```
backimage doctor [PATH...] [flags]
```

### Options

```
  -h, --help[=true|false]   help for doctor
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage find

search archived paths by glob pattern

### Synopsis

search archived paths by glob pattern.

PATTERN is a shell-style glob matched against the whole archived path;
quote it so the local shell does not expand it first. Like `ls`, this
reads the index only and needs the passphrase for an encrypted backup.

  backimage find ghcr.io/me/dumps:daily '**/*.conf' --passphrase-file ./pass
  backimage find ghcr.io/me/dumps:daily 'etc/nginx/*' -l

```
backimage find IMAGE PATTERN [flags]
```

### Options

```
      --allow-unencrypted[=true|false]   accept an unencrypted backup even when a passphrase or an identity was supplied
      --cache-size string                maximum size of the downloaded-layer cache, e.g. 512MiB, 4GiB (0 disables it) (default "2GiB")
      --expect-digest string             refuse the image unless it resolves to this digest, e.g. sha256:… (obtain it out of band: a digest read from the same image proves nothing)
  -h, --help[=true|false]                help for find
      --identity string                  age private key file, for a backup encrypted with --recipient
      --local-repo[=true|false]          read the image from the local Docker daemon instead of a registry
  -l, --long[=true|false]                long listing: mode, owner, size and modification time
      --oci-layout string                read the image from this local OCI layout directory
      --passphrase-file string           read the backup passphrase from this file (first line)
      --passphrase-stdin[=true|false]    read the backup passphrase from stdin (first line)
      --password ps                      backup passphrase inline (visible in shell history and in ps: prefer --passphrase-file)
      --platform string                  platform variant to read from the multi-arch image, OS/ARCH (default "linux/amd64")
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage genpass

generate a strong passphrase for a backup

### Synopsis

generate a strong passphrase for a backup.

Characters are drawn from crypto/rand without modulo bias, and the
result contains at least one character of every selected class. The
default is 32 characters over lowercase, uppercase, digits and
symbols, which is far past the point where the passphrase stops being
the weakest part of the backup.

The passphrase is printed on stdout and nowhere else: it is never
logged, stored or sent to a registry. There is no recovery path, so
save it before making a backup with it.

Ambiguous glyphs (l, I, 1, O, 0) are excluded by default so a key can
be read off a screen without losing the backup to a misread character.

Examples:
  backimage genpass
  backimage genpass --length 48
  backimage genpass --count 5
  backimage genpass --no-symbols --ambiguous
  backimage genpass > key.txt && chmod 600 key.txt
  backimage genpass | tee key.txt | backimage backup /data --repo R --passphrase-stdin

```
backimage genpass [flags]
```

### Options

```
      --ambiguous[=true|false]    also use the look-alike characters l, I, 1, O and 0
      --count int                 how many passphrases to generate (default 1)
  -h, --help[=true|false]         help for genpass
      --length int                number of characters (minimum 16) (default 32)
      --no-symbols[=true|false]   letters and digits only, for fields that reject punctuation
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage inspect

show the public metadata of a backup image

### Synopsis

show the public metadata of a backup image.

IMAGE is a reference such as ghcr.io/me/dumps:nightly-20260810T031500Z,
or a local source when --local-repo/--oci-layout is used. Layout,
compression and encryption settings need no passphrase. An encrypted
backup keeps source paths, host and totals inside its encrypted
metadata, so those (and --files) appear only when a passphrase or an
age identity is supplied.

  backimage inspect ghcr.io/me/dumps:daily
  backimage inspect ghcr.io/me/dumps:daily --files --passphrase-file ./pass

```
backimage inspect IMAGE [flags]
```

### Options

```
      --allow-unencrypted[=true|false]   accept an unencrypted backup even when a passphrase or an identity was supplied
      --cache-size string                maximum size of the downloaded-layer cache, e.g. 512MiB, 4GiB (0 disables it) (default "2GiB")
      --expect-digest string             refuse the image unless it resolves to this digest, e.g. sha256:… (obtain it out of band: a digest read from the same image proves nothing)
      --files[=true|false]               also list archived files (decrypts the index: needs the passphrase or age identity)
  -h, --help[=true|false]                help for inspect
      --identity string                  age private key file, for a backup encrypted with --recipient
      --layers[=true|false]              show per-layer digest, size and chunk count
      --local-repo[=true|false]          read the image from the local Docker daemon instead of a registry
      --oci-layout string                read the image from this local OCI layout directory
      --passphrase-file string           read the backup passphrase from this file (first line)
      --passphrase-stdin[=true|false]    read the backup passphrase from stdin (first line)
      --password ps                      backup passphrase inline (visible in shell history and in ps: prefer --passphrase-file)
      --platform string                  platform variant to read from the multi-arch image, OS/ARCH (default "linux/amd64")
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage listen-remote

receive encrypted backup streams and publish them to a registry

### Synopsis

receive encrypted backup streams and publish them to a registry.

Every flag can also be set through the environment as BACKIMAGE_<FLAG>
with dashes replaced by underscores (--bind-address becomes
BACKIMAGE_BIND_ADDRESS); an explicit flag always wins. This is what makes
the container image configurable without a shell in the entrypoint.

```
backimage listen-remote [flags]
```

### Options

```
      --allow-repo strings              repository prefix a client may push to, matched on whole path components, e.g. ghcr.io/team/ (literal, no globs; repeatable; empty = any)
      --also-tcp[=true|false]           when using --udp, also listen on TCP at the same address
      --auth-token string               pre-shared client authentication token
      --auth-token-file string          read the pre-shared token from a file
      --bind-address string             address to listen on, HOST:PORT (0.0.0.0 = every interface) (default "0.0.0.0:7575")
  -h, --help[=true|false]               help for listen-remote
      --insecure-no-auth[=true|false]   allow unauthenticated clients (strongly discouraged)
      --log-format string               diagnostics format: text|json (default "text")
      --max-bytes string                maximum bytes accepted per session, e.g. 200GiB (0 = unlimited) (default "0")
      --max-sessions int                maximum concurrent backup sessions; server disk needed is 3 x layer size x sessions (default 4)
      --metrics-address string          serve /healthz and /metrics on this HOST:PORT (empty = disabled)
      --push-jobs int                   parallel blob uploads per registry push (default 3)
      --rate-limit string               bytes per second per session, e.g. 80MiB (0 = unlimited) (default "0")
      --spool[=true|false]              deprecated: the streaming protocol always spools one layer at a time
      --tls-ca string                   PEM CA bundle used to authenticate mTLS clients
      --tls-cert string                 PEM server certificate
      --tls-key string                  PEM server private key
      --tls-self-signed[=true|false]    generate a self-signed certificate and print its SHA-256 pin; persisted in --tls-cert/--tls-key or under --work-dir when either is set
      --udp[=true|false]                use QUIC instead of TCP
      --upload-chunk-size string        registry PATCH chunk size, e.g. 32MiB (0 = one request per blob, faster) (default "0")
      --work-dir string                 directory for the per-layer spool of streaming sessions (default $TMPDIR)
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage login

store registry credentials for backimage

### Synopsis

store registry credentials for backimage.

REGISTRY is a host, e.g. ghcr.io or docker.io (default: docker.io).
Credentials are kept in backimage's own auth file, separate from
Docker's. Several accounts can be logged in on the same host: each
--username is stored separately and none overwrites another.

Which account is used is decided by the repository namespace:
docker.io/user2/img uses the login named user2. When the namespace
matches no account the command stops instead of guessing; pick one
with --registry-user NAME (or --registry-user none for an
unauthenticated request).

On Docker Hub the password must be an access token, and a repository
must include the namespace: docker.io/USER/NAME.

  backimage login docker.io --username user1 --password-stdin < t1.txt
  backimage login docker.io --username user2 --password-stdin < t2.txt
  backimage login ghcr.io --username me --password-stdin < token.txt
  backimage login --list

```
backimage login [REGISTRY] [flags]
```

### Options

```
  -h, --help[=true|false]             help for login
      --list[=true|false]             list the stored logins with provider, registry account and local owner (never the secrets)
  -p, --password ps                   password or token (visible in ps, prefer --password-stdin)
      --password-stdin[=true|false]   read the password from stdin
      --token string                  ready-made token (alternative to username/password)
  -u, --username string               registry username
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage logout

remove stored registry credentials

### Synopsis

remove stored registry credentials.

REGISTRY is a host, e.g. ghcr.io (default: docker.io). Only backimage's
auth file is touched; Docker's credentials are left alone.

With one account on the host it is removed directly. With several the
command stops and lists them: pick one with --user NAME, or remove them
all with --all.

  backimage logout docker.io --user user2
  backimage logout docker.io --all

```
backimage logout [REGISTRY] [flags]
```

### Options

```
      --all[=true|false]    remove every account stored for the registry
  -h, --help[=true|false]   help for logout
      --user string         account to remove when the registry holds several logins
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage ls

list the files archived inside a backup image

### Synopsis

list the files archived inside a backup image.

PATH restricts the listing to one directory inside the archive (default:
everything). Reading the file list decrypts the index, so an encrypted
backup needs the passphrase or the age identity. No data layer is
downloaded.

  backimage ls ghcr.io/me/dumps:daily --passphrase-file ./pass
  backimage ls ghcr.io/me/dumps:daily var/log -l

```
backimage ls IMAGE [PATH] [flags]
```

### Options

```
      --allow-unencrypted[=true|false]   accept an unencrypted backup even when a passphrase or an identity was supplied
      --cache-size string                maximum size of the downloaded-layer cache, e.g. 512MiB, 4GiB (0 disables it) (default "2GiB")
      --exclude strings                  skip paths matching this glob (repeatable)
      --expect-digest string             refuse the image unless it resolves to this digest, e.g. sha256:… (obtain it out of band: a digest read from the same image proves nothing)
  -h, --help[=true|false]                help for ls
      --identity string                  age private key file, for a backup encrypted with --recipient
      --include strings                  list only paths matching this glob, e.g. '**/*.pdf' (repeatable)
      --local-repo[=true|false]          read the image from the local Docker daemon instead of a registry
  -l, --long[=true|false]                long listing: mode, owner, size and modification time
      --oci-layout string                read the image from this local OCI layout directory
      --passphrase-file string           read the backup passphrase from this file (first line)
      --passphrase-stdin[=true|false]    read the backup passphrase from stdin (first line)
      --password ps                      backup passphrase inline (visible in shell history and in ps: prefer --passphrase-file)
      --platform string                  platform variant to read from the multi-arch image, OS/ARCH (default "linux/amd64")
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage repo

inspect and clean up an OCI backup repository

### Synopsis

inspect and clean up an OCI backup repository.

REPO is a repository without a tag, e.g. ghcr.io/me/dumps or
docker.io/me/backups. Credentials come from `backimage login`.

### Options

```
  -h, --help[=true|false]   help for repo
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images
* [backimage repo caps]()	 - show which lifecycle operations a registry supports
* [backimage repo prune]()	 - delete old backup tags according to a retention policy
* [backimage repo rm]()	 - delete one tag or manifest from the registry
* [backimage repo stats]()	 - show shared OCI blobs and effective repository storage
* [backimage repo tags]()	 - list repository tags with digest and creation time


## backimage repo caps

show which lifecycle operations a registry supports

### Synopsis

show which lifecycle operations a registry supports.

REGISTRY is a host, e.g. ghcr.io or docker.io. Capabilities are the
protocol features the adapter implements, not a permission check on
your account.

```
backimage repo caps REGISTRY [flags]
```

### Options

```
  -h, --help[=true|false]   help for caps
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage repo]()	 - inspect and clean up an OCI backup repository


## backimage repo prune

delete old backup tags according to a retention policy

### Synopsis

delete old backup tags according to a retention policy.

A tag is kept when at least one rule selects it, and deleted only when
no rule does. With no rule at all nothing is deleted. Tags without a
creation timestamp are always kept, so a non-backimage tag is never
removed by accident.

Durations accept units: s, m, h, d (days), w (weeks); e.g. 90m, 12h, 3d, 2w.

Examples:
  # keep the 7 newest backups, delete the rest
  backimage repo prune ghcr.io/me/dumps --keep-last 7 --dry-run

  # delete everything older than 3 days
  backimage repo prune ghcr.io/me/dumps --delete-older-than 3d --yes

  # delete backups older than 12 hours, but always keep the 2 newest
  # and every tag named release-*
  backimage repo prune ghcr.io/me/dumps --delete-older-than 12h \
    --keep-last 2 --keep-tag 'release-*' --yes

  # of the database backups keep the 3 newest; leave every other tag alone
  backimage repo prune ghcr.io/me/dumps --tag-regex 'db_.*' --keep-last 3 --dry-run

  # keep the 3 newest of every family (db_*, app_*, ...) in one pass
  backimage repo prune ghcr.io/me/dumps --group-by-regex '([a-z]+)_.*' \
    --keep-last 3 --dry-run

A regex only narrows what the rules reach: it never selects a tag for
deletion by itself, so --tag-regex without a retention rule deletes
nothing. The pattern must match the whole tag: 'db_' selects nothing,
'db_.*' selects db_1. Preview a selection with `repo tags --tag-regex`,
which cannot delete anything.

Always run with --dry-run first: deletions cannot be undone.

```
backimage repo prune REPO [flags]
```

### Options

```
      --delete-older-than duration   delete backups older than this age; inverse wording of --keep-within, same rule (units: s, m, h, d (days), w (weeks); e.g. 90m, 12h, 3d, 2w)
      --dry-run[=true|false]         list what would be deleted and exit without touching the registry
      --group-by-regex string        partition tags by the capture group(s) of this regex, e.g. '([a-z]+)_.*'; retention rules then apply independently inside each group (whole-tag match, at least one capture group)
  -h, --help[=true|false]            help for prune
      --keep-last int                keep the N newest backups regardless of age (0 = rule disabled)
      --keep-tag strings             glob pattern of tag names to keep, e.g. 'release-*' (repeatable)
      --keep-within duration         keep backups newer than this age (units: s, m, h, d (days), w (weeks); e.g. 90m, 12h, 3d, 2w)
      --tag-regex string             restrict the operation to tag names matching this regex; the pattern must match the whole tag, and non-matching tags are never touched
      --yes[=true|false]             required to actually delete: without it the command refuses to run
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage repo]()	 - inspect and clean up an OCI backup repository


## backimage repo rm

delete one tag or manifest from the registry

### Synopsis

delete one tag or manifest from the registry.

Irreversible: the manifest is deleted by digest, and a registry with
deletion disabled rejects the request. When several tags point at the
same manifest the command refuses to proceed unless --force is given,
because deleting the manifest removes all of them at once.

```
backimage repo rm REPO:TAG|REPO@DIGEST [flags]
```

### Options

```
      --force[=true|false]   delete the manifest even when other tags point at it (they are removed too)
  -h, --help[=true|false]    help for rm
      --yes[=true|false]     required to actually delete: without it the command refuses to run
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage repo]()	 - inspect and clean up an OCI backup repository


## backimage repo stats

show shared OCI blobs and effective repository storage

### Synopsis

show shared OCI blobs and effective repository storage.

Storage is what the registry stores once deduplication between tags is
taken into account; referred bytes is the sum over all tags.

```
backimage repo stats REPO [flags]
```

### Options

```
  -h, --help[=true|false]   help for stats
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage repo]()	 - inspect and clean up an OCI backup repository


## backimage repo tags

list repository tags with digest and creation time

### Synopsis

list repository tags with digest and creation time.

Columns: tag, manifest digest, creation time (RFC3339, UTC). A dash
means the image carries no creation timestamp; `prune` never removes
such a tag. Use --json for machine-readable output.

--tag-regex and --group-by-regex are the very selectors `prune` uses,
evaluated by the same code: run them here first to see exactly which
tags a prune would consider, with no way to delete anything.

Examples:
  # which tags would `prune --tag-regex` act on?
  backimage repo tags ghcr.io/me/dumps --tag-regex 'db_.*'

  # which groups would `prune --group-by-regex` see?
  backimage repo tags ghcr.io/me/dumps --group-by-regex '([a-z]+)_.*'

```
backimage repo tags REPO [flags]
```

### Options

```
      --group-by-regex string   partition tags by the capture group(s) of this regex, e.g. '([a-z]+)_.*'; retention rules then apply independently inside each group (whole-tag match, at least one capture group)
  -h, --help[=true|false]       help for tags
      --tag-regex string        restrict the operation to tag names matching this regex; the pattern must match the whole tag, and non-matching tags are never touched
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage repo]()	 - inspect and clean up an OCI backup repository


## backimage restore

restore a backup image to disk or to a tar file

### Synopsis

restore a backup image to disk or to a tar file.

IMAGE is the reference to restore (or --repo, or a local source with
--local-repo/--oci-layout). Choose one of two outcomes: -x extracts into
--destination, -o writes a tar file (- for stdout). Without either, the
tar is written to <repo>_<tag>.tar in --destination; only -o - writes to
stdout. -o is refused with -x, and the extraction-only flags
(--strip-components, --strict, --no-preserve-*) without it.

  # extract everything into /restore
  backimage restore ghcr.io/me/dumps:daily -x -C /restore --passphrase-file ./pass

  # only the PDFs, without the leading directory level
  backimage restore ghcr.io/me/dumps:daily -x -C . \
    --include '**/*.pdf' --strip-components 1 --passphrase-file ./pass

  # keep the archive as a tar file
  backimage restore ghcr.io/me/dumps:daily -o backup.tar --passphrase-file ./pass

```
backimage restore [IMAGE] [flags]
```

### Options

```
      --allow-unencrypted[=true|false]    accept an unencrypted backup even when a passphrase or an identity was supplied
      --cache-size string                 maximum size of the downloaded-layer cache, e.g. 512MiB, 4GiB (0 disables it) (default "2GiB")
      --continue[=true|false]             do not stop at the first damaged chunk: restore every entry that verifies and report the ones lost
      --cpus int                          maximum CPUs used for decompression and decryption (default: half the available CPUs) (default 8)
  -C, --destination string                directory the files are extracted into (with -x) (default ".")
      --exclude strings                   skip paths matching this glob (repeatable)
      --expect-digest string              refuse the image unless it resolves to this digest, e.g. sha256:… (obtain it out of band: a digest read from the same image proves nothing)
  -x, --extract[=true|false]              extract the files into --destination instead of writing a tar
  -h, --help[=true|false]                 help for restore
      --identity string                   age private key file, for a backup encrypted with --recipient
      --include strings                   restore only paths matching this glob, e.g. '**/*.pdf' (repeatable)
      --jobs int                          number of concurrent layer downloads (default 3)
      --local-repo[=true|false]           read the image from the local Docker daemon instead of a registry
      --no-preserve-owner[=true|false]    restore files as the current user instead of the archived owner
      --no-preserve-xattrs[=true|false]   do not restore extended attributes
      --no-verify[=true|false]            skip the plaintext chunk digest check (faster, unsafe)
      --oci-layout string                 read the image from this local OCI layout directory
  -o, --output string                     write the archive to this tar file; - means stdout
      --overwrite[=true|false]            allow writing over an existing tar file or a non-empty destination
      --passphrase-file string            read the backup passphrase from this file (first line)
      --passphrase-stdin[=true|false]     read the backup passphrase from stdin (first line)
      --password ps                       backup passphrase inline (visible in shell history and in ps: prefer --passphrase-file)
      --platform string                   platform variant to read from the multi-arch image, OS/ARCH (default "linux/amd64")
      --remove-local-image[=true|false]   with --local-repo: delete the image from the Docker daemon once the restore reproduced it 1:1 (kept after any difference, with or without --strict)
      --repo string                       image reference (alias for positional IMAGE)
      --strict[=true|false]               abort the extraction when a metadata operation is refused, instead of degrading and reporting it; the few losses that cannot be prevented on the destination (extended attributes the filesystem refuses outright, trusted.* without CAP_SYS_ADMIN) do not stop the run but make it exit 8
      --strip-components int              drop this many leading path components from each restored path (like tar)
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage verify

check that a backup image is complete and intact

### Synopsis

check that a backup image is complete and intact.

By default every data layer is downloaded and each chunk digest is
recomputed, which costs the full backup size in network traffic; --quick
validates manifest, index and layer digests only. Run this before
trusting a backup for a restore. Exit code 5 means an integrity failure.

  backimage verify ghcr.io/me/dumps:daily --quick
  backimage verify ghcr.io/me/dumps:daily --passphrase-file ./pass --continue

```
backimage verify IMAGE [flags]
```

### Options

```
      --allow-unencrypted[=true|false]   accept an unencrypted backup even when a passphrase or an identity was supplied
      --cache-size string                maximum size of the downloaded-layer cache, e.g. 512MiB, 4GiB (0 disables it) (default "2GiB")
      --continue[=true|false]            do not stop at the first integrity error: report them all
      --expect-digest string             refuse the image unless it resolves to this digest, e.g. sha256:… (obtain it out of band: a digest read from the same image proves nothing)
  -h, --help[=true|false]                help for verify
      --identity string                  age private key file, for a backup encrypted with --recipient
      --local-repo[=true|false]          read the image from the local Docker daemon instead of a registry
      --oci-layout string                read the image from this local OCI layout directory
      --passphrase-file string           read the backup passphrase from this file (first line)
      --passphrase-stdin[=true|false]    read the backup passphrase from stdin (first line)
      --password ps                      backup passphrase inline (visible in shell history and in ps: prefer --passphrase-file)
      --platform string                  platform variant to read from the multi-arch image, OS/ARCH (default "linux/amd64")
      --quick[=true|false]               check public metadata and layer digests only, without downloading the data layers
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


## backimage version

print version information

```
backimage version [flags]
```

### Options

```
  -h, --help[=true|false]   help for version
```

### Options inherited from parent commands

```
      --config string           config file (default $XDG_CONFIG_HOME/backimage/config.yaml)
      --json[=true|false]       structured JSON output on stdout
      --no-color[=true|false]   disable ANSI colors (auto-detected)
  -q, --quiet[=true|false]      suppress progress output
      --registry-user string    login to use when a registry holds several accounts (default: the repository namespace); none forces an unauthenticated request
  -v, --verbose count           log verbosity (repeat: -v debug, -vv trace)
```

### SEE ALSO

* [backimage]()	 - store backups inside runnable, encrypted OCI images


