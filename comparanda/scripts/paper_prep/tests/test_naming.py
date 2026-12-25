from __future__ import annotations

import pytest

from paper_prep import naming

PAPERS = [
    ("doi", "10.1234/ab.5678", "10-1234-ab-5678"),
    ("pmid", "12345678", "12345678"),
    ("pmcid", "PMC1234567", "pmc1234567"),
    ("arxiv", "2401.01234v2", "2401-01234v2"),
    ("arxiv", "hep-th/9901001", "hep-th-9901001"),
]


@pytest.mark.parametrize("scheme, identifier, token", PAPERS)
def test_each_scheme_names_its_paper(scheme: str, identifier: str, token: str) -> None:
    assert naming.token(identifier) == token
    assert naming.scheme_of(token) == scheme
    assert naming.identify({scheme: identifier, "survey_key": "x"}) == (scheme, identifier)


def test_a_subset_pmid_may_be_a_number() -> None:
    assert naming.identify({"pmid": 12345678}) == ("pmid", "12345678")


@pytest.mark.parametrize("entry", [
    {"doi": "12345678"},
    {"pmid": "PMC1234567"},
    {"pmcid": "1234567"},
    {"arxiv": "10.1234/ab.5678"},
    {"pmid": "12345678", "doi": "10.1234/ab.5678"},
    {"survey_key": "x"},
])
def test_identify_refuses_an_entry_without_one_identifier_of_its_scheme(entry: dict) -> None:
    with pytest.raises(ValueError):
        naming.identify(entry)
