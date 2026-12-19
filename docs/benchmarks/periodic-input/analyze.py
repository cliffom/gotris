"""Analyze paired replay logs. Latency values are in milliseconds."""

from bisect import bisect_left
import csv
import gzip
from pathlib import Path
from statistics import mean, median
import sys


def save(name, rows):
    with open(name + ".csv", "w", newline="") as file:
        out = csv.DictWriter(
            file,
            fieldnames=list(dict.fromkeys(k for r in rows for k in r)),
            lineterminator="\n",
        )
        out.writeheader()
        for row in rows:
            out.writerow(
                {k: round(v, 6) if isinstance(v, float) else v for k, v in row.items()}
            )


def read(path):
    mode, run = path.name.split(".")[:2]
    taps = []
    frames = []
    with gzip.open(path, "rt") if path.suffix == ".gz" else path.open() as log:
        lines = log.readlines()
    for line in lines:
        f = line.split()
        if not f:
            continue
        if f[0] == "frame":
            frames.append((int(f[1]), float(f[2])))
        if f[0] == "tap":
            taps.append(f[1:])
        if f[0] == "probe":
            cap, polls, mapped, elapsed = map(int, f[1:])
        if f[0] == "draws":
            draws, submits, uploads = map(int, f[1:])
    assert (
        cap == 120
        and len(taps) == 120
        and len(frames) > 0
        and draws >= submits >= uploads
    )
    assert (mode == "stock") == (draws == submits)
    frames.sort()
    rows = []
    prev = -1
    for idx, t in enumerate(taps):
        i, due, width, sample, update, draw, wall = map(int, t[:-1])
        media = float(t[-1])
        assert idx == i and width == (30000000 if i < 80 else 8000000)
        row = dict(
            mode=mode,
            run=int(run),
            tap=i,
            action=["left", "right", "rotate", "drop"][i % 4],
            width_ms=int(width / 1e6),
            due_ms=due / 1e6,
            hit=int(sample > 0),
        )
        if sample:
            assert due <= sample < due + width and sample <= update <= draw
            first = j = bisect_left(frames, (wall, 0))
            while j < len(frames) and frames[j][1] == 0:
                j += 1
            assert prev < j < len(frames)
            prev = j
            present = 1000 * (frames[j][1] - media)
            assert present > 0
            row.update(
                poll_ms=(sample - due) / 1e6,
                wait_ms=(update - sample) / 1e6,
                update_draw_ms=(draw - update) / 1e6,
                draw_present_ms=present,
                to_update_ms=(update - due) / 1e6,
                total_ms=(draw - due) / 1e6 + present,
                zero_timestamps=j - first,
            )
        else:
            assert not (update or draw)
        rows.append(row)
    return rows, dict(
        mode=mode,
        run=int(run),
        polls=polls,
        seconds=elapsed / 1e9,
        hz=(polls - 1) * 1e9 / elapsed,
        mapped=mapped,
        draws=draws,
        submits=submits,
        uploads=uploads,
        callbacks=len(frames),
    )


def stats(rows):
    hits = [r for r in rows if r["hit"]]
    t = sorted(r["total_ms"] for r in hits)

    def avg(key):
        return mean(r[key] for r in hits)

    return dict(
        scheduled=len(rows),
        hits=len(hits),
        hit_pct=100 * len(hits) / len(rows),
        mean_poll=avg("poll_ms"),
        mean_wait=avg("wait_ms"),
        mean_update=avg("to_update_ms"),
        mean_draw_present=avg("draw_present_ms"),
        mean_ms=mean(t),
        median_ms=median(t),
        p95_ms=t[len(t) * 95 // 100],
        p99_ms=t[len(t) * 99 // 100],
        max_ms=max(t),
        zero_timestamps=sum(r["zero_timestamps"] for r in hits),
    )


paths = sorted(Path(".").glob("*.[1-4].log")) or sorted(
    Path(".").glob("*.[1-4].log.gz")
)
rows = []
runs = []
for path in paths:
    r, s = read(path)
    rows.extend(r)
    runs.append(s)
    print(
        path,
        round(s["hz"], 2),
        s["submits"],
        s["draws"],
        s["mapped"],
        [
            (
                ss["hits"],
                round(ss["mean_ms"], 3),
                round(ss["p95_ms"], 3),
                ss["zero_timestamps"],
            )
            for ss in map(stats, [r[:80], r[80:]])
        ],
    )
if "--partial" in sys.argv:
    sys.exit()
assert len(runs) == 8
for run in range(1, 5):
    pair = [s for s in runs if s["run"] == run]
    if not (
        all(s["mapped"] == 0 for s in pair)
        or all(s["mapped"] == s["polls"] for s in pair)
    ):
        sys.exit(f"Controller mapping changed during pair {run}. Repeat both runs.")
save("runs", runs)
save("taps", rows)
summary = []
pairs = []
per_run = []
for width in (30, 8):
    groups = {}
    for mode in ["stock", "periodic"]:
        sample = [r for r in rows if r["width_ms"] == width and r["mode"] == mode]
        groups[mode] = sample
        summary.append(dict(mode=mode, width_ms=width, **stats(sample)))
        for run in range(1, 5):
            per_run.append(
                dict(
                    mode=mode,
                    width_ms=width,
                    run=run,
                    **stats([r for r in sample if r["run"] == run]),
                )
            )
    for a, b in zip(groups["stock"], groups["periodic"]):
        assert (a["run"], a["tap"], a["due_ms"]) == (b["run"], b["tap"], b["due_ms"])
        if a["hit"] and b["hit"]:
            pairs.append(
                dict(
                    run=a["run"],
                    tap=a["tap"],
                    width_ms=width,
                    delta_ms=b["total_ms"] - a["total_ms"],
                    delta_update_ms=b["to_update_ms"] - a["to_update_ms"],
                    delta_present_ms=b["draw_present_ms"] - a["draw_present_ms"],
                )
            )
    common = [r["delta_ms"] for r in pairs if r["width_ms"] == width]
    print(
        width,
        "matched",
        len(common),
        "delta mean",
        mean(common),
        "median",
        median(common),
    )
save("summary", summary)
save("per-run", per_run)
save("pairs", pairs)
