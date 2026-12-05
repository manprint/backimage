package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/manprint/backimage/internal/buildinfo"
	"github.com/manprint/backimage/internal/embedded"
	"github.com/manprint/backimage/internal/pathglob"
	"github.com/manprint/backimage/pkg/backup"
	"github.com/manprint/backimage/pkg/chunk"
	"github.com/manprint/backimage/pkg/crypt"
	"github.com/manprint/backimage/pkg/progress"
	"github.com/manprint/backimage/pkg/registry"
	backremote "github.com/manprint/backimage/pkg/remote"
)

func flagErr(name string, err error) {
	panic(fmt.Sprintf("flag %s: %v", name, err))
}

func getFlagString(cmd *cobra.Command, name string) string {
	v, err := cmd.Flags().GetString(name)
	if err != nil {
		flagErr(name, err)
	}
	return v
}

func getFlagInt(cmd *cobra.Command, name string) int {
	v, err := cmd.Flags().GetInt(name)
	if err != nil {
		flagErr(name, err)
	}
	return v
}

func getFlagUint64(cmd *cobra.Command, name string) uint64 {
	v, err := cmd.Flags().GetUint64(name)
	if err != nil {
		flagErr(name, err)
	}
	return v
}

func getFlagBool(cmd *cobra.Command, name string) bool {
	v, err := cmd.Flags().GetBool(name)
	if err != nil {
		flagErr(name, err)
	}
	return v
}

func getFlagStrings(cmd *cobra.Command, name string) []string {
	v, err := cmd.Flags().GetStringSlice(name)
	if err != nil {
		flagErr(name, err)
	}
	return v
}

func printerResult(pr Printer, v any) error {
	if err := pr.Result(v); err != nil {
		return New(KindGeneric, "", "%v", err)
	}
	return nil
}

