---
title: "Complaints and contracts"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Setup](/satz/getting-started/setup/)

These signatures describe Satz {{version}}, the published package. The [tutorials](/satz/) use the same version.

<span id="complaint"></span>
<span id="klageschrift"></span>
## `complaint` / `klageschrift` ([`legal-complaint/template.typ`](https://github.com/kylekahraman/satz/blob/main/legal-complaint/template.typ))

```text
#let klageschrift(
  gericht: none,
  gericht_ort: none,
  klagername: none,
  klagerin_str: none,
  klagerin_plz: none,
  beklagter: none,
  beklagter_str: none,
  beklagter_plz: none,
  streitwert: none,
  anlagen: none,
  anlagen_pdf_path: none,
  anlagen_max_pages: none,
  datum: none,
  court: none,
  court-address: none,
  plaintiff: none,
  plaintiff-street: none,
  plaintiff-postal-code-city: none,
  defendant: none,
  defendant-street: none,
  defendant-postal-code-city: none,
  amount-in-dispute: none,
  exhibits: none,
  exhibits-pdf: none,
  exhibit-page-limit: none,
  date: none,
  plaintiff-designation: none,
  font: "Inter",
  body,
)
```

A German civil complaint (*Klageschrift*) for the Amtsgericht.

English names are the canonical interface; German argument names remain as
compatibility aliases. The rendered complaint stays German. It provides the
Rubrum, Streitwert, a place for your claims and reasoning, the signature
block, and the exhibit list. The layout uses a wider right margin for the
court file.

```typst
#import "@preview/satz:{{version}}": *
#show: complaint.with(
  court: "Amtsgericht Musterstadt",
  court-address: "Gerichtsstraße 1, 12345 Musterstadt",
  plaintiff: "Alex Example",
  plaintiff-street: "Example Street 1",
  plaintiff-postal-code-city: "12345 Example City",
  defendant: "Robin Sample",
  defendant-street: "Sample Road 2",
  defendant-postal-code-city: "54321 Sample City",
  amount-in-dispute: "1.000,00 EUR",
  exhibits: ("Exhibit K 1: Contract",),
)
= Anträge
...
```

- court (str): court name; defaults to `"Amtsgericht"`
- court-address (str): court street and postal code; defaults to empty
- plaintiff (str): party bringing the claim; defaults to empty
- plaintiff-street (str): plaintiff street and number; defaults to empty
- plaintiff-postal-code-city (str): plaintiff postal code and city; defaults to empty
- defendant (str): party being sued; defaults to empty
- defendant-street (str): defendant street and number; defaults to empty
- defendant-postal-code-city (str): defendant postal code and city; defaults to empty
- amount-in-dispute (str): Streitwert as display text, e.g. `"600,00 EUR"`; defaults to empty
- exhibits (array of str): exhibit labels for the Anlagenverzeichnis; defaults to empty
- exhibits-pdf (str, none): PDF to append after the complaint; `none` skips it
- exhibit-page-limit (int): maximum PDF pages to append; defaults to 30. This
  is not a truncation limit, so it must not exceed the PDF's actual page count
- date (str, none): filing date. Omitting it uses the compilation date as
  `DD.MM.YYYY`; set it explicitly for a reproducible filing
- plaintiff-designation (str): signature-block role; defaults to `"Kläger/in"`
- font (str): body font family; defaults to `"Inter"`
- body (content): claims and reasoning after the Anträge heading

German aliases: `gericht`, `gericht_ort`, `klagername`, `klagerin_str`,
`klagerin_plz`, `beklagter`, `beklagter_str`, `beklagter_plz`, `streitwert`,
`anlagen`, `anlagen_pdf_path`, `anlagen_max_pages`, and `datum`. Supplying
both spellings of the same value produces a field-specific conflict error.

<a id="gastspielvertrag"></a><a id="guest-contract"></a>
## `guest-contract` / `gastspielvertrag` ([`gastspielvertrag/template.typ`](https://github.com/kylekahraman/satz/blob/main/gastspielvertrag/template.typ))

