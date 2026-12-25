<p align="center"><img src="ui/icon.svg" width="88" alt=""></p>
<h1 align="center">CarryOn</h1>
<p align="center">Przenosi zainstalowane gry Steam między komputerami na pendrivie lub dysku USB, bez ponownego pobierania.<br><a href="README.md">English</a></p>

![Wybór gier i nośników](docs/send-pl.png)

**[Pobierz CarryOn.exe](https://github.com/antek197810-web/carryon/releases)** · Wersja dla Epic Games: [Epic Carry On](https://github.com/antek197810-web/epic-carry-on).

<!-- why -->
## Dlaczego powstał

Mam dwa komputery do grania, a Steam każe pobierać tę samą grę na każdy z nich osobno. Przy tytułach po 100–170 GB to godziny czekania i zajęte łącze, choć pliki leżą już na komputerze obok. Samo skopiowanie folderu nie wystarcza, bo launcher nie wie, że gra jest zainstalowana. CarryOn robi całość za Ciebie: pakuje, sprawdza, rozpakowuje i dopisuje grę do biblioteki.

## Ile czasu to oszczędza

Przykład z życia: **Forza Horizon 6 (167 GB) z szybkiego dysku SSD SATA podłączonego przez USB kopiuje się ok. 8 minut**, czyli z prędkością ok. 350 MB/s. Pobranie jej z internetu trwa:

- 1 Gb/s: 167 000 MB ÷ 117,5 MB/s ≈ 1420 s ≈ **24 minuty**, gdy łącze i serwer cały czas dają maksimum,
- 300 Mb/s: **1 h 19 min**,
- 100 Mb/s: **3 h 57 min**.

| Gra | Rozmiar | Internet 100 Mb/s | Internet 300 Mb/s | Internet 1 Gb/s | **SSD SATA na USB, jedno kopiowanie** |
|---|---:|---:|---:|---:|---:|
| Forza Horizon 6 | 167 GB | 3 h 57 min | 1 h 19 min | 24 min | **8 min** |
| Red Dead Redemption 2 | 150 GB | 3 h 33 min | 1 h 11 min | 21 min | **7 min** |
| Baldur's Gate 3 | 150 GB | 3 h 33 min | 1 h 11 min | 21 min | **7 min** |
| Black Myth: Wukong | 130 GB | 3 h 04 min | 1 h 01 min | 18 min | **6 min** |
| Grand Theft Auto V Enhanced | 105 GB | 2 h 29 min | 50 min | 15 min | **5 min** |
| Monster Hunter Wilds | 75 GB | 1 h 46 min | 35 min | 11 min | **4 min** |
| Cyberpunk 2077 | 70 GB | 1 h 39 min | 33 min | 10 min | **3 min** |

Pełne przeniesienie to **dwa kopiowania**: na nośnik i z nośnika, więc dla Forzy ok. 16 minut. Włączone sprawdzanie po kopiowaniu odczytuje nośnik jeszcze raz. Kolejny komputer to już tylko jedno kopiowanie. Najwięcej zyskujesz przy wolniejszym łączu, limicie danych i kilku komputerach.

<sub>Tabela to wyliczenia, nie pomiary. Zmierzony jest tylko czas dla Forzy, reszta kolumny USB zakłada tę samą prędkość. Łącze: 94% prędkości nominalnej. Rozmiary to wymagane miejsce z kart gier na Steam. Launcher pobiera dane skompresowane, więc pobieranie bywa krótsze, niż wynika z rozmiaru.</sub>

## Od czego zależy prędkość USB

Liczy się najwolniejsze ogniwo: dysk źródłowy → kontroler w nośniku → port i kabel → dysk docelowy. Kontroler (mostek) to układ w obudowie lub przejściówce, który tłumaczy USB na SATA albo NVMe.

| Połączenie | Przykładowe kontrolery | Realna prędkość | 167 GB |
|---|---|---:|---:|
| USB 2.0 (port lub kabel) | dowolny | 35–40 MB/s | 1 h 10 min – 1 h 20 min |
| Tani pendrive USB 3 | prosty kontroler pamięci flash | zapis często 20–100 MB/s | 28 min – 2 h 19 min |
| USB 5 Gb/s + SSD SATA | ASM1153E, JMS578 | 350–450 MB/s | 6–8 min |
| USB 10 Gb/s + SSD SATA | ASM235CM, JMS580 | ok. 500 MB/s, limit SATA | ok. 6 min |
| USB 10 Gb/s + SSD NVMe | RTL9210B, ASM2362, JMS583 | ok. 1000 MB/s | ok. 3 min |
| USB 20 Gb/s + SSD NVMe | ASM2364 | ok. 2000 MB/s | ok. 1,5 min |

- **Port też ogranicza.** Kontroler 10 Gb/s w porcie 5 Gb/s działa jak 5 Gb/s.
- **UASP jest szybszy od starego trybu BOT**: ok. 400 zamiast 350 MB/s na USB 5 Gb/s. Muszą go obsługiwać kontroler, port i system (Windows od wersji 8).
- **Pendrive zwalnia w trakcie.** Ma mały szybki bufor, a po jego zapełnieniu prędkość zapisu mocno spada. Do gier lepszy jest SSD.
- **Temperatura.** Małe obudowy NVMe przy długim kopiowaniu mogą się przegrzać i zwolnić.
- **Kiedy USB wygrywa z internetem**, licząc oba kopiowania: powyżej ok. 25 MB/s przy łączu 100 Mb/s, 70 MB/s przy 300 Mb/s i 235 MB/s przy 1 Gb/s.

<sub>Źródła: [Forza Horizon 6](https://unplayed.gg/blog/forza-horizon-6-system-requirements), [pozostałe gry](https://datacenterdisk.com/steam-machine-ssd/how-much-storage), [klasy prędkości USB](https://www.anandtech.com/show/16942), [USB 2.0](https://linux-sunxi.org/USB/UAS), [UASP i BOT](https://industrialmonitordirect.com/blogs/knowledgebase/usb-30-vs-esata-external-hdd-interface-selection-guide). Wartości dla tanich pendrive'ów są orientacyjne.</sub>

<!-- /why -->

## Co potrafi

- Sama znajduje Steam i wszystkie biblioteki na komputerze.
- Dzieli grę na dwa lub więcej nośników, gdy na jednym się nie mieści. Podziałowi podlegają też pojedyncze wielkie pliki.
- Nośniki mogą być podłączone razem albo po kolei. Wystarczy nawet jeden, który pokona trasę kilka razy.
- Na drugim komputerze rozpakowuje grę razem z manifestem, zamyka Steam, dopisuje grę do biblioteki i uruchamia Steam ponownie.
- Pokazuje postęp, prędkość (w Mb/s albo MB/s), pozostały czas i nazwy kopiowanych plików. Można wstrzymać i wznowić.
- Po skopiowaniu odczytuje nośnik i porównuje go bajt po bajcie z plikami gry, zanim go wyjmiesz. Wykrywa to też pendrive'y z zawyżoną pojemnością. Paczkę można sprawdzić ponownie w dowolnej chwili przyciskiem **Sprawdź**.
- Przy instalacji sprawdza sumę kontrolną każdego bloku. Przerwana instalacja nie zostawia popsutej gry.
- Jeden plik `.exe` (ok. 9 MB), bez instalatora. Działa z FAT32, exFAT i NTFS.

![Postęp kopiowania](docs/copy-pl.png)

## Jak używać

1. **Pierwszy komputer:** uruchom `CarryOn.exe`, zaznacz gry i nośniki, kliknij **Kopiuj na nośnik**.
2. **Drugi komputer:** podłącz nośnik i uruchom `CarryOn.exe` z folderu `CarryOn` na nim.
3. Wejdź w **Z nośnika** i kliknij **Zainstaluj**.

Wymagania: Windows 10 lub 11 (64-bit) i Steam na obu komputerach.

Program nie ma podpisu cyfrowego, więc Windows SmartScreen może przy pierwszym uruchomieniu pokazać ostrzeżenie: *Więcej informacji → Uruchom mimo to*. Sumę SHA-256 każdego wydania znajdziesz obok pliku.

## Warto wiedzieć

- CarryOn kopiuje pliki, nie licencję. Konto na drugim komputerze musi mieć tę grę (albo dostęp przez Rodzinę Steam).
- Jeśli od skopiowania wyszła aktualizacja, Steam dociągnie różnicę. Może też pobrać wspólne składniki, np. DirectX.
- Nie są przenoszone: zapisy trzymane poza folderem gry (zwykle załatwia to Steam Cloud) i zawartość Warsztatu.
- Oryginał na pierwszym komputerze jest tylko odczytywany. CarryOn nigdy go nie zmienia ani nie usuwa.
- Gdy gra jest już zainstalowana na drugim komputerze, pliki o tych samych nazwach są podmieniane, a dodatkowe (np. mody) zostają. Podmienione pliki do 32 MB, które różniły się od nowych, trafiają do `steamapps\carryon-backup`. Jeśli podmiana się nie uda, wraca poprzednia wersja, także po zaniku prądu.
- Dowiązania (junction, symlink) wewnątrz folderu gry są pomijane, a program o tym informuje.

## Budowanie

Potrzebne jest tylko [Go](https://go.dev) 1.25 lub nowsze:

```
go test ./...
go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=1.0.0" -o CarryOn.exe .
```

Wypchnięcie tagu `v1.0.0` buduje program w GitHub Actions i publikuje wydanie. Format paczki opisuje [internal/pack/format.go](internal/pack/format.go).

## Licencja

[GPL-3.0-or-later](LICENSE). Licencje użytych bibliotek: [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt).

Projekt niezależny, niepowiązany z Valve. Steam jest znakiem towarowym Valve Corporation. Czcionka Motiva Sans nie jest częścią programu: CarryOn korzysta z kopii, którą ma już zainstalowany Steam, a gdy jej nie znajdzie, z Segoe UI. Gry na zrzutach ekranu są zmyślone.
