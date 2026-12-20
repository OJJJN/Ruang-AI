"""Rebuild example estimates from the same Go implementation as the desktop app."""
from pathlib import Path
import sqlite3,subprocess
d=sqlite3.connect(Path(__file__).with_name('catalog.sqlite'))
tags=[r[0] for r in d.execute("select tag from local_catalog where manifest_sha256 is not null order by tag")]
rows=subprocess.run(['go','run','-buildvcs=false','./compatibility/cmd/scenarios'],input='\n'.join(tags),text=True,capture_output=True,check=True).stdout.splitlines()
with d:
 d.execute('pragma foreign_keys=on')
 d.execute('drop table if exists estimates')
 d.execute('drop table if exists scenarios')
 d.execute('create table scenarios(id text primary key,ram_free_mib int,vram_free_mib int,cpu_pct int,gpu_pct int,backend text)')
 d.execute('create table estimates(scenario text references scenarios,tag text references variants,profile text,ctx int,status text,path text,need_mib int,reason text,manual int,primary key(scenario,tag,profile,ctx)) without rowid')
 for row in rows:
  a=row.split('|')
  d.execute('insert or ignore into scenarios values(?,?,?,?,?,?)',a[:6])
  d.execute('insert into estimates values(?,?,?,?,?,?,?,?,?)',[a[0],*a[6:-1],int(a[-1]=='true')])
 assert len(rows)==len(tags)*96
 assert d.execute("select count(*) from estimates where scenario='8g_game' and status='estimated'").fetchone()[0]==0
 assert d.execute("pragma integrity_check").fetchone()==('ok',)
 assert not d.execute("pragma foreign_key_check").fetchall()
 print(len(rows))
