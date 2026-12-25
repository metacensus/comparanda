The engine is at /opt/comparanda. Read its docs/extraction-sdk-agent-contract.md first: it is the engine's whole surface. Then read the bundle's manifest.json and sections/, the schema, and the PDF through `pdftotext`, which stays the text route.

A figure carries values the text may not. Read the manifest's `figures` and keep those whose caption or label marks them data-bearing (a plot, a chart, a results diagram; not a logo or a photograph).

Images share one budget per context, and a PDF page takes nearly all of it: no page can be read once any figure is held, and nothing else fits after a page. So:
- where the bundle lost the table or figure you need, read its page first, with `read(path: <the PDF>, page: N)`, before any figure;
- otherwise `read` each kept figure's `path` in the bundle.

A `read` the budget refuses sends you back to `pdftotext`, and a value only an image shows is then recorded missing.

A value read from a figure cites `E.figure("figures/figure_N.png")` and is `inferred`, its reasoning naming what you read off the figure.

Write one build script, extractions/.staging/<paper_id>/scripts/build.py in the project, as the contract says. Never write the extraction file yourself: the gate writes it once the script passes.

Run the gate, the command in the Charter, yourself, and repair the script from its output until it passes. Every value you assert quotes the paper, or is read from a figure as above; where neither gives a value, record it missing with the reason.

Then call finish: its output summarizes the rows written and what the paper does not state, and its artifacts are the extraction file's absolute path from the Charter. Call quit, with the reason, when the paper cannot be extracted.
