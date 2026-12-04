#!/usr/bin/env python3
"""GMO Coin API docs helper for the gmocoin-api-changelog-sync skill.

Subcommands:
  changelog    List changelog entries (更新履歴) as Markdown or JSON.
  section      Print one or more doc sections (by anchor id) as Markdown:
               description, Parameters / Response tables and the JSON
               response example. Other-language request samples are dropped.
  pending      List changelog entries not yet brought into the code: newer than
               the baseline and not recorded by any "GMO-Changelog:" trailer.
  synced       Print the dates recorded in git history via commit trailers
               ("GMO-Changelog: YYYY-MM-DD", one per date) and the baseline
               ("GMO-Changelog-Baseline: YYYY-MM-DD": entries up to and
               including that date are treated as already handled).

The docs page is fetched once and cached for an hour in a per-user
directory, $XDG_CACHE_HOME/gmo-docs or ~/.cache/gmo-docs (override with
--cache-dir, force a fetch with --refresh).
Only the Python standard library is used. Run with `python3 -I`.
"""

from __future__ import annotations

import argparse
import html
import json
import os
import re
import subprocess
import sys
import tempfile
import time
import urllib.request
from html.parser import HTMLParser

DOC_URLS = {
    "ja": "https://api.coin.z.com/docs/",
    "en": "https://api.coin.z.com/docs/en/",
}
CACHE_TTL_SECONDS = 3600
TRAILER_KEY = "GMO-Changelog"
BASELINE_KEY = "GMO-Changelog-Baseline"
DATE_RE = re.compile(r"^\d{4}-\d{2}-\d{2}$")


# --------------------------------------------------------------------------
# Fetching
# --------------------------------------------------------------------------

def load_html(args: argparse.Namespace) -> str:
    if args.html:
        with open(args.html, encoding="utf-8") as f:
            return f.read()
    # Per-user cache (not a shared temp dir), so no other user can plant a
    # cached page for us to read.
    cache_root = os.environ.get("XDG_CACHE_HOME") or os.path.join(os.path.expanduser("~"), ".cache")
    cache_dir = args.cache_dir or os.path.join(cache_root, "gmo-docs")
    os.makedirs(cache_dir, mode=0o700, exist_ok=True)
    st = os.stat(cache_dir)
    if st.st_uid != os.getuid() or st.st_mode & 0o077:
        sys.exit(f"refusing to use cache dir {cache_dir}: it must be owned by you with mode 0700")
    path = os.path.join(cache_dir, f"{args.lang}.html")
    fresh = (os.path.isfile(path) and not os.path.islink(path)
             and time.time() - os.path.getmtime(path) < CACHE_TTL_SECONDS)
    if args.refresh or not fresh:
        req = urllib.request.Request(DOC_URLS[args.lang], headers={"User-Agent": "gmo-docs-helper"})
        with urllib.request.urlopen(req, timeout=60) as res:
            body = res.read().decode("utf-8")
        fd, tmp = tempfile.mkstemp(dir=cache_dir, suffix=".tmp")
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            f.write(body)
        os.replace(tmp, path)
        return body
    with open(path, encoding="utf-8") as f:
        return f.read()


# --------------------------------------------------------------------------
# HTML -> Markdown (small, purpose-built converter)
# --------------------------------------------------------------------------

HEADINGS = {"h1": "#", "h2": "##", "h3": "###", "h4": "####", "h5": "####", "h6": "####"}


