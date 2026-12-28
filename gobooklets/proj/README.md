
## Formate verschiedener Marken und DINs

Hier ist eine Übersicht der Abmessungen (Breite × Höhe) für die angefragten Notizbuch- und Papierformate in Millimetern und Zoll: [1] (https://fieldnotesbrand.com/products/original-kraft), [2] (https://bygonemark.net/blogs/news/a5-vs-a6-leather-journal)

| --- | --- | --- | --- |
| Format | Maße in mm | Maße in Zoll (Inch) | Besonderheiten / Hinweise |
| --- | --- | --- | --- |
| Traveler's Notebook Passport | 89 × 124 mm | 3,5 × 4,9 in | Maße der Einlagen (Refills); der Lederumschlag misst ca. 98 × 134 mm. Entspricht nahezu DIN B7 (88 × 125 mm). |
| Field Notes (Standard Memo Book) | 89 × 140 mm | 3,5 × 5,5 in | Gängiges US-Taschenformat („Pocket Size“, auch bei Moleskine Pocket). |
| DIN A6 | 105 × 148 mm | 4,1 × 5,8 in | Standard-Taschenformat nach ISO-Norm. |
| DIN B6 | 125 × 176 mm | 4,9 × 6,9 in | ISO-Standard (Hinweis: Japanisches JIS B6 ist mit 128 × 182 mm minimal größer). |
| DIN A5 | 148 × 210 mm | 5,8 × 8,3 in | Das weltweit gängigste Standardformat für Notizbücher und Planer. |
| DIN B5 | 176 × 250 mm | 6,9 × 9,8 in | ISO-Standard (Hinweis: Japanisches JIS B5 – z. B. bei vielen Campus- oder Midori-Heften – misst 182 × 257 mm). |

4 klassische Field-Notes-Seiten (Memo Book) passen in Originalgröße auf ein DIN-A4-Blatt.
Hier ist der direkte Größenvergleich für ein 2×2-Raster (zwei Seiten nebeneinander, zwei untereinander):
• Einzelne Field-Notes-Seite: 8,9 × 14,0 cm (3,5 × 5,5 Zoll)
• Gesamtfläche von 4 Seiten (2×2): 17,8 × 28,0 cm
• DIN-A4-Blatt: 21,0 × 29,7 cm [1] (https://fieldnotesbrand.com/products/original-kraft), [2] (https://elrohirleather.scot/pages/about-sizes), [3] (https://www.knivesandtools.de/de/ct/field-notes-notizbuch.htm)
Es bleibt also rundherum noch ausreichend Platz für Druckränder (insgesamt ca. 3,2 cm in der Breite und 1,7 cm in der Höhe), ohne dass die Seiten beim Drucken verkleinert werden müssen.
Hinweis: Bei den selteneren Sonderformaten von Field Notes (z. B. Pitch Black Large mit 12,1 × 19,1 cm oder Steno mit 15,2 × 22,9 cm) passen maximal 2 Seiten unskaliert auf ein A4-Blatt. [1] (https://fieldnotesbrand.com/products/pitch-black-notebook), [2] (https://fieldnotesbrand.com/information)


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

gm convert 02-*.png -density 72 -page a5 FN-MonthCal-2027.pdf

# old filenames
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
