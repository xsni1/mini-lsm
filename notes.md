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


- prometheus tsdb, calls fsync on WAL every minute + when closing a segment

## Important implementation things

Writes have to go to WAL before memtable, otherwise crash between Put() and WAL write loses data.

When memtable gets too big, it should become immutable and new writes should go to a new memtable. This switch has to be atomic-ish, readers should not see some half-switched state.

Flushing memtable to SST:
1. build sorted SST
2. sync SST file
3. record it in manifest
4. only then publish / rely on it as durable state

Manifest is basically source of truth for LSM metadata after restart. It should know about flushes and compactions.

During compaction order matters:
1. create new SSTs
2. fsync them
3. write manifest record with new SSTs and removed SSTs
4. only after that remove old SST files

L0 can have overlapping ranges and should be checked newest-to-oldest. Lower levels ideally should not overlap inside the same level.

Read path priority should be newest first:
1. current memtable
2. immutable memtables, newest first
3. L0, newest first
4. lower levels

Iterator merging has to deduplicate keys. If the same key exists in multiple places, newer value wins and older copies should be skipped.

SST metadata needs at least block offset + first key + last key, otherwise seeking means too much scanning.

Recovery should replay manifest first to rebuild SST state, then WAL to recover unflushed memtable data.

Good bugs to test for:
1. same key in memtable and SST
2. same key in multiple L0 SSTs
3. same key after compaction
4. scan order with duplicates
5. restart after flush
6. restart before flush (WAL only)
