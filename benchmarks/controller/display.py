"""Associate each tap with the first subsequent submission that reached the display."""
import bisect
import sys

taps, frames = [], []
for line in open(sys.argv[1]):
    fields = line.split()
    if fields[0] == 'tap':
        _, block, n, wall, media, wait, mapped = fields
        taps.append((int(block), int(n), int(wall), float(media), int(wait)/1e6, mapped))
    elif fields[0] == 'frame':
        frames.append((int(fields[1]), float(fields[2])))
frames.sort()
assert len(taps) == 160
print('block,tap,button,vsync,mapped,poll_wait_ms,sample_to_display_ms,total_ms,skipped')
for block, n, wall, media, wait, mapped in taps:
    i = j = bisect.bisect_left(frames, (wall, 0))
    while frames[j][1] == 0:
        j += 1
    latency = (frames[j][1] - media)*1000
    assert latency > 0
    button = ['left','right','rotate','drop'][n%4]
    mode = 'on' if block in (0,3) else 'off'
    print(f'{block},{n},{button},{mode},{mapped},{wait:.5f},{latency:.5f},{wait+latency:.5f},{j-i}')
