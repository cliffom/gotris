"""Summarize the saved profiles or a fresh reproduction from the current directory."""

import csv
import gzip
import re
from collections import Counter
from pathlib import Path

EBITEN = "github.com/hajimehoshi/ebiten/v2"
TURBO = "github.com/cliffom/turbo-graphics"
INCLUSIVE = {
    "purego": "github.com/ebitengine/purego",
    "objc.ID.Send": "objc.ID.Send",
    "Metal DrawTriangles": "(*Graphics).DrawTriangles",
    "Turbo Update": "(*window).Update ",
    "Turbo Draw": "(*window).Draw ",
}


def nearest(stack):
    """Assign each stack to one subsystem, looking outward from the allocation."""
    for frame in stack.split(";"):
        if frame.startswith(EBITEN + "."):
            return "Other Ebitengine", frame
        if frame.startswith(EBITEN + "/"):
            frame = frame[len(EBITEN) + 1 :]
            package = frame.split(".")[0]
            if package.startswith("internal/graphicsdriver/metal"):
                return "Metal", frame
            if package in ("internal/glfw", "internal/cocoa", "internal/ui"):
                return "UI", frame
            return "Other Ebitengine", frame
        if frame.startswith(TURBO):
            return "Turbo Graphics", frame
        if frame.startswith("main."):
            return "Gotris / probe", frame
    return "Other stacks", "Other stacks"


def load(name, metrics):
    groups, sites, inclusive = Counter(), Counter(), Counter()
    raw = Path(name + ".csv")
    data = (
        raw.open() if raw.exists() else gzip.open("profiles/" + name + ".csv.gz", "rt")
    )
    with data:
        for row in csv.DictReader(data):
            size, stack = int(row["bytes"]), row["stack"]
            group, site = nearest(stack)
            groups[group] += size
            sites[site] += size
            for label, pattern in INCLUSIVE.items():
                if pattern in stack:
                    inclusive[label] += size
    if sum(groups.values()) != int(metrics["stack_B"]):
        raise ValueError(f"Profile and log disagree for {name}")
    return groups, sites, inclusive


def summarize():
    profiles = {}
    print(
        "Run  polls  draws  uploads  redraws  catch-up  MiB  B/poll  allocations  GCs"
    )
    for log in sorted(Path(".").glob("*-o*-*.log")):
        text = log.read_text()
        m = dict(re.findall(r"\b(\w+)=(\d+)", text))
        if "all cadence" not in text:
            raise ValueError(f"Incomplete replay in {log}")
        size = int(m["total_B"])
        print(
            log.stem,
            m["polls"],
            m["draws"],
            m["uploads"],
            m["redraws"],
            m["catchup_ticks"],
            f"{size / 2**20:.3f}",
            f"{size / int(m['polls']):.2f}",
            m["objects"],
            m["gc"],
        )
        if log.stem.endswith("-full"):
            profiles[log.stem] = (size, *load(log.stem, m))

    for vsync in ("on", "off"):
        low, a, sites_a, incl_a = profiles[f"60-{vsync}-full"]
        high, b, sites_b, incl_b = profiles[f"120-{vsync}-full"]
        print(
            f"\nVSync {vsync} | bytes at 60 FPS, bytes at 120 FPS, difference, share of difference"
        )
        for title, first, second in [
            ("Exclusive subsystem totals", a, b),
            ("Overlapping call stacks", incl_a, incl_b),
        ]:
            print(title)
            for key in sorted(first.keys() | second.keys()):
                change = second[key] - first[key]
                share = f"{change / (high - low):.3%}" if high != low else "n/a"
                print(key, first[key], second[key], change, share)
        print("Largest increases by nearest library frame (bytes)")
        for site, size in (sites_b - sites_a).most_common(14):
            print(size, site)


if __name__ == "__main__":
    summarize()
