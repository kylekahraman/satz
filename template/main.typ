#import "@preview/satz:0.2.1": callout, cover-page, report
#import "config.typ": config

#cover-page(
  layout: "research",
  title: [Your Report Title],
  subtitle: [A short descriptive subtitle],
  author: [Your Name],
  date: [2026],
  theme: "neutral",
  config: config,
)

#show: report.with(config: config)

= Introduction

Replace this starter text with your report. Edit `config.typ` to change page
margins, fonts, heading spacing, colors, and lists.

#callout(title: [Getting started])[
  Remove any line from `config.typ` to use its default value. The
  [configuration reference](https://kylekahraman.github.io/satz/reference/configuration/)
  documents every field.
]

== Background

Write the context that leads to your question or objective.

= Method

Describe the approach, data, or steps.

= Results

Report what you found.

#figure(
  table(
    columns: (auto, auto),
    table.header([Measure], [Value]),
    [Baseline], [0.12],
    [Follow-up], [0.38],
  ),
  caption: [Example table. Replace it with your own results.],
) <results-table>

See @results-table for the example values.

= Conclusion

Summarize the main finding and next step.
