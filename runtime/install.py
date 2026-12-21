import hashlib, pathlib, sys, tarfile, urllib.request, tempfile
with tempfile.TemporaryFile() as f:
    with urllib.request.urlopen("https://codeload.github.com/NousResearch/hermes-agent/tar.gz/refs/tags/v1.0.8",timeout=90) as res:
        while chunk := res.read(1048576):
            f.write(chunk)
            if f.tell()>200_000_000: raise ValueError("Oversized archive")
    f.seek(0)
    if hashlib.file_digest(f,"sha256").hexdigest()!="fd71bb59a1edd44c2cb88786d63055535694d7edce086c5616db7b6a33ce9307":
        raise ValueError("Hermes source checksum mismatch")
    f.seek(0)
    with tarfile.open(fileobj=f) as tar:
        tar.extractall(sys.argv[1],members=(m for m in tar if m.isfile()),filter="data")
