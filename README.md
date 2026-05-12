
# ASCII-Art-Color

A command-line program written in Go that renders text as ASCII art and applies terminal colors to the output using ANSI escape codes.

## How It Works

The program reads a banner file containing ASCII art templates for each printable character (ASCII 32–126). It maps each character to its 8-line ASCII representation and renders the input string by printing each character's art side by side, line by line. When a color flag is provided, it wraps the target characters in ANSI escape codes that the terminal interprets as color.

## Project Structure
```
ascii-art-color/
├── go.mod
├── main.go              ← entry point, argument parsing, render routing
├── banners/
│   ├── standard.txt     ← default banner
│   ├── shadow.txt
│   └── thinkertoy.txt
└── ascii/
├── ascii.go         ← ReadBanner, Render, RenderWithColor
├── color.go         ← color map, ANSI codes, RGB parser
└── ascii_test.go    ← unit tests
```

## Usage

```bash
go run . [OPTION] [STRING]
go run . --color=<color> "string"
go run . --color=<color> <substring> "string"
```

- `STRING` — the text to render (required)
- `--color=<color>` — the color to apply (optional)
- `<substring>` — the part of the string to color (optional, defaults to whole string)

## Examples

### No color — plain ASCII art
```bash
$ go run . "Hello"
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
```

### Color the whole string
```bash
$ go run . --color=red "Hello"
```
*(renders "Hello" entirely in red)*

### Color a substring only
```bash
$ go run . --color=red kit "a king kitten have kit"
```
*(only the occurrences of "kit" are colored red)*

### Using RGB notation
```bash
$ go run . "--color=rgb(255,165,0)" "Hello"
```
*(renders "Hello" in orange using 24-bit RGB)*

### With newline in input
```bash
$ go run . --color=blue "Hello\nWorld"
```
*(renders "Hello" and "World" on separate lines, both in blue)*

## Color Notations Supported

### Named ANSI Colors
```
| Color | Usage |
|---|---|
| black | `--color=black` |
| red | `--color=red` |
| green | `--color=green` |
| yellow | `--color=yellow` |
| blue | `--color=blue` |
| magenta | `--color=magenta` |
| cyan | `--color=cyan` |
| white | `--color=white` |
```

### Extended 256-Color Palette
```
| Color | Usage |
|---|---|
| orange | `--color=orange` |
| pink | `--color=pink` |
| purple | `--color=purple` |
| gold | `--color=gold` |
| silver | `--color=silver` |
| brown | `--color=brown` |
| lime | `--color=lime` |
| navy | `--color=navy` |
| teal | `--color=teal` |
| maroon | `--color=maroon` |
```
### 24-bit RGB Notation
Any RGB value can be passed directly:
```bash
$ go run . "--color=rgb(255,0,0)" "Hello"     # red
$ go run . "--color=rgb(0,255,0)" "Hello"     # green
$ go run . "--color=rgb(0,0,255)" "Hello"     # blue
$ go run . "--color=rgb(255,165,0)" "Hello"   # orange
$ go run . "--color=rgb(128,0,128)" "Hello"   # purple
```

## Edge Cases Handled
```bash
| Situation | Behavior |
|---|---|
| No arguments | prints usage message |
| Too many arguments (4+) | prints usage message |
| Wrong flag format e.g `-color` | prints usage message |
| Empty color value `--color=` | prints usage message |
| Empty input `""` | exits silently |
| Whitespace-only input | exits silently |
| Invalid color name | prints error message |
| Unsupported character e.g `🔥` | prints error message |
| Real newline in input | prints error message |
| Substring not found in string | renders plainly without color |
| Corrupted banner file | prints error message |
```
## Running Tests

From the project root:

```bash
go test ./ascii/ -v
```

Expected output — all 9 tests passing:
--- PASS: TestReadBannerStandard
--- PASS: TestReadBannerShadow
--- PASS: TestReadBannerThinkertoy
--- PASS: TestReadBannerInvalid
--- PASS: TestGetColorValid
--- PASS: TestGetColorInvalid
--- PASS: TestRenderWithColorNoSubstring
--- PASS: TestRenderWithColorSubstring
--- PASS: TestRenderWithColorInvalidColor
PASS

## Allowed Packages

Only standard Go packages are used:
- `fmt`
- `os`
- `strings`

## Authors

- **Obodo Richard** https://acad.learn2earn.ng/git/robodo — Developer
- **Aridegbe Mukaram** https://acad.learn2earn.ng/git/maridegb — Tester
- **Morideeya Akinwande** https://acad.learn2earn.ng/git/makinwan — Contributor
