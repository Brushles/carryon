<p align="center"><img src="ui/steam/icon.svg" width="88" alt=""></p>
<h1 align="center">CarryOn</h1>
<p align="center">Przenosi zainstalowane gry ze Steam i Epic Games między komputerami na dysku USB, bez pobierania ich od nowa.</p>
<p align="center"><b><a href="https://github.com/antek197810-web/carryon/releases">⬇ Pobierz CarryOn.exe</a></b> · <a href="README.md">English</a></p>

![Tryb Steam](docs/steam.png)

## Dlaczego powstał

Mam dwa komputery do grania i nie chcę pobierać każdej gry dwa razy. Samo skopiowanie folderu nie wystarcza, bo launcher nie wie, że gra jest zainstalowana. CarryOn kopiuje pliki, sprawdza je i dodaje grę do biblioteki.

## Ile czasu oszczędza

**Forza Horizon 6 (167 GB) kopiuje się z dysku SSD SATA na USB w ok. 8 minut.** Pobieranie przez internet 1 Gb/s trwa ok. 24 minut, a przez 100 Mb/s prawie 4 godziny.

| Gra | Rozmiar | 🔌 Dysk USB | 🌐 1 Gb/s | 🌐 300 Mb/s | 🌐 100 Mb/s |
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

Czas USB dotyczy jednego kopiowania. Całe przeniesienie to dwa: na dysk i z dysku.

Prędkość zależy od najwolniejszego elementu: kontrolera w nośniku, portu USB albo dysku w komputerze. Najlepiej sprawdza się SSD na USB 3. Tani pendrive i port USB 2.0 są dużo wolniejsze.

<sub>Zmierzony jest tylko czas Forzy (ok. 350 MB/s), reszta to wyliczenia. Internet liczony przy 94% prędkości łącza. Rozmiary to miejsce wymagane przez wydawców ([1](https://pcrunit.com/guides/do-you-need-an-ssd-for-gaming/), [2](https://datacenterdisk.com/steam-machine-ssd/how-much-storage), [3](https://gamingnation.in/best-pc-games-under-100gb/), [4](https://nexreview.com/game-size/)), samo pobieranie bywa mniejsze.</sub>

## Steam i Epic Games w jednym

Program startuje w trybie Steam. Przycisk **Zmień na Epic Games** u góry zmienia sklep razem z wyglądem. Gry z obu sklepów mieszczą się na jednym nośniku. Gdy skasujesz z niego ostatnią grę, zniknie też program.

![Tryb Epic Games](docs/epic.png)

## Jak używać

1. **Pierwszy komputer:** uruchom `CarryOn.exe`, zaznacz gry i nośnik, kliknij **Kopiuj na nośnik**.
2. **Drugi komputer:** uruchom `CarryOn.exe` z folderu `CarryOn` na nośniku.
3. Wejdź w **Z nośnika** i kliknij **Zainstaluj**.

Potrzebny jest Windows 10 lub 11 (64-bit) i Steam lub Epic Games Launcher na obu komputerach. Program nie ma podpisu cyfrowego, więc Windows może ostrzec: *Więcej informacji → Uruchom mimo to*.

## Warto wiedzieć

- Konto na drugim komputerze musi mieć tę grę. Program kopiuje pliki, nie licencje.
- Gra nie mieści się na jednym nośniku? Podzieli się na kilka.
- Po skopiowaniu program porównuje pliki bajt po bajcie. Oryginału nigdy nie zmienia.
- Zapisy spoza folderu gry (zwykle są w Steam Cloud) i Warsztat nie są przenoszone.
- Jeśli wyszła aktualizacja, launcher pobierze tylko różnicę.

<details>
<summary><b>Szczegóły techniczne i budowanie</b></summary>

- Program sam znajduje Steam, Epic Games Launcher i ich biblioteki.
- Gdy gra jest już na drugim komputerze, pliki o tych samych nazwach są podmieniane, a mody zostają. Zmienione pliki do 32 MB trafiają do `steamapps\carryon-backup`, a przy grach z Epic do `epic-carry-on-backup` obok gier.
- Każdy blok ma sumę kontrolną, a przerwana instalacja nie zostawia zepsutej gry.
- Dowiązania (junction, symlink) w folderze gry są pomijane, a program o tym informuje.
- Działa z FAT32, exFAT i NTFS.

Do zbudowania wystarczy [Go](https://go.dev) 1.25 lub nowsze:

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=2.0.1" -o CarryOn.exe .
```

Format paczek opisują [steampack/format.go](internal/steampack/format.go) i [epicpack/format.go](internal/epicpack/format.go). Paczki z CarryOn 1.x i Epic Carry On 1.0 nadal działają.

</details>

---

Licencja: [GPL-3.0-or-later](LICENSE) · [Licencje bibliotek](THIRD-PARTY-LICENSES.txt)

<sub>Niezależny projekt, niezwiązany z Valve ani Epic Games. Steam to znak towarowy Valve Corporation, a Epic Games to znak towarowy Epic Games, Inc. Okładki gier należą do ich wydawców. Czcionka Motiva Sans nie jest częścią programu, używana jest kopia z zainstalowanego Steam.</sub>
