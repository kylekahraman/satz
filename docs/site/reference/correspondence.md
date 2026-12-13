---
title: "Letters and invoices"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

<a id="letter"></a>
## `letter` ([`lib.typ`](https://github.com/kylekahraman/satz/blob/main/lib.typ))

```text
#let letter(
  body,
  sender: none,
  recipient: none,
  date: none,
  show-date-label: none,
  reference-line: none,
  subject: none,
  enclosure-list: none,
  attachments: none,
  signature-addition: none,
  postal-mark: none,
  language: none,
  signature: none,
  fold-marks: none,
  address-window: none,
  page-numbers: none,
  digital-sender: none,
  date-right: none,
  justify: none,
  show-sender: none,
  show-recipient: none,
  show-date: none,
  show-subject: none,
  paper: none,
  margins: none,
  font-size: none,
  line-spacing: none,
  block-spacing: none,
  subject-size: none,
  digital-sender-height: none,
  theme: "neutral",
  config: (:),
  font: "Inter",
)
```

`letter` uses English argument and address field names. Set `language: "de"` for German labels or `"en"` for English labels.

A single `reference-line` accepts a `(label, value)` pair; several references use an array of pairs.

<a id="rechnung"></a>
<span id="invoice"></span>
## `invoice` / `rechnung` ([`invoice/rechnung.typ`](https://github.com/kylekahraman/satz/blob/main/invoice/rechnung.typ))

```text
#let rechnung(
  absender: none,
  empfaenger: none,
  datum: none,
  rechnungsnummer: none,
  leistungsdatum: none,
  betreff: none,
  posten: none,
  sender: none,
  recipient: none,
  date: none,
  invoice-number: none,
  service-date: none,
  subject: none,
  items: none,
  qr: true,
  qr-betrag: none,
  qr-amount: none,
  qr-verwendungszweck: none,
  qr-purpose: none,
  font: "Inter",
  kleinunternehmer: none,
  small-business: none,
  theme: "neutral",
  config: (:),
  body
)
```

#### Complete function documentation

<!-- Source docstring included -->



A German invoice with an optional EPC QR code for bank transfers.

English names are the canonical interface; German argument names remain as
compatibility aliases. The rendered invoice stays German.

It totals line items, prints your bank details, and optionally adds a
scannable EPC QR code. Banking apps read the IBAN, amount, and payment
reference from that code. The letter's postal address components and
reference-line layout are reused.

```example
#show: invoice.with(
  sender: (
    name: "Example Studio",
    street: "Example Street 1",
    postal-code-city: "12345 Example City",
    tax-number: "000/000/00000",
    iban: "DE00 0000 0000 0000 0000 00",
    bank: "Example Bank",
  ),
  recipient: (
    name: "Sample Client",
    street: "Sample Road 2",
    postal-code-city: "54321 Sample City",
  ),
  date: "2026-10-27",
  invoice-number: "2026-001",
  service-date: "2026-10-20",
  items: (("Example service", 1, 500)),
  qr-purpose: "Invoice 2026-001",
)
```

- sender (dictionary): billing details
  - name (str): your name or company
  - care-of (str, none): extra line such as c/o
  - street (str): street and number
  - postal-code-city (str): postal code and city
  - tax-number (str): German tax number (`steuernummer`)
  - iban (str): account IBAN
  - bic (str): BIC; optional, defaults to empty
  - bank (str): bank name
  - account-holder (str, none): account holder; defaults to `name`
- recipient (dictionary): who pays; accepts `name`, `care-of`, `street`,
  `postal-code-city`, and the optional `country`
- date (str, none): invoice date. Omitting it uses the compilation date as
  `DD.MM.YYYY`; set an explicit date for reproducible invoices
- invoice-number (str): invoice number; defaults to empty
- service-date (str): date the service was performed; defaults to empty
- subject (str): subject line; defaults to `"Rechnung"`
- items (array): tuples `(description, quantity, unit-price)` or records
  with `description`, `quantity`, and `unit-price` keys
- qr (bool): show the EPC QR code; defaults to true
- qr-amount (int, float, none): override the QR amount; `none` totals the items
- qr-purpose (str): payment reference shown in the QR code; defaults to empty
- small-business (bool): show the § 19 small-business VAT note; defaults to false
- font (str): body font family; defaults to `"Inter"`
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`
- config (dictionary): appearance overrides for `page.paper`, `page.margin`,
  core `typography`, `colors`, and `links`; unknown groups or keys are rejected.
  For example, `config: (typography: (font: "STIX Two Text", size: 10pt),
  colors: (brand-primary: blue))`. Defaults are A4, Inter 11pt, and the
  neutral invoice palette. Use `typography.font` for text; math-font is not
  supported by this postal template's restricted appearance config.
- body (content): introductory invoice text before the line-item table

German aliases: `absender`, `empfaenger`, `datum`, `rechnungsnummer`,
`leistungsdatum`, `betreff`, `posten`, `qr-betrag`, `qr-verwendungszweck`,
and `kleinunternehmer`. German nested sender fields are `zusatz`, `strasse`,
`plz_ort`, `steuernummer`, and `kontoinhaber`. Supplying both spellings of
the same value produces a field-specific conflict error.