func recoveryInstructions(ref string, encrypted, runnable bool) string {
	appPrefix := ""
	appPassphrase := ""
	dockerPassphrase := ""
	if encrypted {
		appPrefix = "printf '%s\\n' \"$BACKUP_PASSPHRASE\" | "
		appPassphrase = " --passphrase-stdin"                                //nolint:gosec // Command suggestion, not a credential.
		dockerPassphrase = " -e BACKIMAGE_PASSPHRASE=\"$BACKUP_PASSPHRASE\"" //nolint:gosec // Command suggestion, not a credential.
	}

	// Both commands are printed in their maximum-fidelity form: ownership,
	// device nodes, ACLs and the trusted.* extended attributes (overlayfs
	// metadata) are only writable as root with CAP_SYS_ADMIN, so the CLI form
	// carries sudo and the container form carries --privileged. Both carry
	// --strict, without which a restore that dropped metadata still exits 0.
	//
	// The container form mounts nothing but the destination. It used to also
	// bind /var/run/docker.sock and pass BACKIMAGE_IMAGE_REF, for the sake of
	// --remove-local-image — a flag the self-extractor no longer has, and
	// nothing in it ever read that variable. What was left was a ready-to-paste
	// command handing the Docker socket to a --privileged container, which is
	// host root, to no end at all.
	var out strings.Builder
	fmt.Fprint(&out, "\n\ncomandi per recuperare i dati (fedeltà massima):\n")
	// Both forms carry --strict: the heading promises maximum fidelity, and
	// without it a restore that could not apply owner, mode or extended
	// attributes still exits 0. With it the run reports every difference and
	// exits 8 rather than succeeding on a tree that is not a faithful copy.
	fmt.Fprintf(&out, "  backimage:\n    %ssudo backimage restore %s --extract --destination ./restore --strict%s\n", appPrefix, ref, appPassphrase)
	if runnable {
		fmt.Fprint(&out, "  docker run:\n    docker run --rm --privileged \\\n")
		if dockerPassphrase != "" {
			fmt.Fprint(&out, "      -e BACKIMAGE_PASSPHRASE=\"$BACKUP_PASSPHRASE\" \\\n") //nolint:gosec // Command suggestion, not a credential.
		}
		fmt.Fprint(&out, "      -v \"$PWD/restore:/restore\" \\\n")
		fmt.Fprintf(&out, "      %s extract --out /restore --strict\n", ref)
	} else {
		fmt.Fprint(&out, "  docker run: non disponibile (backup creato con --runnable=false)\n")
	}
	fmt.Fprint(&out, "\nPerché privilegi: owner/gruppi, device node, ACL e xattr trusted.* (metadati overlayfs)\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "sono applicabili solo come root e con CAP_SYS_ADMIN. Senza sudo / --privileged\n")
	fmt.Fprint(&out, "l'estrazione riesce comunque, ma quei metadati vengono degradati e il riepilogo\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "finale del restore lo dichiara per classe.\n")
	fmt.Fprint(&out, "\nVerifiche del ripristino:\n")
	fmt.Fprintf(&out, "  - Prima di estrarre, rileggi e ricontrolla l'immagine pubblicata:\n    %sbackimage verify %s --continue%s\n", appPrefix, ref, appPassphrase)
	fmt.Fprint(&out, "    Ricalcola il digest di ogni chunk (traffico pari al backup); --quick controlla solo i metadati.\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "  - L'estrazione verifica da sé il digest in chiaro di ogni chunk e chiude dichiarando l'esito.\n")     //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    L'ultima riga è quella da leggere, identica per backimage e per docker run:\n")                     //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "      ESITO: estrazione 1:1, nessun errore — N oggetti ripristinati, 0 differenze di\n")                //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "      metadati, 0 entry saltate; tutti i chunk verificati\n")                                           //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    Qualunque altra forma significa che qualcosa non è tornato. Non aggiungere --no-verify.\n")         //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "  - --strict è già nei due comandi qui sopra, ed è ciò che rende quell'esito vincolante:\n")            //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    la prima operazione di metadati rifiutata ferma l'estrazione invece di essere degradata.\n")        //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    Le poche perdite che la destinazione rende inevitabili (attributi estesi che il filesystem\n")      //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    rifiuta del tutto, trusted.* senza CAP_SYS_ADMIN) non fermano la corsa a metà, ma la fanno\n")      //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    terminare con codice 8: con --strict un restore non 1:1 non esce mai con successo.\n")              //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "\nTips:\n")
	fmt.Fprint(&out, "  - Se non vuoi ripristinare ownership e gruppi, aggiungi --no-preserve-owner al comando backimage o a extract.\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "  - Per limitare la CPU, aggiungi --cpus N al comando backimage o a extract.\n")                                    //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "  - Per estrarre solo una parte, aggiungi --include GLOB e/o --exclude GLOB.\n")
	fmt.Fprint(&out, "  - Per rimuovere l'immagine Docker dopo un'estrazione 1:1, aggiungi --local-repo --remove-local-image\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    al comando backimage (legge l'immagine dal daemon e solo lì la rimuove): è un'operazione\n")           //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "    dell'host e l'autoestraente non la esegue, così il container non ha mai bisogno del socket Docker.\n") //nolint:misspell // Messaggio CLI italiano.
	fmt.Fprint(&out, "  - Se la directory di destinazione non è vuota, aggiungi --overwrite.\n")                                 //nolint:misspell // Messaggio CLI italiano.
	return out.String()
}

func newBackupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup <PATH...> --repo IMAGE [flags]",
		Short: "archive, encrypt and push a backup to an OCI registry",
		Long: "archive, encrypt and push a backup to an OCI registry.\n\n" +
			"PATH is one or more files or directories; they are archived together in\n" +
			"the order given. The result is a multi-arch OCI image that restores\n" +
			"itself with a plain `docker run`.\n\n" +
			"Sizes accept binary units (512MiB, 2GiB); a bare number means bytes.\n\n" +
			"  # local pipeline, encrypted, timestamped tag\n" +
			"  backimage backup /srv/data --repo ghcr.io/me/dumps --tag daily --timestamp \\\n" +
			"    --passphrase-file ./pass\n\n" +
			"  # delegate archiving and push to a remote server (little local disk)\n" +
			"  backimage backup /srv/data --repo ghcr.io/me/dumps --tag nightly \\\n" +
			"    --remote backup.example:7575 --tls-pin <PIN> --passphrase-file ./pass\n\n" +
			"  # see the plan without writing anything\n" +
			"  backimage backup /srv/data --repo ghcr.io/me/dumps --dry-run",
		Args: cobra.MinimumNArgs(1),
		RunE: runBackup,
	}
	f := cmd.Flags()
	f.String("repo", "", "target repository without a tag, e.g. ghcr.io/me/dumps (required)")
	f.String("tag", "latest", "tag to publish; combine with --timestamp for one tag per run")
	f.Bool("timestamp", false, "append a UTC timestamp to --tag, e.g. daily-20260810T031500Z")
	f.String("timestamp-format", "20060102T150405Z", "Go time layout used by --timestamp (reference date 2006-01-02 15:04:05)")
	f.String("compression", "zstd", "layer codec: zstd|gzip|xz|lz4|none (xz and lz4 require --runnable=false)")
	f.Int("compression-level", 0, "codec compression level; 0 = codec default, higher = smaller and slower")
	f.String("max-layer-size", "1GiB", "target size of each OCI layer, e.g. 512MiB, 2GiB; at least 16MiB (a smaller value is raised, with a warning)")
	f.Bool("encrypt", true, "encrypt chunks (default)")
	f.Bool("no-encrypt", false, "disable encryption (exclusive with --encrypt)")
	f.String("passphrase-file", "", "read the passphrase from the first line of a file")
	f.Bool("passphrase-stdin", false, "read the passphrase from the first line of stdin")
	f.String("password", "", "passphrase (visible in shell history and process listings)")
	f.StringSlice("recipient", nil, "age public key, X25519 (age1...) or post-quantum hybrid (age1pq1...) (repeatable)")
	f.String("age-identity", "", "age identity file used to reuse a deduplication key")
	f.Bool("dedup", false, "enable content-defined incremental deduplication (reveals chunk equality)")
	f.String("dedup-chunk-min", "", "advanced CDC minimum chunk size, e.g. 256KiB (default: codec choice)")
	f.String("dedup-chunk-avg", "", "advanced CDC average chunk size, e.g. 1MiB (default: codec choice)")
	f.String("dedup-chunk-max", "", "advanced CDC maximum chunk size, e.g. 4MiB (default: codec choice)")
	f.String("dedup-polynomial", "", "advanced Rabin polynomial (0x...) for CDC")
	f.Bool("rotate-key", false, "generate fresh key material instead of reusing the previous one (re-uploads every blob once)")
	f.Bool("local-repo", false, "output to the Docker daemon instead of a registry")
	f.String("output", "registry", "registry|daemon|oci-layout|tar")
	f.String("output-path", "", "destination for oci-layout/tar")
	f.StringSlice("exclude", nil, "glob pattern to exclude (repeatable)")
	f.Bool("one-file-system", false, "do not cross mount points")
	f.Bool("numeric-owner", false, "do not resolve user/group names")
	f.Bool("allow-degraded", false, "continue despite unreadable files")
	f.String("verify-after-push", "quick", "read back the published image: quick (blob and manifest digests, no download), full (re-download every layer and recompute each stored digest), off; with --remote the receiver publishes and always reads back quick")
	f.Int("jobs", 3, "number of concurrent blob uploads")
	f.String("upload-chunk-size", "0", "split each blob upload into HTTP chunks of this size, e.g. 32MiB; 0 sends one request per blob (fastest, use a value only for a registry that refuses large bodies)")
	f.StringSlice("platform", []string{"linux/amd64", "linux/arm64"}, "self-extract platforms (repeatable)")
	f.Bool("no-metadata", false, "omit source paths from labels")
	f.Bool("dry-run", false, "print the plan and exit without writing")
	f.Bool("resume", true, "resume from the checkpoint if present")
	f.Bool("runnable", true, "build runnable images (false allows non-standard codecs)")
	f.String("temp-dir", "", "spool directory (default $TMPDIR)")
	f.String("created", "", "fixed image creation time in RFC3339, e.g. 2026-08-10T03:15:00Z (reproducible builds)")
	f.String("remote", "", "delegate the backup to a remote backimage server, HOST:PORT")
	f.String("remote-mode", "stream", "stream: the server runs the whole pipeline (default); layers: legacy client-side pipeline")
	f.Bool("udp", false, "use QUIC instead of TCP for --remote")
	f.String("tls-pin", "", "remote server certificate SHA-256 fingerprint, hex only (drop the SHA256: prefix printed by the server)")
	f.String("tls-ca", "", "PEM CA bundle for the remote server")
	f.String("tls-cert", "", "PEM client certificate for mTLS")
	f.String("tls-key", "", "PEM client private key for mTLS")
	f.String("auth-token", "", "pre-shared remote authentication token")
	f.String("auth-token-file", "", "read the remote authentication token from a file")
	f.Bool("forward-static-token", false, "send the registry credential to the remote server even when it is not a limited delegation (the server receives the whole account)")
	f.Bool("server-side-compress", false, "deprecated alias of --remote-mode stream (already the default)")
	addQUICExperimentalFlags(cmd)
	return cmd
}

func runBackup(cmd *cobra.Command, args []string) error {
	opts, err := parseOptions(cmd.Root())
	if err != nil {
		return err
	}
	pr := NewPrinter(cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)

	repo := getFlagString(cmd, "repo")
	if repo == "" {
		return New(KindUsage, "", "missing --repo")
	}
	tag := getFlagString(cmd, "tag")
	if ts := getFlagBool(cmd, "timestamp"); ts {
		layout := getFlagString(cmd, "timestamp-format")
		tag += "-" + time.Now().UTC().Format(layout)
	}
	ref := strings.TrimSuffix(repo, "/") + ":" + tag

	compression := getFlagString(cmd, "compression")
	if compression == "none" {
		compression = "store"
	}
	level := getFlagInt(cmd, "compression-level")
	maxLayerStr := getFlagString(cmd, "max-layer-size")
	maxLayer, err := parseSize(maxLayerStr)
	if err != nil {
		return New(KindUsage, "", "max-layer-size: %v", err)
	}
	dedup := getFlagBool(cmd, "dedup")
	if dedup && !cmd.Flags().Changed("max-layer-size") {
		// Smaller default layers make the content-defined boundaries useful for
		// normal incremental backups while leaving the non-dedup default intact.
		maxLayer = 64 << 20
	}
	if !dedup {
		// The CDC parameters only shape a --dedup backup: without it they
		// would be read and silently dropped.
		for _, name := range []string{"dedup-chunk-min", "dedup-chunk-avg", "dedup-chunk-max", "dedup-polynomial"} {
			if getFlagString(cmd, name) != "" {
				return New(KindUsage, "", "--%s requires --dedup", name)
			}
		}
	}
	dedupParams, err := readDedupParams(cmd)
	if err != nil {
		return New(KindUsage, "", "%v", err)
	}
	if dedup {
		if _, err := chunk.NormalizeCDCParams(dedupParams); err != nil {
			return New(KindUsage, "", "%v", err)
		}
	}
	encrypt := getFlagBool(cmd, "encrypt")
	if noEncrypt := getFlagBool(cmd, "no-encrypt"); noEncrypt {
		if encrypt && !cmd.Flags().Changed("encrypt") {
			encrypt = false
		} else if encrypt {
			return New(KindUsage, "", "cannot combine --encrypt and --no-encrypt")
		}
	}

	passfile := getFlagString(cmd, "passphrase-file")
	passStdin := getFlagBool(cmd, "passphrase-stdin")
	password := getFlagString(cmd, "password")
	recipients := getFlagStrings(cmd, "recipient")
	ageIdentity := getFlagString(cmd, "age-identity")
	if cmd.Flags().Changed("password") && password == "" {
		return New(KindUsage, "", "--password non può essere vuota")
	}
	if !encrypt && (passfile != "" || passStdin || password != "" || len(recipients) > 0 || ageIdentity != "") {
		return New(KindUsage, "", "passphrase/recipient given but encryption disabled")
	}
	rotateKey := getFlagBool(cmd, "rotate-key")
	if rotateKey && !dedup {
		return New(KindUsage, "", "--rotate-key requires --dedup: without it every backup already gets fresh key material")
	}
	if ageIdentity != "" && !dedup {
		return New(KindUsage, "", "--age-identity requires --dedup")
	}

	var passFn func() ([]byte, error)
	// earlier holds the readings releases up to 0.6.1 made of the same
	// passphrase input: --dedup tries them on the base backup's key file.
	var earlier [][]byte
	defer func() {
		for _, p := range earlier {
			wipeBytes(p)
		}
	}()
	if encrypt && (passfile != "" || passStdin || password != "") {
		var direct []byte
		if password != "" {
			direct = []byte(password)
		}
		src := crypt.PassphraseSource{
			Direct:  direct,
			File:    passfile,
			Stdin:   passStdin,
			Prompt:  password == "",
			Confirm: password == "",
			Warn: func(message string) {
				if !opts.Quiet {
					progress.WriteLine(cmd.ErrOrStderr(), message)
				}
			},
		}
		passFn = func() ([]byte, error) {
			p, older, err := crypt.ReadPassphraseAll(src)
			earlier = older
			if err != nil {
				if errors.Is(err, crypt.ErrEmptyPassphrase) || errors.Is(err, crypt.ErrNoPassphrase) {
					return nil, New(KindUsage, "", "passphrase: %v", err)
				}
				return nil, New(KindGeneric, "", "passphrase: %v", err)
			}
			// A weak passphrase is the one attack a strong envelope cannot
			// stop, so say so — and never block: the choice stays the user's,
			// and refusing would break existing scripts. The message carries
			// only the verdict, never the passphrase.
			if warn := crypt.AssessPassphrase(p).Warning(); warn != "" && !opts.Quiet {
				progress.WriteLine(cmd.ErrOrStderr(), warn)
			}
			return p, nil
		}
	}

	runnable := getFlagBool(cmd, "runnable")
	platforms := getFlagStrings(cmd, "platform")

	output := getFlagString(cmd, "output")
	if localRepo := getFlagBool(cmd, "local-repo"); localRepo {
		if cmd.Flags().Changed("output") {
			return New(KindUsage, "", "--local-repo cannot be combined with --output")
		}
		output = "daemon"
	}
	outputPath := getFlagString(cmd, "output-path")

	store, err := registry.NewStore(authFilePath())
	if err != nil {
		return New(KindGeneric, "", "credential store: %v", err)
	}
	kc := registry.NewKeychainForUser(nil, store, registryUser(cmd))
	var remoteUploader backup.RemoteUploader
	var remoteStream backup.RemoteStreamUploader
	remoteMode := getFlagString(cmd, "remote-mode")
	serverSideCompress := getFlagBool(cmd, "server-side-compress")
	if remoteAddr := getFlagString(cmd, "remote"); remoteAddr != "" {
		if output != "registry" {
			return New(KindUsage, "", "--remote cannot be combined with --output %s", output)
		}
		switch remoteMode {
		case "stream", "layers":
		default:
			return New(KindUsage, "", "--remote-mode must be stream or layers, got %q", remoteMode)
		}
		if serverSideCompress && remoteMode == "layers" {
			return New(KindUsage, "", "--server-side-compress requires --remote-mode stream")
		}
		client, clientErr := newBackupRemote(cmd, ref, remoteAddr, kc)
		if clientErr != nil {
			return clientErr
		}
		if getFlagBool(cmd, "forward-static-token") {
			// The trust change belongs in the run's own output, not only in
			// the documentation: whoever reads the log has to be able to see
			// that this backup handed over more than a delegation.
			progress.WriteLine(cmd.ErrOrStderr(),
				"remote: --forward-static-token: the registry credential is sent as it is; "+
					"the remote server receives a full account credential, not a delegation limited to this repository")
		}
		if remoteMode == "stream" {
			remoteStream = client
			progress.WriteLine(cmd.ErrOrStderr(), "remote: streaming mode; archiving, compression, encryption and push run on the server, which therefore sees the plaintext data")
		} else {
			remoteUploader = client
		}
	} else {
		if cmd.Flags().Changed("remote-mode") {
			return New(KindUsage, "", "--remote-mode requires --remote")
		}
		if serverSideCompress {
			return New(KindUsage, "", "--server-side-compress requires --remote")
		}
	}

	resume := getFlagBool(cmd, "resume")
	tempDir := getFlagString(cmd, "temp-dir")
	excludes := getFlagStrings(cmd, "exclude")
	// A pattern the matcher cannot parse answers "no match", so an unvalidated
	// typo in --exclude would read as "nothing to exclude" and archive the data
	// anyway. Fail before reading a single file instead.
	if err := pathglob.Validate(excludes); err != nil {
		return usageErrorf("--exclude: %v", err)
	}
	oneFS := getFlagBool(cmd, "one-file-system")
	numOwner := getFlagBool(cmd, "numeric-owner")
	degraded := getFlagBool(cmd, "allow-degraded")
	verifyAfterPush := getFlagString(cmd, "verify-after-push")
	if !backup.ValidVerifyAfterPush(verifyAfterPush) {
		return usageErrorf("--verify-after-push: valori ammessi quick, full, off")
	}
	// A remote backup is published by the receiver, which always reads it back
	// the quick way: the protocol carries no level, so another one would be
	// dropped without a word.
	if getFlagString(cmd, "remote") != "" && verifyAfterPush != "" && verifyAfterPush != backup.VerifyPushQuick {
		return usageErrorf("--verify-after-push %s non si applica a --remote: pubblica il ricevente, sempre con la verifica quick", verifyAfterPush)
	}
	noMeta := getFlagBool(cmd, "no-metadata")
	dryRun := getFlagBool(cmd, "dry-run")
	jobs := getFlagInt(cmd, "jobs")
	uploadChunk, err := parseSize(getFlagString(cmd, "upload-chunk-size"))
	if err != nil {
		return New(KindUsage, "", "upload-chunk-size: %v", err)
	}

	cfg := backup.Config{
		RootPaths:       append([]string(nil), args...),
		Ref:             ref,
		Compression:     compression,
		Level:           level,
		MaxLayerSize:    maxLayer,
		Jobs:            jobs,
		UploadChunkSize: uploadChunk,
		Version:         buildinfo.Version,
		Encrypt:         encrypt,
		Passphrase:      passFn,
		PassphraseFallbacks: func() [][]byte {
			return earlier
		},
		Recipients:      recipients,
		Dedup:           dedup,
		DedupParams:     dedupParams,
		AgeIdentity:     ageIdentity,
		RotateKey:       rotateKey,
		Exclude:         excludes,
		OneFileSystem:   oneFS,
		NumericOwner:    numOwner,
		AllowDegraded:   degraded,
		VerifyAfterPush: verifyAfterPush,
		NoMetadata:      noMeta,
		Runnable:        runnable,
		Platforms:       platforms,
		TempDir:         tempDir,
		Resume:          resume,
		Keychain:        kc,
		Store:           store,
		DryRun:          dryRun,
		Output:          output,
		OutputPath:      outputPath,
		Remote:          remoteUploader,
		RemoteStream:    remoteStream,
		Created:         getFlagString(cmd, "created"),
		SelfExtract:     embedded.SelfExtract,
	}
	if err := backup.Validate(cfg); err != nil {
		return New(KindUsage, "", "%v", err)
	}

	// A runnable image is unpacked by a container runtime, which knows plain,
	// gzip and zstd layers only. "store" (what "none" became above) is a plain
	// tar layer and runs like the other two.
	if cfg.Runnable && (compression == "lz4" || compression == "xz") {
		return New(KindUsage, "", "--runnable=true non ammette il codec %q: usare --runnable=false", compression)
	}

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	prog := func(msg string) {
		if opts.Quiet {
			return
		}
		progress.WriteLine(cmd.ErrOrStderr(), msg)
	}
	cfg.Progress = prog
	cfg.Warn = func(msg string) { pr.Warnf("%s", msg) }

	res, err := backup.Run(ctx, cfg)
	if err != nil {
		return backupError(ctx, err)
	}

	if dryRun {
		if err := pr.Result(fmt.Sprintf("dry-run: %d file, %d byte, %d layer, %d chunk (nessuna scrittura)", res.Files, res.BytesRaw, res.Layers, res.Chunks)); err != nil {
			return New(KindGeneric, "", "%v", err)
		}
		return nil
	}
	if opts.JSON {
		return printerResult(pr, res)
	}
	return printerResult(pr, fmt.Sprintf("backup completato: %s\n  digest   %s\n  file     %d\n  byte raw %d\n  byte archiviati %d\n  layer    %d\n  chunk    %d\n  durata   %ds\n  saltati  %d (%d byte)",
		res.Ref, res.Digest, res.Files, res.BytesRaw, res.BytesStored, res.Layers, res.Chunks, res.DurationSeconds, res.SkippedBlobs, res.SkippedBytes)+
		recoveryInstructions(res.Ref, res.Encrypted, runnable))
}

func readDedupParams(cmd *cobra.Command) (chunk.CDCParams, error) {
	var p chunk.CDCParams
	for _, flag := range []struct {
		name string
		dst  *int64
	}{
		{"dedup-chunk-min", &p.Min},
		{"dedup-chunk-avg", &p.Avg},
		{"dedup-chunk-max", &p.Max},
	} {
		value := getFlagString(cmd, flag.name)
		if value == "" {
			continue
		}
		size, err := parseSize(value)
		if err != nil {
			return p, fmt.Errorf("--%s: %w", flag.name, err)
		}
		*flag.dst = size
	}
	if value := getFlagString(cmd, "dedup-polynomial"); value != "" {
		polynomial, err := strconv.ParseUint(value, 0, 64)
		if err != nil {
			return p, fmt.Errorf("--dedup-polynomial: %w", err)
		}
		p.Polynomial = polynomial
	}
	return p, nil
}

// backupError maps a failed backup.Run to the error the CLI reports. A kind
// already decided — by the CLI itself, the remote server or a sentinel
// ExitCodeFor knows — wins over the message heuristics, which only sort out
// what is left.
func backupError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return New(KindInterrupted, "", "backup interrotto")
	}
	var ce *Error
	if errors.As(err, &ce) {
		return err
	}
	if errors.Is(err, backup.ErrNoData) {
		return New(KindGeneric, "", "%v", err)
	}
	var remoteErr *backremote.Error
	if errors.As(err, &remoteErr) && remoteErr.Kind >= uint32(KindGeneric) && remoteErr.Kind <= uint32(KindInterrupted) {
		return New(Kind(remoteErr.Kind), remoteErr.Hint, "%s", remoteErr.Message)
	}
	if code := ExitCodeFor(err); code != int(KindGeneric) {
		return New(Kind(code), "", "%v", err)
	}
	if isNetworkErr(err) || strings.Contains(err.Error(), "registry") || strings.Contains(err.Error(), "push") {
		return New(KindNetwork, "", "%v", err)
	}
	return New(KindGeneric, "", "%v", err)
}

func isNetworkErr(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EHOSTUNREACH) ||
		strings.Contains(err.Error(), "SCHEME/HOST") ||
		strings.Contains(err.Error(), "connection refused")
}

// parseSize parses sizes like "512MiB", "1GiB", "1048576".
func parseSize(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	tests := []struct {
		suffix string
		mult   int64
	}{
		{"TiB", 1 << 40}, {"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10},
		{"KB", 1000}, {"MB", 1000 * 1000}, {"GB", 1000 * 1000 * 1000},
		{"K", 1 << 10}, {"M", 1 << 20}, {"G", 1 << 30}, {"T", 1 << 40},
		{"B", 1},
	}
	for _, u := range tests {
		if strings.HasSuffix(s, u.suffix) {
			num := strings.TrimSpace(strings.TrimSuffix(s, u.suffix))
			v, err := strconv.ParseInt(num, 10, 64)
			if err != nil || v < 0 || (u.mult != 0 && v > (1<<63-1)/u.mult) {
				return 0, fmt.Errorf("dimensione %q non valida", s)
			}
			return v * u.mult, nil
		}
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("dimensione %q non valida (es. 512MiB, 2GiB)", s)
	}
	return v, nil
}
