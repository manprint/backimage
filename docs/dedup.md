# Deduplica incrementale

`backimage backup --dedup` rende economico il backup successivo di dati quasi
immutati. Rimane un'immagine OCI valida: la deduplica è quindi a granularità di
**layer**, non di singolo chunk.

## Come funziona

1. Lo stream tar usa chunking CDC Rabin con parametri riproducibili: minimo
   1 MiB, media 4 MiB, massimo 16 MiB e polinomio `0x3DA3358B4DC173`.
2. I layer si chiudono con un predicato sul digest dei chunk (target predefinito
   64 MiB nella CLI dedup, minimo 1/4 e massimo 4×). Un inserimento non sposta
   tutti i confini successivi come farebbe una soglia fissa.
3. Se la cifratura è attiva, il client riapre `keys.pass.age` o `keys.age` del
   backup più recente usando la passphrase o `--age-identity`; riusa quella
   chiave soltanto se era già in modalità convergente **e** se il backup
   precedente dichiara `encryption.envelopeVersion: 2`. Una chiave che ha
   sigillato con la derivazione nonce precedente alla 0.2.4 è considerata
   bruciata (vedi [security.md](security.md)): viene generata una chiave nuova e
   il backup ricarica tutti i blob **una volta sola**, poi la deduplica riprende
   normalmente. Il messaggio di progresso lo dice esplicitamente.
4. Il livello di compressione viene ereditato dal backup di riferimento quando
   non è stato indicato con `--compression-level`. Un chunk si deduplica solo se
   comprime negli **stessi byte**, e il livello lo decide quanto il codec: un
   default che si muove fra due release ricodificherebbe ogni chunk azzerando la
   dedup senza alcun segnale. Se codec o livello effettivi differiscono da quelli
   del backup precedente, il backup lo segnala; il codec viene segnalato e non
   adottato, perché adottarlo potrebbe tirare dentro `xz` o `lz4` che
   un'immagine eseguibile rifiuta.
5. Il registry riceve `HEAD` per ogni blob: i layer con digest già presenti non
   vengono caricati. L'output JSON riporta `skippedBlobs`, `skippedBytes` e
   `uploadedBytes`.

## Determinismo della compressione

La dedup poggia su un'assunzione non ovvia: lo stesso chunk, con lo stesso codec
e lo stesso livello, deve produrre gli stessi byte su qualunque macchina. Se non
è così il digest del blob cambia, il registry vede un layer nuovo e il tasso di
riuso crolla **in silenzio**.

Lo zstd è configurato con `WithEncoderConcurrency(min(GOMAXPROCS,4))`, quindi il
numero di worker varia con la macchina e con il carico. È stato misurato che
`klauspost/compress` mantiene l'output indipendente da quel valore, perciò la
parallelizzazione resta: `TestZstdOutputIndependentOfWorkerCount` in
`pkg/compress` lo blocca, così un eventuale cambiamento della libreria fa
fallire un test invece di degradare la dedup senza avvisare.
`TestCodecOutputIsReproducible` verifica la riproducibilità su tutti i codec e
livelli.

Resta un fattore fuori dal controllo del tool: un aggiornamento del compressore
può cambiare l'output a parità di livello, perché le librerie di compressione non
garantiscono stabilità dei byte fra versioni. In quel caso il primo backup dopo
l'aggiornamento ricarica i blob una volta, poi la dedup riprende. Il cambiamento
non passa inosservato: `TestCodecOutputMatchesThePinnedDigests` (`pkg/compress`)
fissa il digest dell'output di ogni codec, al livello minimo, predefinito e
massimo, su vettori di 4 KiB e 1 MiB, e fallisce stampando il valore nuovo. Un aggiornamento che lo fa fallire
va annunciato nel changelog insieme al ricaricamento che comporta: è successo con
`klauspost/compress` v1.20.3, il cui zstd produce altri byte dalla v1.19.2 sui
vettori da 1 MiB, e ancora con v1.20.4, che cambia gzip ai livelli 1, 6 e 9 sui
vettori da 4 KiB e 1 MiB, e con v1.20.5, che cambia zstd ai livelli 1, 2 e 4 e
gzip al livello 9 sul vettore testuale da 1 MiB. Con v1.21.0 cambia zstd al
livello 4 sui due vettori testuali: i chunk interessati possono essere ricaricati
una volta; client e server v2 con versioni miste possono ricaricarli a ogni
cambio di produttore. `TestGoldenPinsMatchDependencyVersion` lega quei pin
alla versione esatta del modulo: un bump senza aggiornare pin e changelog fa
fallire il test anche se i digest non si muovono.

