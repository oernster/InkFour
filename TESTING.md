# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no device, no disk and no clock |
| `internal/infrastructure` | none | it joins the shared stores to the app; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images in `tests/fit`, the run by `tests/run` and by the shared `ui/gameloop` tests |

## What each suite proves

`internal/domain/four`: the worked games of REQUIREMENTS.md, each kind of refusal, the number of windows and of positions after
each move. The board of bits agrees with the plain one over every position of 4 x 4 and over games of chance on every size.

`internal/domain/search`: positions whose end is known; the search against trying everything on 4 x 4 and 5 x 3; mirror images;
what each level takes and holds; a budget that runs out, down to none at all; a table too small to hold what is met.

`internal/application`: every page and every act on it through the desk, over stores in memory with a clock that a test moves. A
drop, its refusals, taking back, trying, clocks, time running out, a match, the figures, the list with each of its choices, answers of the
computer that come late or fail.

`internal/application/versus`: a few games between the levels.

`internal/infrastructure/kept`: the app ended after every kind of action and opened again; damaged files set aside; the files of every
release so far opened; a log that names nobody.

`internal/ui/look`: counters and empty places told apart by grey alone; a picture that is missing; every picture in SOURCES.md with its
checksum.

`tests/run`: the whole app on a fake screen, a drop with its two taps and the computer's answer. Turns, the pen, the clock's pace and a
search that fails are proved by the shared `ui/gameloop` tests, on a small game made up for them.

`tests/fit`: every kind of page in both layouts is held to its golden image, with no word cut and every place that answers large enough
for a finger and clear of the others; the whole of a column answers at every size.

`tests/structural` runs the shared guards over this tree and three of its own: no trade name, no network, one source of
"proven". Each guard is proved by a planted violation.

## What the tests never do

They never reach the network, the tablet or the wall clock. They do not say how a level fares against a person.

How the colours, the woods and the text read on the panel is checked by hand on a real tablet.

## Long runs by hand

These take minutes. The first compares the two boards over a million games a size and the search with trying everything over every
position of the two small boards. The second plays each level against the one below it. The third solves the empty board of each
size for as long as it is given and says what came of it:

```powershell
go test ./internal/domain/four ./internal/domain/search -long -timeout 30m
```

```powershell
go run ./cmd/strength -games 200
```

```powershell
go run ./cmd/strength -known 1m
```

## Golden images

A deliberate change to a page is drawn again with `-update`, then each image
in `tests/fit/testdata` is looked at before it is kept. They are a fifth of the page's size.

```powershell
go test ./tests/fit/ -update
```

## Timing on the tablet

`tests/speed` times each page and a move of each level. It holds no checks: read the times against the
NFR-SPEED lines of REQUIREMENTS.md. Close every other app first. Now and then the tablet runs up to five times slower for two or three
seconds, whatever it is asked, so run it several times and tell a slow moment from a slow page.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestWorkedGames ./internal/domain/four/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
