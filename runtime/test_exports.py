"""Run on a fresh Windows test account against the installed release."""
import io
import json
import urllib.request
import zipfile

origin = "http://127.0.0.1:17843"

def call(method, skill="", text=""):
    request = urllib.request.Request(
        origin + "/tools/" + method,
        data=json.dumps({"Name": skill, "Query": text, "Confirm": True}).encode(),
        headers={"Origin": origin, "X-Ruang": "1"},
    )
    try:
        with urllib.request.urlopen(request, timeout=145) as response:
            data = response.read()
            return data if method == "export" else json.loads(data)
    except urllib.error.HTTPError as err:
        raise RuntimeError(skill+" "+err.read().decode()) from err

def main():
    inventory = call("skills")
    assert len(inventory) == 13
    assert sum(not x["ready"] for x in inventory.values()) == 3
    for name, pack in inventory.items():
        call("prepare", name)
        assert call("skills")[name]["ready"]
        call("prepare", name)
        text = "01234567\n12345670" if name == "pixel-art" else "# Weekly plan\nTask | Date\nReview | Monday\n=1+1 | untrusted"
        blob = call("export", name, text)
        if name == "pdf":
            assert blob.startswith(b"%PDF") and b"%%EOF" in blob
        elif name in ("pixel-art", "meme-generation"):
            assert blob.startswith(b"\x89PNG")
        elif name == "ascii-art":
            assert len(blob.decode().splitlines()) >= 3
        elif name == "jupyter-notebook":
            assert json.loads(blob)["nbformat"] == 4
        else:
            with zipfile.ZipFile(io.BytesIO(blob)) as z:
                assert z.testzip() is None
                if name == "pptx-author":
                    assert "ppt/presentation.xml" in z.namelist()
                elif name == "microsoft-office":
                    assert "word/document.xml" in z.namelist()
                else:
                    xml = z.read("xl/worksheets/sheet1.xml")
                    assert b"<f>" not in xml and b"=1+1" in xml
        if pack["package"]:
            call("remove", name)
            assert not call("skills")[name]["ready"]
        print(name, len(blob), "bytes verified", flush=True)

if __name__ == "__main__":
    main()
