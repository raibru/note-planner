
Command build images from templates with calendar data

```sh
go run gobooklet.go tn-passport -O ./build/tn-passport -A ./assets -y 2027 --month-section --year-section
```

## Notes

- für 1 Jahr sind das 28 Seiten
- 1 leere Seite am Anfang (Seite 1) 2-00-01
- 24 für die Monate a 2 Seiten 2-01-01, 2-01-02, ..., 2-12-01, 2-12-02
- 3 leere Seten am Ende (Seiten 26 - 28) 2-98-01, 2-98-02, 2-99-01
- Needs 4 empty pages at and of Dokument 

- Create PDF

```sh
gm convert 02*-TNPassport*.png -density 72 -page a5 TNPassportMonthCal-JJJJ.pdf
```

- Booklet PDF 1st-Pages

```sh
pdfjam --a4paper --nup 2x2 --scale 0.85 \
    --trim '-4mm -14mm -4mm -14mm' \
    --frame true \
    --outfile TNPassort-booklet-2026-1.pdf \
    TNPassportMonthCal-2026.pdf \
    "28,1,26,3,24,5,22,7,20,9,18,11,16,13"
```

- Booklet PDF 2nd-Pages
- Anzahl der Seiten ist nicht 32 (vielfaches von 4)
- Einmal die Reihenfolge der gedruckten Seiten umkehren
    - 4te (letzte) Seite liegt im Drucker oben
    - umgekehrt ordnen
    - 1te Seite liegt wieder oben
    - neu im Drucker einlegen

```sh
pdfjam --a4paper --nup 2x2 --scale 0.85 \
    --trim '-4mm -14mm -4mm -14mm' \
    --frame true \
    --outfile TNPassort-booklet-2026-2.pdf \
    TNPassportMonthCal-2026.pdf \
    "2,27,4,25,6,23,8,21,10,19,12,17,14,15"
```


```bash
```

- Drucken Booklet PDF 1st-Pages: TNPassort-booklet-2026-1.pdf
- nach dem Druck: Seiten sortieren reverse
- Längsseite drehen 180° in Druckschacht
- Drucken Booklet PDF 2nd-Pages: TNPassort-booklet-2026-2.pdf
