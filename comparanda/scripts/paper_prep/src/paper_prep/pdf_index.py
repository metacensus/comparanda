"""Identifier → PDF path resolution.

The corpus convention is that PDF filenames carry the paper's identifier, or
its token (`paper_prep.naming`), as the first word of the last bracket group
that starts with one, e.g.:

    Smith 2024 (J Example) [12345678].pdf
    Jones 2025 (Example Rev) [23456789 guideline].pdf
    Lee 2024 (Preprint) [2401.01234].pdf
    Kim 2023 (J Example) [10-1234-ab-5678].pdf

Files with no such bracket group are skipped — callers that need them must
locate them another way.

Use this module from any batch script or pipeline that needs to find a PDF
by identifier. Do NOT reinvent the resolution with shell globs (the brackets
are shell character classes and you will get the wrong file).
"""

from __future__ import annotations

import re
from pathlib import Path

from paper_prep import naming

_BRACKET_WORD = re.compile(r"\[([^\]\s]+)[^\]]*\]")


def parse_token(filename: str) -> str | None:
    """Extract the identifier token from a corpus filename, or None if not parseable.

    Looks for the LAST `[...]` group whose first word is an identifier and
    returns that identifier's token.
    """
    tokens = [t for t in map(naming.token, _BRACKET_WORD.findall(filename)) if naming.scheme_of(t)]
    if not tokens:
        return None
    return tokens[-1]


def build_pdf_index(pdf_dir: Path) -> dict[str, Path]:
    """Scan pdf_dir for `*.pdf` files and return {token: Path}.

    Files without a parseable identifier are silently skipped. Two files
    claiming the same identifier raise ValueError — that's a corpus-curation
    bug the caller must fix before proceeding.
    """
    pdf_dir = Path(pdf_dir)
    index: dict[str, Path] = {}
    collisions: dict[str, list[Path]] = {}

    for pdf in sorted(pdf_dir.glob("*.pdf")):
        token = parse_token(pdf.name)
        if token is None:
            continue
        if token in index:
            collisions.setdefault(token, [index[token]]).append(pdf)
        else:
            index[token] = pdf

    if collisions:
        msgs = [
            f"  {naming.scheme_of(token)} {token}: {[str(p) for p in paths]}"
            for token, paths in collisions.items()
        ]
        raise ValueError(
            f"PDF index collisions in {pdf_dir}:\n" + "\n".join(msgs)
        )

    return index