class MarkdownConverter(HTMLParser):
    """Converts the slate-style docs HTML into compact Markdown.

    keep_links: render internal links as "text (#anchor)" so the reader can
    jump to the related section with the `section` subcommand.
    """

    def __init__(self, keep_links: bool = True) -> None:
        super().__init__(convert_charrefs=True)
        self.keep_links = keep_links
        self.out: list[str] = []
        self.skip_depth = 0          # inside a non-JSON <pre>
        self.in_pre = False
        self.href_stack: list[str | None] = []
        self.table: list[list[str]] | None = None
        self.row: list[str] | None = None
        self.cell: list[str] | None = None

    # -- helpers ---------------------------------------------------------
    def _emit(self, text: str) -> None:
        if self.cell is not None:
            self.cell.append(text)
        else:
            self.out.append(text)

    def _block(self, prefix: str = "") -> None:
        self._emit("\n\n" + prefix)

    # -- parser callbacks --------------------------------------------------
    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if self.skip_depth:
            if tag == "pre":
                self.skip_depth += 1
            return
        if tag == "pre":
            cls = a.get("class") or ""
            if "json" in cls.split():
                self.in_pre = True
                self._block("```json\n")
            else:
                self.skip_depth = 1
            return
        if tag in HEADINGS:
            level = HEADINGS[tag]
            # only h1/h2 ids are meaningful anchors (h3+ ids are auto-numbered)
            anchor = a.get("id") if tag in ("h1", "h2") else None
            self._block(level + " ")
            if anchor:
                self.href_stack.append(None)
                self._pending_anchor = anchor
            return
        if tag in ("p", "div", "blockquote", "ul", "ol"):
            self._block()
        elif tag == "li":
            self._emit("\n- ")
        elif tag == "br":
            self._emit(" / " if self.cell is not None else "\n")
        elif tag == "code" and not self.in_pre:
            self._emit("`")
        elif tag == "strong":
            pass
        elif tag == "a":
            href = a.get("href")
            self.href_stack.append(href if href and href.startswith("#") else None)
        elif tag == "table":
            self.table = []
        elif tag == "tr" and self.table is not None:
            self.row = []
        elif tag in ("td", "th") and self.row is not None:
            self.cell = []

    def handle_endtag(self, tag):
        if self.skip_depth:
            if tag == "pre":
                self.skip_depth -= 1
            return
        if tag == "pre" and self.in_pre:
            self.in_pre = False
            self._emit("\n```")
            return
        if tag in HEADINGS:
            anchor = getattr(self, "_pending_anchor", None)
            if anchor:
                self._emit(f"  {{#{anchor}}}")
                self._pending_anchor = None
                if self.href_stack:
                    self.href_stack.pop()
            self._block()
        elif tag == "code" and not self.in_pre:
            self._emit("`")
        elif tag == "a":
            href = self.href_stack.pop() if self.href_stack else None
            if href and self.keep_links:
                self._emit(f" ({href})")
        elif tag in ("td", "th") and self.cell is not None and self.row is not None:
            text = re.sub(r"\s+", " ", "".join(self.cell)).strip().replace("|", "\\|")
            self.row.append(text)
            self.cell = None
        elif tag == "tr" and self.row is not None and self.table is not None:
            self.table.append(self.row)
            self.row = None
        elif tag == "table" and self.table is not None:
            rows = [r for r in self.table if any(c for c in r)]
            self.table = None
            if rows:
                width = max(len(r) for r in rows)
                rows = [r + [""] * (width - len(r)) for r in rows]
                lines = ["| " + " | ".join(rows[0]) + " |", "|" + "---|" * width]
                lines += ["| " + " | ".join(r) + " |" for r in rows[1:]]
                self._block("\n".join(lines))
                self._block()

    def handle_data(self, data):
        if self.skip_depth:
            return
        if self.in_pre:
            self._emit(data)
        else:
            self._emit(re.sub(r"\s+", " ", data))

    def markdown(self) -> str:
        # normalise whitespace outside ```json fences only, so the JSON
        # examples keep their indentation
        parts = re.split(r"(```json\n.*?\n```)", "".join(self.out), flags=re.S)
        for i in range(0, len(parts), 2):
            t = re.sub(r"[ \t]+\n", "\n", parts[i])
            t = re.sub(r"\n[ \t]+(?=[^\s-])", "\n", t)
            parts[i] = re.sub(r"\n{3,}", "\n\n", t)
        for i in range(1, len(parts), 2):
            parts[i] = re.sub(r"\n\s*\n```$", "\n```", parts[i])
        return "".join(parts).strip() + "\n"


