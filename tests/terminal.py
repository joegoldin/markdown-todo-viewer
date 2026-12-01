#!/usr/bin/env python3
"""Exercise the shipped binary in an isolated tmux server."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

with tempfile.TemporaryDirectory() as tmp:
    path = Path(tmp, 'checklist.md')
    path.write_text('# Deploy\n\n  - [/] #aa Confirm the Hydra cutover and direct cache wiring\n')
    def tmux(*args, check=True):
        return subprocess.run(['tmux', '-u', '-f', '/dev/null', '-S', str(Path(tmp, 'sock')), *args],
                              env={**os.environ, 'NO_COLOR':'1'}, text=True, capture_output=True, check=check)
    def see(*texts):
        limit = time.monotonic()+10
        while time.monotonic()<limit:
            view=tmux('capture-pane','-p').stdout
            if all(t in view for t in texts): return view
            time.sleep(.05)
        raise AssertionError(view)
    def send(*keys): tmux('send-keys', *keys)
    try:
        tmux('new-session','-d','-x','37','-y','14',sys.argv[1],str(path))
        view=see('#aa Confirm','wiring','›')
        rows=view.splitlines(); first=next(i for i,row in enumerate(rows) if '#aa Confirm' in row)
        assert rows[first].index('Confirm') == len(rows[first+1])-len(rows[first+1].lstrip()), view
        assert next(row for row in rows if '›' in row).strip()=='›', view
        send('e'); see('Esc cancel'); send('appended'); see('appended'); send('C-s'); see('appended','Saved'); assert path.read_text().endswith('wiring\nappended\n')
        send('Up','Space'); see('✓ #aa','1/1 done')
        new=path.with_suffix('.new'); new.write_text('# Replaced\n- [ ] #aa Check\n'); new.replace(path); see('Replaced','0/1 done')
        send('G'); send('e'); see('Esc cancel'); send('local draft'); see('local draft'); path.write_text('# Another writer\n'); see('Disk changed'); send('C-s'); see('Another writer','draft:'); assert any('local draft' in p.read_text() for p in path.parent.glob('.todo-draft-*'))
        send('q'); print('Verified narrow-pane alignment, EOF edit, status cycling, live reload and conflict recovery.')
    finally: tmux('kill-server',check=False)
