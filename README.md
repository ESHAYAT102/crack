# crack

Generates a wordlist by pairing every line of an input file with every other line (and their uppercase variants).

## Before you start

- Only use the output to test accounts and systems you own or have written
  permission to test.
- Keep real passwords out of commits, issues, and screenshots. Use made-up words
  in examples, and delete input and output files when finished.

## Usage

```
go run . -i passwords.txt -o list.txt
```

| Flag | Default      | Description           |
|------|--------------|-----------------------|
| `-i` | *(required)* | Input password file   |
| `-o` | `list.txt`   | Output wordlist file  |

Every word (plus its UPPERCASE variant) is paired with every other word, including itself — `4 × N²` lines total.

## Build

```
go build -o crack .
```
