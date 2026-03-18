const esc = value => String(value ?? '').replace(/[&<>"']/g, ch => ({
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
}[ch]));

const fmtBytes = bytes => {
  if (!bytes) return '0 B';
  const units = ['B', 'KiB', 'MiB', 'GiB'];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  return value.toFixed(value >= 10 || unit === 0 ? 0 : 1) + ' ' + units[unit];
};

const metric = (label, value) => '<div class="card"><div class="muted">' + label + '</div><div class="metric">' + value + '</div></div>';

const sstRows = ssts => {
  if (!ssts.length) return '<div class="empty">No SSTables</div>';
  return '<div class="row thead"><div>ID</div><div>Path</div><div>Size</div><div>Blocks</div><div>First key</div><div>Last key</div></div>' +
    ssts.map(sst => '<div class="row"><div><span class="pill">#' + sst.id + '</span></div><div><code>' + esc(sst.path) + '</code></div><div>' + fmtBytes(sst.size_bytes) + '</div><div>' + sst.blocks + '</div><div><code>' + esc(sst.first_key) + '</code></div><div><code>' + esc(sst.last_key) + '</code></div></div>').join('');
};

async function loadState() {
  const response = await fetch('/state', { cache: 'no-store' });
  const state = await response.json();

  document.getElementById('updated').textContent = 'last updated ' + new Date().toLocaleTimeString();
  document.getElementById('metrics').innerHTML = [
    metric('Current memtable', fmtBytes(state.memtable_approx_size)),
    metric('Immutable memtables', state.immutable_memtables.length),
    metric('Live SSTables', state.sstable_count),
    metric('Next SST ID', state.next_sst_id),
  ].join('');

  document.getElementById('paths').innerHTML = '<div><span class="muted">SST pattern</span> <code>' + esc(state.memtables_path) + '</code></div><div><span class="muted">Manifest</span> <code>' + esc(state.manifest_path) + '</code></div>';

  const imm = state.immutable_memtables.map((m, i) => '<div class="row"><div><span class="pill">imm #' + i + '</span></div><div>' + fmtBytes(m.approx_size) + '</div></div>').join('');
  document.getElementById('memtables').innerHTML = '<div class="row"><div><span class="pill">active</span></div><div>' + fmtBytes(state.memtable_approx_size) + '</div></div>' + (imm || '<div class="empty">No immutable memtables</div>');

  document.getElementById('l0').innerHTML = sstRows(state.l0_sstables);
  document.getElementById('levels').innerHTML = state.levels.map(level => '<section class="section"><h2>L' + level.level + ' <span class="muted">(' + level.sstables.length + ' SSTables)</span></h2>' + sstRows(level.sstables) + '</section>').join('');
}

loadState().catch(err => {
  document.getElementById('updated').textContent = 'failed to load state: ' + err;
});
setInterval(() => loadState().catch(() => {}), 1000);
