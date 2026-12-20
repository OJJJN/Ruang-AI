"""Run from the repository root after refreshing the SQLite snapshot."""
import json, sqlite3, pathlib, gzip
folder=pathlib.Path(__file__).parent
db=sqlite3.connect(folder/'catalog.sqlite')
tags={}
for tag,size,ctx,kind,role,policy,verified in db.execute('select tag,upper_bytes,context_tokens,format,role,policy,manifest_sha256 is not null from variants join families using(family) order by tag'):
    tags[tag.lower()]=dict(bytes=size or 0,context=ctx or 0,kind=kind,role=role,policy=policy,manifest=bool(verified))
(folder/'tags.json.gz').write_bytes(gzip.compress(json.dumps(tags,sort_keys=True,separators=(',',':')).encode(),mtime=0))
