# pkm-scripts

`pkm-scripts` is a Go CLI that prints Pokemon sprite art in the terminal using embedded ANSI colorscripts. It includes a generator that scrapes sprite metadata from PokemonDB, downloads sprite PNGs, converts them into compressed colorscripts, and builds an embedded SQLite lookup database for the runtime CLI.

## Requirements

- Go 1.26.4 or newer
- `make`
- Network access to PokemonDB

## Build

Build the project, including generated metadata, images, colorscripts, and the CLI binary:

```sh
git clone https://github.com/likelikeslike/pkm-scripts.git
cd pkm-scripts
make build
```

The binary is written to `build/pkm-scripts`.

Install the CLI into `~/.local/bin`:

```sh
make install
```

Uninstall:

```sh
make uninstall
```

## Usage

Show a specific Pokemon:

```sh
pkm-scripts --name pikachu
```

Show a shiny sprite when available:

```sh
pkm-scripts --name charizard --shiny
```

Show a random Pokemon:

```sh
pkm-scripts --random
```

Show a random normal-only sprite:

```sh
pkm-scripts --random --no-shiny
```

List all known Pokemon names:

```sh
pkm-scripts --list
```

List available variants for one Pokemon:

```sh
pkm-scripts --name pikachu --list
```

List games globally or for one Pokemon:

```sh
pkm-scripts --games
pkm-scripts --name pikachu --games
```

Select a game and form:

```sh
pkm-scripts --name pikachu --game go --form red-party-hat
```

Display selected sprite metadata before the art:

```sh
pkm-scripts --name pikachu --info
```

Suppress the displayed Pokemon name:

```sh
pkm-scripts --random --no-name
```

Exclude games from lookup or random selection:

```sh
pkm-scripts --random --exclude-games yellow,gold,red-blue
```

## Credits

- This project was inspired by [pokemon-colorscripts](https://gitlab.com/phoneybadger/pokemon-colorscripts)
- All the pokemon designs, names, branding etc. are trademarks of [The Pokémon Company](https://pokemon.com/)
- All sprite metadata and images are collected form [PokemonDB](http://pokemondb.net/)

## License

MIT License
