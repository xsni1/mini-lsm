## Compaction

Compaction directly relates to WA (Write amplification) and RA (Read amplification) of the storage engine.
Two extreme examples:
1. If we never compact SSTables then WA is 1x (besides WAL insert)
2. If we compact SSTables every single time when memtable is flushed to the disk - let's say we iteratively flush 100 memtables, we do compaction of 2, 3, 4... files - 5000 SSTs writes, which means 50x WA.

WA literally speaking is how much more bytes are written when writing some user data.
(physical bytes written) / (user/logical bytes written)

RA is how many disk pages are read during a single read

Space amplification is how much more space we need to store a byte

WA is never 1.0 as we always write to WAL. Each time a this piece of byte in SSTable is written on disk due to compaction write amplification raises.

Generally speaking to calculate WA - writes / flushes - we essentialy know how many times in total has SSTable been written/flushed to disk. by dividing that by just flushes, we know write amplification as each write after flush is "additional" in a sense (Extra work beyond the initial flush).

https://github.com/facebook/rocksdb/wiki/Leveled-Compaction
https://www.bitsxpages.com/p/understanding-lsm-trees-via-read
https://disc-projects.bu.edu/lethe/
