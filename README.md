# poker-cli

A vibe-coded No-Limit Hold'em GTO (Game Theory Optimal) strategy CLI. Two agents (1x engineer, 1x product manager) runs in a container while following instructions in `CLAUDE.md`.

## Build

Requires Go 1.22+.

```bash
go build -o bin/poker-cli ./src/
```

## Run

```bash
./bin/poker-cli
```
## Usage

The CLI walks you through a hand interactively:

### Example session

```
$ ./bin/poker-cli

  What is your position? (UTG/HJ/CO/BTN/SB/BB): BTN
  UTG action: Raise 3
  HJ action: Fold
  CO action: Fold

  Choose (1/2/3): 1

  BTN Equity-Based Range (Facing Raise)
  ──────────────────────────────────────────────────────────
       A   K   Q   J   T   9   8   7   6   5   4   3   2
  ──────────────────────────────────────────────────────────
   A  AA  AKs AQs AJs ATs A9s A8s A7s A6s A5s A4s A3s A2s
   K  AKo KK  KQs KJs KTs K9s K8s ...
   ...
```

A breakdown table below the chart shows mixed-frequency hands with exact percentages.

## Tests

```bash
go test ./src/poker/ -count=1
```

