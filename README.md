[![CI](https://github.com/jcstr/squeaky/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/jcstr/squeaky/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/jcstr/squeaky)](https://goreportcard.com/report/github.com/jcstr/squeaky)
![AUR Version](https://img.shields.io/aur/version/squeaky)

```
 ▄▄▄▄  ▄▄▄  ▄▄ ▄▄ ▄▄▄▄▄  ▄▄▄  ▄▄ ▄▄ ▄▄ ▄▄
███▄▄ ██▀██ ██ ██ ██▄▄  ██▀██ ██▄█▀ ▀███▀
▄▄██▀ ▀███▀ ▀███▀ ██▄▄▄ ██▀██ ██ ██   █
         ▀▀
```

## Keep your Linux system clean.

Squeaky finds and removes stale package caches, orphaned packages, old journal logs, and crusty temp files on Arch Linux and Debian-based distros — safely, with a dry-run-first approach.

## Features

- **Package Cache** — removes old pacman package versions on Arch (`paccache`, keeps last 2 by default) or cached `.deb` packages on Debian/Ubuntu (`apt-get autoclean` / `clean`)
- **Orphaned Packages** — detects and removes packages no longer needed as dependencies (`pacman -Qdtq` / `apt-get autoremove`)
- **User Cache** — cleans `~/.cache` files older than 30 days
- **Journal Logs** — vacuums systemd journal logs older than 2 weeks
- **Temp Files** — removes stale `/tmp` files older than 7 days
- **Dry-run by default** — always shows what would be cleaned before doing anything
- **Configurable** — customize thresholds via YAML config file

## Install

### From source

```bash
git clone https://github.com/jcstr/squeaky.git
cd squeaky
make build
sudo make install
```

### From AUR

```
paru -S squeaky
```

## Usage

```bash
# See what would be cleaned (dry-run, safe)
squeaky dry

# Actually clean
squeaky clean

# Skip specific cleaners
squeaky clean --skip "Pacman Cache,Journal Logs"

# Verbose output (show individual files)
squeaky dry -v

# Use custom config
squeaky dry --config ~/my-squeaky.yaml
```

![image](https://i.imgur.com/Gofjg3J.png)


## Configuration

Copy the example config:

```bash
mkdir -p ~/.config/squeaky
cp squeaky.example.yaml ~/.config/squeaky/squeaky.yaml
```

See [`squeaky.example.yaml`](squeaky.example.yaml) for all options.

## Requirements

- **Arch Linux** (or derivatives): `pacman-contrib` (for `paccache`)
- **Debian / Ubuntu** (or derivatives): `apt-get`
- `sudo` (for system-level cleanup)

## License

MIT
