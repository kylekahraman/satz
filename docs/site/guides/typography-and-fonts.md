---
title: "Typefaces and font stacks"
---

The heading font and math scale settings require [Satz 0.2.1 development setup](/satz/guides/development/). Published 0.2.0 supports body, math and code fonts.

Satz uses one family for body text and, by default, the same family for
headings. Four typography keys cover the rest: `typography.heading-font` for a
separate heading family, `typography.math-font` for mathematics,
`typography.math-scale` for math size, and `typography.mono-font` for code.

| Role | Key | Default |
| --- | --- | --- |
| Body | `typography.font` | `"Libertinus Serif"` |
| Headings | `typography.heading-font` | `auto` (body font) |
| Math | `typography.math-font` | `auto` (Typst's choice) |
| Math size | `typography.math-scale` | `1` |
| Code and `raw` | `typography.mono-font` | `auto` (Typst's raw style) |

Tables use the body font at `tables.font-size`, not the mono font. Add
`#show table: set text(font: "IBM Plex Mono")` when a table should be
monospaced.

`typography.math-font: auto` leaves selection to Typst, which uses New Computer
Modern Math. Set the family explicitly when the body font is not a Computer
Modern variant.

## Match families by x-height

Two families sit well together when their lowercase letters have the same
height at the same point size. Read the x-height from the font's OpenType
`OS/2` table, or compare a rendering of `x` in both.

| Family | x-height | Cap height |
| --- | --- | --- |
| Libertinus Serif | 429 | 658 |
| STIX Two Text, STIX Two Math | 473 | 657 |
| Source Sans 3 | 486 | 660 |
| IBM Plex Sans, Serif, Mono | 516 | 698 |

The unit is 1/1000 em. Values come from the shipped font files and can differ
between versions.

Three rules cover most stacks:

1. Body and math in one family need no scaling. STIX Two Text and STIX Two Math
   share 473, so they match at the same size.
2. Math in another family needs `math-scale = body x-height / math x-height`.
   STIX Two Math next to IBM Plex needs 516 / 473 = 1.09 for an exact x-height
   match, or 1.06 for a cap-height match. `1.08` keeps both close.
3. Headings in another family need heading sizes multiplied by
   `body x-height / heading x-height`. A STIX body with Source Sans headings
   gives 473 / 486 = 0.973, because Source Sans 3 has the taller lowercase.

Cap heights are nearly equal in the SATZ defaults (657, 658, 660), so uppercase
headings need no scaling even when the lowercase differs.

## Serif body with sans headings

Best for papers, theses, and math-heavy notes. STIX supplies body text and
math, Source Sans 3 supplies headings, and IBM Plex Mono supplies code.

```typst
#import "@local/satz:0.2.1": report

// STIX x-height 473, Source Sans 3 x-height 486.
#let k = 0.973

#show: report.with(config: (
  typography: (
    font: "STIX Two Text",
    heading-font: "Source Sans 3",
    math-font: "STIX Two Math",
    mono-font: "IBM Plex Mono",
  ),
  headings: (
    h1-size: 14pt * k,
    h2-size: 12pt * k,
    h3-size: 11pt * k,
    h4-size: 11pt * k,
  ),
))

= Method

Body text with inline math $integral_0^1 f(x) dif x$ and `raw_code()`.
```

Heading sizes belong in `headings`, not in a show rule. The config merge keeps
the four levels apart and leaves the KOMA-based spacing calculation intact.

## Technical body with scaled STIX math

Best for engineering reports and handouts. IBM Plex covers body, headings, and
code; STIX Two Math is scaled up to the Plex x-height.

```typst
#import "@local/satz:0.2.1": report

#show: report.with(config: (
  typography: (
    font: "IBM Plex Serif",
    heading-font: "IBM Plex Sans",
    math-font: "STIX Two Math",
    math-scale: 1.08,
    mono-font: "IBM Plex Mono",
  ),
))

= Results

Body text with inline math $sum_(i=1)^n x_i$ and `raw_code()`.
```

`typography.math-scale` multiplies the math size, so equation numbers grow with
the content. Compare numbered equations against the body text before you commit
to a factor above 1.05.

## Check a stack

Compile one page and confirm the families and sizes in the PDF. Embedded font
names show which families Typst actually used:

```sh
typst compile document.typ document.pdf
typst fonts | grep -E "STIX|Plex|Source Sans"
```

Then read the page. Check that lowercase text in headings and math has the same
apparent height as body text, that inline math does not push the line spacing,
and that the equation numbers still match the body size.