```text
#let gastspielvertrag(
  // Document type
  dokument: none,
  document-type: none,

  // Artist info
  kuenstler: none,
  kuenstler_vertreter: none,
  kuenstler_anschrift: none,
  artist: none,
  artist-representative: none,
  artist-address: none,

  // Event
  veranstaltung: none,
  location: none,
  datum: none,
  auftrittszeit: none,
  auftrittsdauer: none,
  einlass: none,
  curfew: "",
  event: none,
  venue: none,
  date: none,
  performance-time: none,
  performance-duration: none,
  doors: none,

  // Personnel
  musiker: none,
  techniker: none,
  fotograf: none,
  musicians: none,
  technician: none,
  photographer: none,

  // Fee
  gage_typ: none,
  festgage: none,
  prozentsatz: none,
  mindestgage: none,
  kleinunternehmer: none,
  fee-type: none,
  fixed-fee: none,
  percentage: none,
  minimum-fee: none,
  small-business: none,

  // Transport
  transport_km: none,
  transport_satz: none,
  travel-km: none,
  travel-rate: none,

  // Optional costs
  techniker_honorar: none,
  uebernachtung: none,
  sonstiges_text: none,
  sonstiges_betrag: none,
  technician-fee: none,
  accommodation: none,
  other-description: none,
  other-amount: none,

  // Hospitality
  buyout_pro_person: none,
  buyout-per-person: none,

  // Styling
  font: "Inter",

  // Extra content
  body,
)
```

A German guest-performance contract with fill-in fields.

English names are the canonical interface; German argument names remain as
compatibility aliases. The rendered contract stays German.

`document-type` chooses the form:
- `"vertrag"`: full contract with all §§ and signature lines
- `"angebot"`: offer without signatures, titled "Kostenvoranschlag"
- `"rechnung"`: invoice title only; no §§, fee table, signature lines, or
  `body`. Use `invoice()` from Satz for a real invoice.

Empty fields render as underlines for handwriting or a PDF editor. The
default artist details are placeholders and should always be replaced.

```typst
#import "@preview/satz:{{version}}": *
#show: gastspielvertrag.with(
  document-type: "vertrag",
  artist: "Alex Example",
  artist-representative: "Alex Example",
  artist-address: "Example Street 1, 12345 Example City",
  event: "Example concert",
  venue: "Example Hall",
  date: "15.03.2026",
  fixed-fee: 800,
  travel-km: 120,
)
```

- document-type (str): `"vertrag"`, `"angebot"`, or `"rechnung"`; defaults to `"vertrag"`
- artist (str): artist or band name
- artist-representative (str): person signing for the artist
- artist-address (str): artist postal address
- event (str): event description; defaults to empty
- venue (str): venue name and city; defaults to empty
- date (str): performance date as display text; defaults to empty
- performance-time (str): stage time; defaults to empty
- performance-duration (str): set length; defaults to empty
- doors (str): door-opening time; defaults to empty
- curfew (str): latest permitted end time; defaults to empty
- musicians (int): number of musicians; defaults to 4
- technician (bool): whether a technician is included; defaults to true
- photographer (bool): whether a photographer is included; defaults to false
- fee-type (str): `"fest"` for a fixed fee or `"prozent"` for a percentage;
  defaults to `"fest"`
- fixed-fee (int): fixed fee in EUR, used only when `fee-type` is `"fest"`;
  defaults to 0
- percentage (int): artist share of ticket sales, 0–100; defaults to 80
- minimum-fee (int): guaranteed minimum fee in EUR; defaults to 0
- small-business (bool): show the § 19 small-business VAT note. Defaults to
  true; set false when you charge VAT.
- travel-km (int): one-way travel distance in km; 0 disables travel costs.
  The calculated fee uses the round trip (`km × rate × 2`).
- travel-rate (int, float): EUR per km; defaults to 0.30
- technician-fee (int): technician fee in EUR; 0 disables it
- accommodation (int): accommodation cost in EUR; 0 disables it
- other-description (str): label for an additional cost
- other-amount (int): amount for that additional cost in EUR
- buyout-per-person (int): hospitality buy-out in EUR per person; defaults to 15
- font (str): body font family; defaults to `"Inter"`
- body (content): extra clauses after § 8; ignored in `"rechnung"` mode

German aliases: `dokument`, `kuenstler`, `kuenstler_vertreter`,
`kuenstler_anschrift`, `veranstaltung`, `datum`, `auftrittszeit`,
`auftrittsdauer`, `einlass`, `musiker`, `techniker`, `fotograf`,
`gage_typ`, `festgage`, `prozentsatz`, `mindestgage`, `kleinunternehmer`,
`transport_km`, `transport_satz`, `techniker_honorar`, `uebernachtung`,
`sonstiges_text`, `sonstiges_betrag`, and `buyout_pro_person`.
`venue` is the English name for `location`. Supplying both spellings of the
same value produces a field-specific conflict error.
