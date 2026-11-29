# TinyGo Arduino Projects

Small TinyGo examples for Arduino. This repository contains:

- `ch1/hello-world` — prints `Hello World` when run on the computer.
- `ch1/hello-world-of-things` — blinks the board LED (ON 5 seconds, OFF 5 seconds).
- `output/` — generated build files.

## Requirements

- Go
- TinyGo

## Build firmware for Velxio

To run this project in **Velxio**, you must first convert the TinyGo program into an Arduino firmware file named `firmware.elf`. From the project root, run:

```sh
tinygo build -target=arduino -o firmware.elf ./ch1/hello-world-of-things/main.go
```

What the command does:

- `tinygo build` — compiles the TinyGo program.
- `-target=arduino` — builds for an Arduino board instead of your computer.
- `-o firmware.elf` — writes the compiled firmware to `firmware.elf`, the file Velxio loads.
- `./ch1/hello-world-of-things/main.go` — the source program that blinks the LED.

To keep all generated files in the `output/` folder, use:

```sh
tinygo build -target=arduino -o output/firmware.elf ./ch1/hello-world-of-things/main.go
```

## Run in Velxio

1. Run the build command above to generate `firmware.elf`.
2. Open your Arduino project in Velxio and load the generated `firmware.elf`.
3. Start the simulation. The board LED will turn OFF for 5 seconds, then ON for 5 seconds, repeatedly (see `ch1/hello-world-of-things/main.go`).

## Run on the computer (no board)

The first example does not need a board or firmware:

```sh
go run ./ch1/hello-world/main.go
```

## Troubleshooting

- Run commands from the project root so the path `./ch1/hello-world-of-things/main.go` is found.
- If `tinygo` is not found, install TinyGo and make sure it is in your `PATH`.
- Rebuild `firmware.elf` after every change to `main.go` before running again in Velxio.
