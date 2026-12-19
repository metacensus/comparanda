import os

from scripts.extraction.extraction_sdk import ExtractionBuilder, paper

b = ExtractionBuilder(
    project_dir=os.environ["COMPARANDA_PROJECT_DIR"],
    paper_id=os.environ["COMPARANDA_PAPER_ID"],
    schema_path=os.environ["COMPARANDA_SCHEMA_PATH"],
    bundle_dir=os.environ["COMPARANDA_BUNDLE_DIR"],
    staging_dir=os.environ["COMPARANDA_STAGING_DIR"],
)
E = b.evidence

reintubation = E.quote("sections/dear_editor.md").exact(
    "Reintubation became necessary in 13% (n = 4) of the PES group and 33% (n = 10) of the sham group within 120 h (p = 0.067)."
)

b.common_fields({"pmid": paper(37789340, E.metadata("paper_id"))})

with b.chunk("reintubation") as c:
    c.add_row({
        "intervention_raw": paper("PES", reintubation),
        "outcome_raw": paper("Reintubation", reintubation),
        "comparison_group_raw": paper("sham", reintubation),
        "n_events": paper(4, reintubation),
        "n_total": paper(30, reintubation),
    })
    c.add_row({
        "intervention_raw": paper("sham", reintubation),
        "outcome_raw": paper("Reintubation", reintubation),
        "comparison_group_raw": paper("PES", reintubation),
        "n_events": paper(10, reintubation),
        "n_total": paper(30, reintubation),
    })

b.meta({
    "sources_used": [{"source": "sections/dear_editor.md", "role": "direct"}],
    "identity_dimension_values": {"intervention_raw": ["PES", "sham"]},
})
b.write_staging()
