## mini-lsm

Wrote a very simple LSM to understand the intuition behind LSM and its inner working.

- WAL persists writes before they reach the memtable, so unflushed data can be replayed after restart.
- Manifest stores LSM metadata changes, currently flush and compaction records, so SSTable state can be rebuilt after restart.
- Current compaction strategy is simple leveled compaction. L0 is compacted after enough L0 SSTables accumulate, and lower levels are compacted based on level size ratio.
- Block format: entries are stored as `key_len | key | value_len | value`, followed by entry offsets and the number of entries.
- SST format: data blocks first, then block metadata (`offset`, `first_key`, `last_key`), then the metadata offset at the end of the file.

Vibe coded UI to visualize inner state of the LSM:
![alt text](image.png)
