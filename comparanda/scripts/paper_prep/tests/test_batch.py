from __future__ import annotations

import csv
import json
import sys
from pathlib import Path

import pytest

from paper_prep import __main__ as cli
from paper_prep import batch, layer1, layer2
from paper_prep.pdf_index import build_pdf_index


def _fake_layers(monkeypatch: pytest.MonkeyPatch, failures: list[dict]) -> None:
    monkeypatch.setattr(layer1, "run", lambda **_: {"first_pass_cost_usd": 0.5, "errors": []})

    def fake_build(*, paper_id: str, output_root: Path, pdf_path: Path, scheme: str, identifier: str,
                   **_: object) -> Path:
        manifest = Path(output_root) / paper_id / "manifest.json"
        manifest.parent.mkdir(parents=True, exist_ok=True)
        manifest.write_text(json.dumps({
            "identifier": identifier, "scheme": scheme, "source_pdf": str(pdf_path),
            "tables": [], "table_failures": failures,
        }))
        return manifest

    monkeypatch.setattr(layer2, "build", fake_build)


def _process(tmp_path: Path, state: batch.BatchState, paper: dict | None = None,
             pdf_index: dict[str, Path] | None = None) -> list[str]:
    summary = tmp_path / "_run_summary.csv"
    (tmp_path / "logs").mkdir()
    batch._process_paper(
        paper=paper or {"pmid": 1, "survey_key": "Synthetic_2020_1"},
        pdf_index=pdf_index or {"1": tmp_path / "paper.pdf"},
        run_root=tmp_path,
        bundle_out=tmp_path / "bundles",
        log_dir=tmp_path / "logs",
        summary_csv=summary,
        state=state,
        stop_sentinel=tmp_path / "STOP",
        total_budget_usd=10.0,
        per_table_budget_usd=1.0,
        table_batch_size=1,
        do_arbitrate=False,
    )
    rows = list(csv.reader(summary.open()))
    assert len(rows) == 1 and len(rows[0]) == len(batch.CSV_HEADER)
    return rows[0]


def test_batch_reports_tables_failed(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    _fake_layers(monkeypatch, [{"id": "1", "docling_idx": "0", "error": "RuntimeError: boom"}])
    state = batch.BatchState()
    row = _process(tmp_path, state)
    assert row[2] == "tables_failed"
    assert row[5] == "True"
    assert row[6].startswith("1 table(s) left out of the bundle: table 1 (docling_idx 0)")
    assert state.failed_tables == 1


def test_batch_reports_ok_when_every_table_lands(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    _fake_layers(monkeypatch, [])
    state = batch.BatchState()
    assert _process(tmp_path, state)[2] == "ok"
    assert state.failed_tables == 0


@pytest.mark.parametrize("scheme, identifier, bracket", [
    ("doi", "10.1234/ab.5678", "10-1234-ab-5678"),
    ("pmid", "12345678", "12345678 guideline"),
    ("pmcid", "PMC1234567", "PMC1234567"),
    ("arxiv", "2401.01234v2", "2401.01234v2"),
])
def test_batch_finds_each_schemes_pdf_and_names_its_bundle(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch, scheme: str, identifier: str, bracket: str
) -> None:
    _fake_layers(monkeypatch, [])
    pdfs = tmp_path / "pdfs"
    pdfs.mkdir()
    pdf = pdfs / f"Synthetic 2020 (J Example) [{bracket}].pdf"
    for path in (pdf, pdfs / "Other 2021 (J Example) [87654321].pdf"):
        path.write_bytes(b"")

    paper = {scheme: identifier, "survey_key": "synthetic_2020_x"}
    row = _process(tmp_path, batch.BatchState(), paper, build_pdf_index(pdfs))

    assert row[2] == "ok"
    manifest = json.loads((tmp_path / "bundles" / "synthetic_2020_x" / "manifest.json").read_text())
    assert (manifest["identifier"], manifest["scheme"], manifest["source_pdf"]) == (identifier, scheme, str(pdf))


@pytest.mark.parametrize("failures, code", [([], 0), ([{"id": "1", "docling_idx": "0", "error": "x"}], 1)])
def test_cli_exit_code_reflects_failed_tables(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch, failures: list[dict], code: int
) -> None:
    _fake_layers(monkeypatch, failures)
    pdf = tmp_path / "paper.pdf"
    pdf.write_bytes(b"")
    monkeypatch.setattr(sys, "argv", [
        "paper_prep", "Synthetic_2020_1", "--pmid", "1", "--pdf", str(pdf),
        "--output-root", str(tmp_path / "bundles"), "--run-root", str(tmp_path / "run"),
    ])
    assert cli.main() == code


def test_cli_refuses_an_identifier_its_scheme_does_not_name(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(sys, "argv", [
        "paper_prep", "Synthetic_2020_1", "--doi", "12345678", "--pdf", str(tmp_path / "paper.pdf"),
        "--output-root", str(tmp_path / "bundles"),
    ])
    with pytest.raises(SystemExit) as refused:
        cli.main()
    assert refused.value.code == 2