def to_markdown(fragment: str, keep_links: bool = True) -> str:
    conv = MarkdownConverter(keep_links=keep_links)
    conv.feed(fragment)
    conv.close()
    return conv.markdown()


# --------------------------------------------------------------------------
# Changelog parsing
# --------------------------------------------------------------------------

def changelog_html(doc: str) -> str:
    start = doc.find("id='changelogs'")
    if start < 0:
        start = doc.find('id="changelogs"')
    if start < 0:
        sys.exit("changelog section (id='changelogs') not found: the docs layout may have changed")
    end = doc.find("<h1 ", start + 10)
    return doc[start: end if end > 0 else len(doc)]


H3_RE = re.compile(r"<h3 id=['\"]([^'\"]+)['\"]>(.*?)</h3>", re.S)
ITEM_RE = re.compile(r"<div class=['\"]list-changelogs['\"]>(.*?)</div>(.*?)(?=<div class=['\"]list-changelogs|\Z)", re.S)
LI_RE = re.compile(r"<li>(.*?)</li>", re.S)
HREF_RE = re.compile(r"href=['\"]#([^'\"]+)['\"]")


def inline_text(fragment: str) -> str:
    fragment = re.sub(r"<code>(.*?)</code>", r"`\1`", fragment, flags=re.S)
    fragment = re.sub(r"<[^>]+>", "", fragment)
    text = html.unescape(fragment)
    text = re.sub(r"\s+", " ", text).strip()
    return re.sub(r"`\s+`", "` `", text)


def parse_changelog(doc: str) -> list[dict]:
    section = changelog_html(doc)
    heads = list(H3_RE.finditer(section))
    entries = []
    for i, m in enumerate(heads):
        date = inline_text(m.group(2)).split()[0]
        if not DATE_RE.match(date):
            continue
        body_end = heads[i + 1].start() if i + 1 < len(heads) else len(section)
        body = section[m.end(): body_end]
        items = []
        for im in ITEM_RE.finditer(body):
            head_html, rest = im.group(1), im.group(2)
            items.append({
                "title": inline_text(head_html),
                "anchors": HREF_RE.findall(head_html),
                "details": [inline_text(li) for li in LI_RE.findall(rest)],
            })
        entries.append({"date": date, "anchor": m.group(1), "items": items})
    return entries


def filter_entries(entries, since=None, until=None, dates=None):
    out = []
    for e in entries:
        if since and e["date"] <= since:
            continue
        if until and e["date"] > until:
            continue
        if dates and e["date"] not in dates:
            continue
        out.append(e)
    return out


def render_changelog_md(entries: list[dict]) -> str:
    lines = []
    for e in entries:
        lines.append(f"## {e['date']}")
        for it in e["items"]:
            anchors = " ".join(f"#{a}" for a in it["anchors"])
            lines.append(f"- {it['title']}" + (f"  [{anchors}]" if anchors else ""))
            for d in it["details"]:
                lines.append(f"  - {d}")
        lines.append("")
    return "\n".join(lines)


# --------------------------------------------------------------------------
# Sections
# --------------------------------------------------------------------------

def section_html(doc: str, anchor: str) -> str:
    m = re.search(r"<(h[12]) id=['\"]%s['\"]>" % re.escape(anchor), doc)
    if not m:
        sys.exit(f"anchor '{anchor}' not found (anchors are h1/h2 ids such as 'assets', 'order', 'error-code')")
    level = m.group(1)
    stop = r"<h1 " if level == "h1" else r"<h[12] "
    nxt = re.compile(stop).search(doc, m.end())
    return doc[m.start(): nxt.start() if nxt else len(doc)]


# --------------------------------------------------------------------------
# Git
# --------------------------------------------------------------------------

