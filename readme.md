# tetris-go

a tetris clone written in go, using raylib (via raylib-go) for drawing and input.

## about the game

the game follows the classic tetris rules:

- seven different tetrominoes (i, j, l, o/square, s, t, z) fall one at a time into a 10 by 20 grid.
- pieces are dealt from a 7-bag, so every piece shows up once before any piece repeats.
- when a piece lands, it locks into the grid and the next piece appears.
- when a horizontal row is completely filled, it is cleared, and everything above it drops down.
- clearing 1, 2, 3 or 4 rows at once scores 100, 300, 500 or 800 points, multiplied by the current level.
- every 10 cleared lines raises the level by one, and each level makes pieces fall faster.

the side panel shows:

- **next**: the piece that will spawn after the current one.
- **hold**: a piece you have saved for later.
- **score**, **lines** and **level**: your progress.

a faint ghost outline shows where the current piece will land if you drop it straight down.

## how to play

| key                  | action                                      |
|----------------------|---------------------------------------------|
| left arrow           | move the piece left (hold to repeat)        |
| right arrow          | move the piece right (hold to repeat)       |
| down arrow           | soft drop: move the piece down one row      |
| up arrow             | rotate the piece clockwise                  |
| c or left shift      | hold: swap the current piece with the hold slot |

notes:

- you can only use hold once per piece. after it is used, it becomes available again when the next piece spawns.
- rotation tries a few small sideways shifts (wall kicks) before giving up, so pieces can rotate near walls.
- gravity runs on its own timer, so the piece keeps falling even if you do nothing.

## prerequisites

- go. the version required is listed at the top of `go.mod`, and the project uses the `go` directive in that file.
- a c compiler and the system libraries that raylib needs, because raylib-go uses cgo.

on debian or ubuntu, you can install the dependencies with:

```
sudo apt install build-essential libgl1-mesa-dev libx11-dev libxrandr-dev libxinerama-dev libxcursor-dev libxi-dev libasound2-dev
```

on macos, install the xcode command line tools with `xcode-select --install`. on windows, install a gcc toolchain such as mingw-w64 and make sure it is on your path.

for the full list of platform requirements, see the raylib-go documentation: https://github.com/gen2brain/raylib-go

## how to run

clone the repository and move into the project folder:

```
git clone https://github.com/joseCarlosAndrade/tetris-go.git
cd tetris-go
```

download the go dependencies:

```
go mod download
```

run the game:

```
go run .
```

to build a binary instead, run:

```
go build -o tetris-go .
./tetris-go
```

to check that the code compiles without running it, run:

```
go vet ./...
```

## project layout

- `main.go`: entry point. creates the screen and starts the game loop.
- `screen/`: window setup, input polling and all drawing code.
- `engine/`: game state and rules: gravity, collision, locking, line clearing, scoring, hold and level progression.
- `pieces/`: the seven tetrominoes, their rotation states, the 7-bag randomizer, and the grid container.
- `utils/`: small helper functions.
