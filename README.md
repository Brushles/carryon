<p align="center"><img src="ui/steam/icon.svg" width="88" alt=""></p>
<h1 align="center">CarryOn</h1>
<p align="center">Carries installed games from Steam and Epic Games between computers on a USB drive, without downloading them again.</p>
<p align="center"><b><a href="https://github.com/Brushles/carryon/releases">⬇ Download CarryOn.exe</a></b> · <a href="README.pl.md">Polski</a></p>

![Steam mode](docs/steam.png)

## Why it exists

Friend also bought that game buy has slow ahhh Ethernet? Just hand him a drive and **CarryOn** App. Copying the folder is not enough, because the launcher doesn't know the game is installed. CarryOn copies the files, checks them and adds the game to the library.

## How much time it saves

**Forza Horizon 6 (167 GB) copies in about 8 minutes with a SATA SSD on USB.** Downloading it takes about 24 minutes at 1 Gb/s and almost 4 hours at 100 Mb/s.

| Game | Size | 🔌 USB drive (3,2-4 Gb/s) | 🌐 1 Gb/s | 🌐 300 Mb/s | 🌐 100 Mb/s |
|:--|--:|--:|--:|--:|--:|
| Forza Horizon 6 | 167 GB | **8 min** | 24 min | 1 h 20 | 3 h 55 |
| Call of Duty: Black Ops 7 | 161 GB | **8 min** | 23 min | 1 h 15 | 3 h 50 |
| Baldur's Gate 3 | 150 GB | **7 min** | 21 min | 1 h 10 | 3 h 35 |
| Red Dead Redemption 2 | 150 GB | **7 min** | 21 min | 1 h 10 | 3 h 35 |
| Black Myth: Wukong | 130 GB | **6 min** | 18 min | 1 h | 3 h 05 |
| GTA V Enhanced | 105 GB | **5 min** | 15 min | 50 min | 2 h 30 |
| Counter-Strike 2 | 85 GB | **4 min** | 12 min | 40 min | 2 h |
| Hogwarts Legacy | 85 GB | **4 min** | 12 min | 40 min | 2 h |
| Monster Hunter Wilds | 75 GB | **4 min** | 11 min | 35 min | 1 h 45 |
| Cyberpunk 2077 | 70 GB | **3 min** | 10 min | 33 min | 1 h 40 |
| Elden Ring | 60 GB | **3 min** | 9 min | 28 min | 1 h 25 |

Table defines downloading speeds **from** disk such as USB drive. Download/Upload speeds may vary on external drive controller 

The slowest part sets the speed: the controller in the drive, the USB port or the disk in the computer. An SSD or high-end usb sticks on USB 3 works best. Cheap sticks and USB 2.0 ports are much slower.

<sub>Only the Forza Horizon 6 (160GB) time is measured (about 350 MB/s), the rest is calculated. Internet lines are taken at 94% of their speed. Sizes are the space publishers ask for ([1](https://pcrunit.com/guides/do-you-need-an-ssd-for-gaming/), [2](https://datacenterdisk.com/steam-machine-ssd/how-much-storage), [3](https://gamingnation.in/best-pc-games-under-100gb/), [4](https://nexreview.com/game-size/)); the download itself may be smaller.</sub>

## Steam and Epic Games in one

The program starts in Steam mode. The **Switch to Epic Games** button at the top changes the store and the look. Games from both stores fit on one drive. When you delete the last one, the program goes too.

![Epic Games mode](docs/epic.png)

## How to use it

1. **First computer:** start `CarryOn.exe`, select games and a drive, press **Copy to drive**.
2. **Second computer:** start `CarryOn.exe` from the `CarryOn` folder on the drive.
3. Open **From drive** and press **Install**.

You need 64-bit Windows 10 or 11 and Steam or the Epic Games Launcher on both computers. The program is not code-signed, so Windows may warn you: *More info → Run anyway*.

## Good to know

- The account on the second computer has to own the game. The program copies files, not licences.
- Game too big for one drive? It is split across several.
- After copying, files are compared byte by byte. The original is never changed.
- Saves kept outside the game folder (usually in Steam Cloud) and Workshop content are not included.
- If the game was updated in the meantime, the launcher downloads only the difference.

<details>
<summary><b>Technical details and building</b></summary>

- The program finds Steam, the Epic Games Launcher and their libraries by itself.
- If the game is already on the second computer, files with the same names are replaced and mods stay. Changed files up to 32 MB go to `steamapps\carryon-backup`, for Epic games to `epic-carry-on-backup` next to the games.
- Every block has a checksum, and an interrupted install never leaves a broken game behind.
- Links (junctions, symlinks) inside the game folder are skipped, and the program tells you so.
- Works with FAT32, exFAT and NTFS.

All you need to build it is [Go](https://go.dev) 1.25 or newer:

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=2.0.4" -o CarryOn.exe .
```

The package formats are described in [steampack/format.go](internal/steampack/format.go) and [epicpack/format.go](internal/epicpack/format.go). Packages made with CarryOn 1.x and Epic Carry On 1.0 still work. To preview the interface on Linux or macOS, point `CARRYON_STEAM` at a Steam folder, `CARRYON_EPIC` at a folder with `installations.jsonl`, and `CARRYON_DRIVES` at a folder whose subfolders act as USB drives, then `go run .` and open the printed address.

</details>

---

License: [GPL-3.0-or-later](LICENSE) · [Licenses of the libraries](THIRD-PARTY-LICENSES.txt)

<sub>An independent project, not affiliated with Valve or Epic Games. Steam is a trademark of Valve Corporation, Epic Games is a trademark of Epic Games, Inc. Game covers belong to their publishers. The Motiva Sans font is not part of the program; the copy from the installed Steam client is used.</sub>
