"""How a paper is named: its identifier, that identifier's scheme, and its token.

A paper names one identifier under one of four schemes. The identifier's token
is the identifier lowercased, each run of characters other than a-z and 0-9
made one `-`, with none at either end:

    scheme  identifier       token
    doi     10.1234/ab.5678  10-1234-ab-5678
    pmid    12345678         12345678
    pmcid   PMC1234567       pmc1234567
    arxiv   2401.01234v2     2401-01234v2

A paper's id is `<firstauthor>_<year>_<token>`, as `smith_2024_12345678`, and
its PDF's last `[...]` group starts with the token or the identifier, as
`Smith 2024 (J Example) [12345678].pdf`. The id is a display key: the bundle's
`manifest.json` holds `identifier` and `scheme`, and a reader resolves the
paper from those.
"""

from __future__ import annotations

import argparse
import re
from collections.abc import Mapping

# Each scheme's tokens, whole. No token is two schemes'.
_TOKENS = {
    "doi": re.compile(r"10-\d{4,9}-[a-z0-9-]+"),
    "pmid": re.compile(r"[1-9]\d{0,8}"),
    "pmcid": re.compile(r"pmc\d+"),
    "arxiv": re.compile(r"\d{4}-\d{4,5}(v\d+)?|[a-z]+(-[a-z]+)*-\d{7}(v\d+)?"),
}
SCHEMES = tuple(_TOKENS)
_OTHER = re.compile(r"[^a-z0-9]+")


def token(text: str) -> str:
    """`text` lowercased, each run of characters other than a-z and 0-9 one `-`,
    with none at either end."""
    return _OTHER.sub("-", text.lower()).strip("-")


def scheme_of(tok: str) -> str | None:
    """The scheme whose identifiers have token `tok`, or None."""
    return next((s for s, tokens in _TOKENS.items() if tokens.fullmatch(tok)), None)


def identify(entry: Mapping[str, object]) -> tuple[str, str]:
    """The `(scheme, identifier)` that `entry` names under its one scheme key.

    `entry` is a subset paper, as `{"doi": "10.1234/ab.5678", "survey_key": ...}`,
    or the parsed arguments `add_arguments` declares.
    """
    named = [(s, str(entry[s])) for s in SCHEMES if entry.get(s) is not None]
    if len(named) != 1:
        raise ValueError(f"a paper names one of {', '.join(SCHEMES)}, not {len(named)}")
    scheme, identifier = named[0]
    if scheme_of(token(identifier)) != scheme:
        raise ValueError(f"{identifier!r} is not a valid {scheme}")
    return scheme, identifier


def add_arguments(parser: argparse.ArgumentParser) -> None:
    """Declare `--doi`, `--pmid`, `--pmcid` and `--arxiv`, of which a run names one."""
    group = parser.add_mutually_exclusive_group(required=True)
    for scheme in SCHEMES:
        group.add_argument(f"--{scheme}", help=f"The paper's identifier, if it is a {scheme}")