I parametri CDC sono nell'`manifest.json` (`chunking.minChunkBytes`,
`targetChunkBytes`, `maxChunkBytes`, `polynomial`). Un nuovo `--dedup` li
eredita dal backup più recente del repository. Le opzioni avanzate
`--dedup-chunk-min`, `--dedup-chunk-avg`, `--dedup-chunk-max` e
`--dedup-polynomial` li forzano; se differiscono, il programma avvisa che non
ci sarà deduplica con i backup precedenti.

Il limite OCI di 118 data layer resta invalicabile. A 110 layer il client passa
a un confine fisso per i rimanenti, registra un warning e scrive
`chunking.boundaryFallback: true` nel manifest.

## Uso

```sh
backimage backup ./tree --repo localhost:5000/acme/data --tag t1 --dedup \
  --passphrase-file ./backup.pass
backimage backup ./tree --repo localhost:5000/acme/data --tag t2 --dedup \
  --passphrase-file ./backup.pass
```

Per backup protetti solo con recipient age, il secondo comando deve poter
aprire il vecchio keyfile:

```sh
backimage backup ./tree --repo registry.example/acme/data --tag t2 --dedup \
  --recipient age1... --age-identity ./age-identity.txt
```

Con `--no-encrypt --dedup` non esistono chiavi o nonce: CDC e layer
content-defined restano attivi.

### Quando la chiave non viene riusata

Il riuso della chiave è deciso dall'**attestazione** dentro il materiale
avvolto da age, non dal manifest pubblico: `envelopeVersion`, `nonceMode` e
`reuse` viaggiano dentro l'involucro e nessuna riscrittura di `manifest.json`
li può contraddire. La corsa rifiuta di riusare la chiave, lo dice e ne
dichiara il costo, in quattro casi:

- il backup precedente è stato scritto prima della 0.5.0 e la sua chiave non
  attesta nulla;
- attesta un'altra versione dell'envelope (in entrambe le direzioni);
- attesta un'altra modalità nonce, per esempio un backup senza `--dedup`;
- è stato chiesto `--rotate-key`.

**Costo, misurato** (`TestRotationCostsOneFullReupload`, 8 MiB incomprimibili):
il primo backup carica 8 402 162 byte; il secondo con la stessa chiave ne
carica 9 091 e ne salta 8 393 071; quello che rigenera la chiave torna a
caricarne 8 402 935; il successivo ne carica di nuovo 9 200. Un ricaricamento
completo, una volta sola, poi la deduplica riprende come prima.

```sh
backimage backup ./tree --repo registry.example/acme/data --tag t3 --dedup \
  --rotate-key --passphrase-file ./backup.pass
```

Per misurare i blob condivisi già raggiungibili dai tag:

```sh
backimage repo stats localhost:5000/acme/data
```

Il comando riporta blob unici, byte effettivamente occupati e byte referenziati
dai tag, senza scaricare i payload dei layer.

## Limiti e sicurezza

La deduplica può rivelare che due backup condividono contenuti; leggere la
sezione dedicata in [security.md](security.md). Non è un confronto onesto con
restic o kopia: loro deduplicano i blocchi nel proprio repository, mentre
backimage conserva layer tar eseguibili da Docker e beneficia della deduplica
per digest offerta dal registry.

La campagna formale da 4 GiB con modifica distribuita dell'1% è descritta in
`test/e2e/phase_10.sh`; il suo criterio è upload del secondo backup sotto il
25% del primo. Non pubblicare percentuali diverse finché quella campagna non è
stata eseguita sull'ambiente di riferimento.
