---
title: "Letters and invoices"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Setup](/satz/getting-started/setup/)

These signatures describe Satz {{version}}, the published package. The [tutorials](/satz/) use the same version.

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

A DIN 5008-style letter with optional postal and digital components.

English names are the canonical interface. The postal layout is the default;
for a screen-only PDF, combine `digital-sender`, `address-window: false`, and
`fold-marks: false`.

```typst
#import "@preview/satz:{{version}}": *
#show: letter.with(
  sender: (name: "Alex Example", street: "Example Street 1", postal-code-city: "12345 Example City"),
  recipient: (name: "Research Office", street: "Sample Road 2", postal-code-city: "54321 Sample City"),
  date: "2026-10-27",
  subject: "Appointment request",
  language: "en",
)
Dear Research Office,

Could we arrange an appointment?
```

- sender (dictionary): your details
  - name (str): your name or company
  - care-of (str, none): extra line such as c/o
  - street (str): street and number
  - postal-code-city (str): postal code and city
  - phone (str): phone number; optional
  - email (str): email address; optional
  - website (str): website without `https://`; optional, digital sender only
  - logo (none, content): logo content such as `image("logo.pdf", width: 3cm)`
- recipient (dictionary): who receives the letter; accepts `name`, `care-of`,
  `street`, `postal-code-city`, and the optional `country`
- date (str, none): date text. Omitting it uses the compilation date formatted
  as `YYYY-MM-DD`; set an explicit date for reproducible correspondence.
  `none` does not hide the date—use `show-date: false` for that.
- show-date-label (bool): show the `Date`/`Datum` label above the date;
  defaults to true
- subject (str): subject line; defaults to an empty line
- reference-line (array): one `(label, value)` pair or an array of pairs
- enclosure-list (array): enclosure names to print without embedding files
- attachments (array): PDF path strings to embed after the letter
- postal-mark (str): postal note such as "Registered mail"
- signature-addition (str): title or department below the signer name
- language (str): `"de"` (default) or `"en"`; controls labels and Typst language
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`
- config (dictionary): appearance overrides for `page.paper`, `page.margin`,
  `typography.font`, `size`, `leading`, `justify`, and `hyphenate`;
  `colors.bg-paper`, `brand-primary`, and `text-main`; and `links.color` and
  `url-color`. Unknown groups or keys are rejected. For example:
  `config: (typography: (font: "STIX Two Text", size: 10pt), page: (paper: "a4"))`.
  Defaults are A4, Inter 11pt, 0.65em leading, justified text, and the
  neutral letter palette; the `config` argument accepts only the keys above.
- font (str): body font family; defaults to `"Inter"`
- signature (bool): include the signing rule and sender name; defaults to true
- fold-marks (bool): include two fold marks and one punch mark; defaults to true
- address-window (bool): use the window-envelope recipient field; defaults to true
- page-numbers (bool): show continuation-page numbers; defaults to true
- digital-sender (bool): use the compact digital sender header; defaults to false
- date-right (bool): use the standalone right-aligned date when no reference
  fields exist; defaults to true
- justify (bool): justify body paragraphs; defaults to true
- show-sender (bool), show-recipient (bool), show-date (bool),
  show-subject (bool): include those blocks; all default to true. Hiding the
  date does not hide separately supplied reference-line fields.
- paper (str, dictionary): page size; defaults to `"a4"`. A dictionary with
  `width` and `height` supplies a custom page size.
- margins (dictionary): page margins; partial overrides are allowed
- font-size (length): body text size; defaults to `11pt`
- line-spacing (length): body leading and the basis for default block gaps;
  defaults to `0.65em`
- block-spacing (dictionary): overrides for `sender-recipient`,
  `sender-date`, `sender-subject`, `sender-body`, `recipient-date`,
  `recipient-subject`, `recipient-body`, `date-subject`, `subject-body`,
  `date-body`, and `signature` gaps, including the matching gaps used when
  earlier blocks are hidden
- subject-size (length): subject text size; defaults to `11.5pt`
- digital-sender-height (length): reserved digital header height; defaults to `19mm`
- body (content): the letter text, including salutation and closing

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

A German invoice with an optional EPC QR code for bank transfers.

English names are the canonical interface; German argument names remain as
compatibility aliases. The rendered invoice stays German.

It totals line items, prints your bank details, and optionally adds a
scannable EPC QR code. Banking apps read the IBAN, amount, and payment
reference from that code. The letter's postal address components and
reference-line layout are reused.

```typst
#import "@preview/satz:{{version}}": *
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
  items: (("Example service", 1, 500),),
  qr: false,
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
