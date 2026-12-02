# Extreme gateway performance

Local data: disabled MASI path ~50 ?s, applied ~82 ?s on the benchmark fixture; long agent request ~693?742 ?s; shape fingerprint ~47.6 ?s at 150 KB; pool selection 66?154 ns; table update ~102 ns. These are same-host, interleaved measurements, not a controlled 1 KiB?8 MiB campaign and not GPU latency.

No material ordinary-path regression was observed in the pre-existing suite, but a full matched campaign is NOT RUN.
