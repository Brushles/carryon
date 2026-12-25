<p align="center"><img src="ui/icon.svg" width="88" alt=""></p>
<h1 align="center">CarryOn</h1>
<p align="center">Carries installed Steam games between computers on a USB stick or disk, without downloading them again.<br><a href="README.pl.md">Polski</a></p>

![Choosing games and drives](docs/send-en.png)

**[Download CarryOn.exe](https://github.com/antek197810-web/carryon/releases)** · For Epic Games there is [Epic Carry On](https://github.com/antek197810-web/epic-carry-on).

<!-- why -->
## Why it exists

I have two gaming computers, and Steam makes me download the same game on each of them. With titles of 100–170 GB that means hours of waiting and a busy connection, although the files are already on the computer next to it. Copying the folder is not enough, because the launcher doesn't know the game is installed. CarryOn does all of it for you: it packs, checks, unpacks and adds the game to the library.

## How much time it saves

A real example: **Forza Horizon 6 (167 GB) copies in about 8 minutes with a fast SATA SSD connected over USB**, which is about 350 MB/s. Downloading it takes:

- 1 Gb/s: 167,000 MB ÷ 117.5 MB/s ≈ 1,420 s ≈ **24 minutes**, if the line and the server run at full speed all the time,
- 300 Mb/s: **1 h 19 min**,
- 100 Mb/s: **3 h 57 min**.

| Game | Size | 100 Mb/s line | 300 Mb/s line | 1 Gb/s line | **SATA SSD over USB, one copy** |
|---|---:|---:|---:|---:|---:|
| Forza Horizon 6 | 167 GB | 3 h 57 min | 1 h 19 min | 24 min | **8 min** |
| Red Dead Redemption 2 | 150 GB | 3 h 33 min | 1 h 11 min | 21 min | **7 min** |
| Baldur's Gate 3 | 150 GB | 3 h 33 min | 1 h 11 min | 21 min | **7 min** |
| Black Myth: Wukong | 130 GB | 3 h 04 min | 1 h 01 min | 18 min | **6 min** |
| Grand Theft Auto V Enhanced | 105 GB | 2 h 29 min | 50 min | 15 min | **5 min** |
| Monster Hunter Wilds | 75 GB | 1 h 46 min | 35 min | 11 min | **4 min** |
| Cyberpunk 2077 | 70 GB | 1 h 39 min | 33 min | 10 min | **3 min** |

Moving a game takes **two copies**, onto the drive and off it, so about 16 minutes for Forza. Verification after copying, if left on, reads the drive once more. Every further computer needs just one copy. You gain the most with a slower line, a data cap or several computers.

<sub>The table is calculated, not measured. Only the Forza time is a measurement; the rest of the USB column assumes the same speed. Internet lines are taken at 94% of their rated speed. Sizes are the storage requirements on the games' Steam pages. Launchers download compressed data, so a download can be shorter than the size suggests.</sub>

## What USB speed depends on

The slowest link decides: source disk → controller in the drive → port and cable → target disk. The controller (bridge) is the chip in the enclosure or adapter that translates USB to SATA or NVMe.

| Connection | Example controllers | Real speed | 167 GB |
|---|---|---:|---:|
| USB 2.0 (port or cable) | any | 35–40 MB/s | 1 h 10 min – 1 h 20 min |
| Cheap USB 3 stick | basic flash controller | often writes at 20–100 MB/s | 28 min – 2 h 19 min |
| USB 5 Gb/s + SATA SSD | ASM1153E, JMS578 | 350–450 MB/s | 6–8 min |
| USB 10 Gb/s + SATA SSD | ASM235CM, JMS580 | about 500 MB/s, the SATA limit | about 6 min |
| USB 10 Gb/s + NVMe SSD | RTL9210B, ASM2362, JMS583 | about 1000 MB/s | about 3 min |
| USB 20 Gb/s + NVMe SSD | ASM2364 | about 2000 MB/s | about 1.5 min |

- **The port is a limit, too.** A 10 Gb/s controller in a 5 Gb/s port runs at 5 Gb/s.
- **UASP is faster than the old BOT mode**: about 400 instead of 350 MB/s on USB 5 Gb/s. The controller, the port and the system (Windows 8 or newer) all have to support it.
- **Sticks slow down along the way.** They have a small fast buffer, and writing gets much slower once it is full. An SSD is the better choice for games.
- **Heat.** Small NVMe enclosures can overheat and slow down during long copies.
- **When USB beats the internet**, counting both copies: above about 25 MB/s against a 100 Mb/s line, 70 MB/s against 300 Mb/s and 235 MB/s against 1 Gb/s.

<sub>Sources: [Forza Horizon 6](https://unplayed.gg/blog/forza-horizon-6-system-requirements), [other games](https://datacenterdisk.com/steam-machine-ssd/how-much-storage), [USB speed classes](https://www.anandtech.com/show/16942), [USB 2.0](https://linux-sunxi.org/USB/UAS), [UASP and BOT](https://industrialmonitordirect.com/blogs/knowledgebase/usb-30-vs-esata-external-hdd-interface-selection-guide). The figures for cheap sticks are rough.</sub>

<!-- /why -->

## What it does

- Finds Steam and all its libraries by itself.
- Splits a game across two or more drives when it doesn't fit on one. Single huge files are split too.
- Drives can be plugged in together or one after another. Even one stick will do, making several trips.
- On the other computer it unpacks the game with its manifest, closes Steam, adds the game to the library and starts Steam again.
- Shows progress, speed (in Mb/s or MB/s), time left and the names of files as they go by. Can be paused and resumed.
- After copying, reads the drive back and compares it with the game files byte by byte, before you unplug it. This also catches sticks with a faked capacity. Press **Verify** to check a package again at any time.
- Checks a checksum for every block during install. An interrupted install never leaves a broken game behind.
- One `.exe` (about 9 MB), no installer. Works with FAT32, exFAT and NTFS.

![Copy progress](docs/copy-en.png)

## How to use it

1. **First computer:** start `CarryOn.exe`, select games and drives, press **Copy to drive**.
2. **Second computer:** plug the drive in and start `CarryOn.exe` from the `CarryOn` folder on it.
3. Open **From drive** and press **Install**.

Requirements: 64-bit Windows 10 or 11, with Steam on both computers.

The program is not code-signed, so Windows SmartScreen may warn you on first start: *More info → Run anyway*. Every release comes with its SHA-256 checksum.

## Good to know

- CarryOn copies files, not licences. The account on the second computer has to own the game (or have it through Steam Families).
- If the game was updated since you copied it, Steam downloads the difference. It may also fetch shared components such as DirectX.
- Not included: saves kept outside the game folder (Steam Cloud usually covers those) and Workshop content.
- The original on the first computer is only read. CarryOn never changes or deletes it.
- If the game is already installed on the second computer, files with the same names are replaced and extra ones (such as mods) stay. Replaced files up to 32 MB that differed from the new ones go to `steamapps\carryon-backup`. If replacing fails, the previous version comes back, even after a power cut.
- Links (junctions, symlinks) inside the game folder are skipped, and the program tells you so.

## Building

All you need is [Go](https://go.dev) 1.25 or newer:

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=1.0.0" -o CarryOn.exe .
```

Pushing a tag such as `v1.0.0` makes GitHub Actions build the program and publish a release. The package format is described in [internal/pack/format.go](internal/pack/format.go).

To preview the interface on Linux or macOS, point `CARRYON_STEAM` at a Steam folder and `CARRYON_DRIVES` at a folder whose subfolders act as USB drives, then `go run .` and open the printed address.

## License

[GPL-3.0-or-later](LICENSE). Licenses of the libraries used: [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt).

An independent project, not affiliated with Valve. Steam is a trademark of Valve Corporation. The Motiva Sans font is not part of the program: CarryOn uses the copy that the installed Steam client already has, and Segoe UI when there is none. The games in the screenshots are made up.
