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
        assert '›' in rows[first], view
        assert rows[1].index('0/1 done') == 37-2-len('0/1 done'), view
        assert 'Deploy' in rows[1] and '0/1 done' in rows[1], view
        for line in [row for row in rows if '^X Quit' in row or 'Spc Cycle' in row]: assert abs(len(line)-len(line.lstrip())-(37-len(line)))<=1, view
        bar=next(i for i,line in enumerate(rows) if '^X Quit' in line);assert bar==12 and rows[bar].split()==['^X','Quit','^A','Add','^E','Edit'] and rows[bar+1].split()==['Spc','Cycle','↵','Link'],view
        def mouse():return tmux('display-message','-p','#{mouse_button_flag}#{mouse_standard_flag}').stdout.strip() not in ('00','0','')
        assert mouse()
        send('C-a');see('Add task');send('after #Hdr');see('› #aa','Insert');send('Tab');see('after #aa','Add task');send('#aa');see('Insert');send('Escape');see('Add task');send('Escape');see('Quit');assert path.read_text().count('after')==0
        send('Home'); see('› ▾ Deploy'); tmux('send-keys','-l',f'\x1b[<0;12;{first+2}M\x1b[<0;12;{first+2}m'); see('›   ◩ #aa Confirm')
        assert path.read_text().count('[/]')==1
        send('C-a'); see('Add task'); assert not mouse(); send('appended'); see('appended'); send('C-s'); see('appended','Saved'); assert path.read_text().endswith('wiring\n  - [ ] #ab appended\n')
        send('S-Up'); see('›   □ #ab'); assert path.read_text().index('#ab') < path.read_text().index('#aa'); send('S-Down'); see('›   □ #ab');
        send('Up','Space'); see('✓ #aa','1/2 done')
        new=path.with_suffix('.new'); new.write_text('# Replaced\n- [ ] #aa Check\n- [/] #ab Active\n'); new.replace(path); see('Replaced','0/2 done','› ◩ #ab Active')
        send('C-e'); see('Write Out'); assert not mouse(); send('C-e',' edited','C-o','Enter','C-x'); see('Active edited','Saved'); assert mouse()
        send('End'); send('C-a'); see('Add task'); send('local draft'); see('local draft'); path.write_text('# Another writer\n'); see('Disk changed'); send('C-s'); see('Another writer','draft:'); assert any('local draft' in p.read_text() for p in path.parent.glob('.todo-draft-*'))
        send('C-x'); print('Verified narrow-pane alignment, task insertion, subtree movement, nano editing, status cycling, live reload and conflict recovery.')
    finally: tmux('kill-server',check=False)
