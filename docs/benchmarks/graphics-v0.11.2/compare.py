"""Compare the release builds using their measured window counters and stack profiles."""

import csv
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "window-allocations"))
from analyze import load


def read(version, name):
    stem = f"{version}/{name}"
    log = Path(stem + ".log").read_text()
    counters = dict(field.split("=") for field in log.splitlines()[0].split())
    cadence = next(s for s in log.splitlines() if s.startswith("all cadence "))
    m = dict(re.findall(r"\b(\w+)=(\d+)", log))
    cap, vsync, kind = name.split("-")
    assert counters["cap"] == cap and (counters["vsync"] == "true") == (vsync == "on")
    assert int(m["frames"]) == 1200 and int(m["draws"]) >= int(m["submits"]) >= int(
        m["uploads"]
    )
    assert int(m["pad_polls"]) in (0, int(m["polls"])), f"Device changed in {stem}"
    size = int(m["total_B"])
    seconds = float(counters["seconds"])
    result = dict(
        version=version,
        cap=cap,
        vsync=vsync,
        profile=kind,
        seconds=seconds,
        polls=int(m["polls"]),
        hz=int(m["polls"]) / seconds,
        mapped=int(m["pad_polls"]) > 0,
        draws=int(m["draws"]),
        submits=int(m["submits"]),
        uploads=int(m["uploads"]),
        allocated_B=size,
        MiB=size / 2**20,
        bytes_per_draw=size / int(m["draws"]),
        allocations=int(m["objects"]),
        gc=int(m["gc"]),
        catchups=int(m["catchup_ticks"]),
        p99_ms=float(re.search(r"p99=([\d.]+)", cadence)[1]),
        over25=int(re.search(r">25ms=(\d+)", cadence)[1]),
    )
    if kind == "full":
        groups, sites, _ = load(stem, m)
        gamepad = sum(
            size for site, size in sites.items() if site.startswith("internal/gamepad.")
        )
        result.update(
            metal_B=groups["Metal"],
            ui_B=groups["UI"],
            gamepad_B=gamepad,
            other_stack_B=sum(groups.values()) - groups["Metal"] - groups["UI"] - gamepad,
        )
    return result


def compare():
    rows = []
    for name in (
        "120-on-full",
        "120-off-full",
        "60-on-full",
        "60-off-full",
        "120-on-control",
    ):
        old, new = [read(v, name) for v in ("v0.11.1", "v0.11.2")]
        assert old["mapped"] == new["mapped"], f"Controller mapping differs for {name}"
        rows.extend((old, new))
        change = (new["allocated_B"] / old["allocated_B"] - 1) * 100
        print(f"{name}  {old['MiB']:.2f} to {new['MiB']:.2f} MiB ({change:+.2f}%)")
    with open("allocations.csv", "w", newline="") as out:
        writer = csv.DictWriter(out, fieldnames=rows[0].keys(), lineterminator="\n")
        writer.writeheader()
        for row in rows:
            writer.writerow(
                {k: round(v, 6) if isinstance(v, float) else v for k, v in row.items()}
            )


if __name__ == "__main__":
    compare()
