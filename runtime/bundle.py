"""Build the Windows runtime on the runner, never on the end user's PC."""
import urllib.request, hashlib, json, os, shutil, subprocess, sys, tempfile, tomllib, zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
dest = Path("payload").resolve()
windows = os.name == "nt"
run = subprocess.check_call

def package():
    dest.mkdir()
    with tempfile.TemporaryDirectory() as tmp:
        run(["uv", "python", "install", "3.14", "--no-bin", "--no-registry", "--install-dir", tmp])
        base = next(Path(tmp).glob("cpython-3.14.*"))
        if (base/"install").is_dir():
            base /= "install"
        shutil.copytree(base, dest/"python", symlinks=False, ignore=shutil.ignore_patterns("__pycache__"))
    py = dest/("python/python.exe" if windows else "python/bin/python3.14")
    run([py, "-I", "-c", "import ssl, sqlite3, sys; print(sys.version)"])
    node = Path(shutil.which("node")).resolve()
    shutil.copy2(node, dest/"node.exe")
    if windows:
        license_file=node.parent/"LICENSE"
        if license_file.exists():
            shutil.copy2(license_file, dest/"NODE-LICENSE.txt")
        else:
            version=subprocess.check_output([node,"--version"],text=True).strip()
            urllib.request.urlretrieve("https://raw.githubusercontent.com/nodejs/node/"+version+"/LICENSE",dest/"NODE-LICENSE.txt")
    modules = dest/"node"
    modules.mkdir()
    run([shutil.which("npm.cmd" if windows else "npm"),"install","--prefix",modules,"--ignore-scripts","--no-audit","--no-fund","@playwright/mcp@0.0.88","mcp-remote@0.19.0"])
    run([sys.executable, root/"runtime/install.py", dest/"hermes-1.0.8"])
    src=dest/"hermes-1.0.8/hermes-agent-1.0.8"
    for sub in ("apps","contributors","plugin-catalog","tests","tests-js","website","docs","ui-tui","evals",".github",".git"):
        if (src/sub).is_dir():
            shutil.rmtree(src/sub)
    index=json.loads((root/"assets/hermes.mjs").read_text().split("window.HermesIndex=")[1])
    assert len(index)==185
    for name,_,url,digest in index:
        path=src/url.split("/blob/v1.0.8/")[1]
        assert hashlib.sha256(path.read_bytes()).hexdigest()==digest, name
    deps=tomllib.loads((src/"pyproject.toml").read_text("utf-8"))["project"]["dependencies"]
    req=dest/"hermes-requirements.txt"
    req.write_text("\n".join(deps),encoding="utf-8")
    for folder, packages in [("core",["-r",req,"ddgs==9.16.1"]),("helpers",["markitdown-mcp==0.0.1a9","serena-agent==2.1.0"]),("uv-dist",["uv==0.13.15"])]:
        run(["uv","pip","install","--python",py,"--target",dest/folder,*packages])
    uvname="uv.exe" if windows else "uv"
    shutil.copy2(next(p for p in (dest/"uv-dist").rglob(uvname) if p.is_file()),dest/uvname)
    run([dest/uvname,"--version"])
    for binary in (dest/"uv-dist").rglob("*"):
        if binary.is_file() and binary.name in {uvname,"uvx.exe","uvx"}:
            binary.unlink()
    (src.parent/"verified").write_text("1.0.8")
    for kind,code in [("core","from run_agent import AIAgent;import ddgs;from plugins.web.ddgs.provider import _run_ddgs_search"),("helpers","from markitdown_mcp.__main__ import main;from serena.cli import top_level")]:
        run([py,"-I","-B","-c","import sys,site;site.addsitedir(sys.argv[1]);sys.path.insert(0,sys.argv[2]);"+code,dest/kind,src],env={**os.environ,"HERMES_HOME":str(root.parent/"test-hermes-home")})
    (dest/".ruang-bundle").write_text("1")
    size=0
    with zipfile.ZipFile("runtime.zip","w",zipfile.ZIP_DEFLATED,compresslevel=4) as z:
        for f in dest.rglob("*"):
            if f.is_file() and "__pycache__" not in f.parts and f.suffix!=".pyc":
                size+=((f.stat().st_size+4095)//4096)*4096
                z.write(f,f.relative_to(dest).as_posix())
    archive=Path("runtime.zip").stat().st_size
    mib=(size+archive)//1048576+1+768
    print("Bundle bytes",archive,"minimum free MiB",mib)
    Path("sizes.nsh").write_text(f"!define REQUIRED_MB {mib}\n",encoding="ascii")

if __name__=="__main__":
    package()