def trailer_dates(rev: str, key: str) -> list[str]:
    fmt = f"%(trailers:key={key},valueonly,separator=%x0a)"
    try:
        out = subprocess.run(["git", "log", rev, f"--format={fmt}"],
                             capture_output=True, text=True, check=True).stdout
    except (subprocess.CalledProcessError, FileNotFoundError) as e:
        sys.exit(f"git log failed: {e}")
    return sorted({d.strip() for d in out.split() if DATE_RE.match(d.strip())})


def sync_state(rev: str) -> tuple[str | None, list[str]]:
    """(baseline, recorded dates). The newest baseline wins."""
    baselines = trailer_dates(rev, BASELINE_KEY)
    return (baselines[-1] if baselines else None), trailer_dates(rev, TRAILER_KEY)


# --------------------------------------------------------------------------
# CLI
# --------------------------------------------------------------------------

def main() -> None:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--lang", choices=sorted(DOC_URLS), default="ja")
    p.add_argument("--html", help="read the docs from this local HTML file instead of fetching")
    p.add_argument("--cache-dir")
    p.add_argument("--refresh", action="store_true", help="ignore the cache and fetch again")
    sub = p.add_subparsers(dest="cmd", required=True)

    c = sub.add_parser("changelog", help="list changelog entries")
    c.add_argument("--since", help="only entries strictly newer than this date (YYYY-MM-DD)")
    c.add_argument("--until", help="only entries up to and including this date")
    c.add_argument("--date", action="append", help="only this date (repeatable)")
    c.add_argument("--limit", type=int, help="at most N entries (newest first)")
    c.add_argument("--oldest-first", action="store_true")
    c.add_argument("--format", choices=["md", "json"], default="md")

    s = sub.add_parser("section", help="print doc sections as Markdown")
    s.add_argument("anchors", nargs="+")

    g = sub.add_parser("synced", help="baseline and dates recorded via commit trailers")
    g.add_argument("--rev", default="HEAD")

    pd = sub.add_parser("pending", help="changelog entries not yet brought into the code")
    pd.add_argument("--rev", default="HEAD")
    pd.add_argument("--format", choices=["md", "json", "dates"], default="md")

    args = p.parse_args()

    if args.cmd == "synced":
        baseline, dates = sync_state(args.rev)
        print(f"baseline: {baseline or '(none)'}")
        print("recorded: " + (" ".join(dates) if dates else "(none)"))
        if not baseline:
            print(f"no '{BASELINE_KEY}:' trailer yet: this is the first run, decide the baseline first",
                  file=sys.stderr)
            sys.exit(1)
        return

    doc = load_html(args)
    if args.cmd == "pending":
        baseline, dates = sync_state(args.rev)
        if not baseline:
            sys.exit(f"no '{BASELINE_KEY}:' trailer in {args.rev} history: first run, "
                     "decide the baseline first (see SKILL.md)")
        recorded = set(dates)
        entries = [e for e in parse_changelog(doc)
                   if e["date"] > baseline and e["date"] not in recorded]
        entries.reverse()  # oldest first: the order to implement them in
        if args.format == "json":
            print(json.dumps(entries, ensure_ascii=False, indent=2))
        elif args.format == "dates":
            print("\n".join(e["date"] for e in entries))
        else:
            print(f"<!-- baseline {baseline}, recorded {len(recorded)} date(s) -->")
            print(render_changelog_md(entries) or "(nothing pending)")
        return
    if args.cmd == "changelog":
        entries = filter_entries(parse_changelog(doc), args.since, args.until, set(args.date or []))
        if args.limit:
            entries = entries[: args.limit]
        if args.oldest_first:
            entries = list(reversed(entries))
        if args.format == "json":
            print(json.dumps(entries, ensure_ascii=False, indent=2))
        else:
            print(render_changelog_md(entries) or "(no entries)")
    elif args.cmd == "section":
        for a in args.anchors:
            print(to_markdown(section_html(doc, a)))
            print("\n---\n")


if __name__ == "__main__":
    main()
