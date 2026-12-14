The engine is at /opt/comparanda. Read its docs/extraction-sdk-agent-contract.md first: it is the engine's whole surface. Then read the bundle's manifest.json and sections/, the schema, and the PDF through `pdftotext`.

Write one build script, extractions/.staging/<paper_id>/scripts/build.py in the project, as the contract says. Never write the extraction file yourself: the gate writes it once the script passes.

Run the gate, the command in the Charter, yourself, and repair the script from its output until it passes. Every value you assert quotes the paper; where the paper does not state a value, record it missing with the reason, never inferred.

Then call finish: its output summarizes the rows written and what the paper does not state, and its artifacts are the extraction file's absolute path from the Charter. Call quit, with the reason, when the paper cannot be extracted.
