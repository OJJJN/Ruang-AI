"""Render local model output as data. No model-authored code runs here."""
import io, json, os, pathlib, re, sys, textwrap, uuid
fmt, extra = sys.argv[1:3]
if extra:
    sys.path.insert(0, extra)
text = sys.stdin.buffer.read().decode("utf8").replace("\r","")
text = re.sub(r"[\x00-\x08\x0b-\x1f\x7f]", "", text)[:60000]
out = io.BytesIO()
lines = text.splitlines() or [""]
if fmt == "docx":
    from docx import Document
    d=Document()
    for s in lines:
        if s.startswith("#"):
            d.add_heading(s.lstrip("# "),level=min(3,len(s)-len(s.lstrip("#"))))
        elif s.startswith(("- ","* ")):
            d.add_paragraph(s[2:],style="List Bullet")
        else:
            d.add_paragraph(s)
    d.save(out)
elif fmt == "xlsx":
    from openpyxl import Workbook
    from openpyxl.styles import Font, PatternFill, Alignment
    from openpyxl.utils import get_column_letter
    wb=Workbook()
    ws=wb.active
    ws.title="Draft"
    for row,s in enumerate(lines,1):
        values=s.strip().strip("|").split("|") if s.count("|")>=2 else s.split("\t")
        if all(re.fullmatch(r":?-{2,}:?",v.strip()) for v in values):continue
        for col,value in enumerate(values[:64],1):
            v=value.strip()[:32767]
            cell=ws.cell(row,col)
            if re.fullmatch(r"-?\d{1,12}(\.\d{1,6})?",v):cell.value=float(v)
            else:cell.value=v;cell.data_type="s"
            cell.alignment=Alignment(wrap_text=True,vertical="top")
            if row==1:
                cell.fill=PatternFill("solid",fgColor="245C49")
                cell.font=Font(color="FFFFFF",bold=True)
    for i in range(ws.max_column):ws.column_dimensions[get_column_letter(i+1)].width=65 if ws.max_column==1 else 26
    ws.freeze_panes="A2"
    wb.save(out)
elif fmt=="pptx":
    from pptx import Presentation
    from pptx.util import Pt
    deck=Presentation()
    blocks=re.split(r"(?m)^(?=#+ )",text)
    for block in filter(str.strip,blocks):
        title,*body=block.strip().splitlines()
        title=title.lstrip("# ")
        if len(title)>78:body.insert(0,title);title="Overview"
        paragraphs=[p for line in body for p in textwrap.wrap(line,58)]
        for i in range(0,max(1,len(paragraphs)),9):
            slide=deck.slides.add_slide(deck.slide_layouts[1])
            slide.shapes.title.text=title
            box=slide.placeholders[1].text_frame
            box.text="\n".join(v.lstrip("-* ") for v in paragraphs[i:i+9])
            for p in box.paragraphs:p.font.size=Pt(19)
            if len(deck.slides)>120:raise ValueError("Too many slides")
    deck.save(out)
elif fmt=="pdf":
    from reportlab.pdfgen.canvas import Canvas
    from reportlab.pdfbase import pdfmetrics
    from reportlab.pdfbase.ttfonts import TTFont
    c=Canvas(out,pagesize=(595,842))
    name="Helvetica"
    for f in (pathlib.Path(os.environ.get("WINDIR","C:/Windows"))/"Fonts/segoeui.ttf",pathlib.Path("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")):
        if f.is_file():
            pdfmetrics.registerFont(TTFont("Body",str(f)));name="Body";break
    y=786
    for s in lines:
        size=14 if s.startswith("#") else 10
        for line in textwrap.wrap(s.lstrip("# "),60 if size==14 else 87) or [""]:
            while line:
                n=len(line)
                while n>1 and pdfmetrics.stringWidth(line[:n],name,size)>495:n-=1
                if y<55:c.showPage();y=786
                c.setFont(name,size);c.drawString(50,y,line[:n]);y-=size+5;line=line[n:]
        y-=4
    c.save()
elif fmt=="txt":
    from pyfiglet import figlet_format
    out.write(figlet_format(lines[0][:80],width=100).encode())
elif fmt=="ipynb":
    cells=[]
    for i,part in enumerate(text.split("```")):
        if not part.strip():continue
        cell={"cell_type":"markdown","id":uuid.uuid4().hex[:8],"metadata":{},"source":part.strip()}
        if i%2:
            cell.update(cell_type="code",outputs=[],execution_count=None,source=re.sub(r"^python\s*\n","",part.strip()))
        cells.append(cell)
    out.write(json.dumps(dict(cells=cells,nbformat=4,nbformat_minor=5,metadata={})).encode())
elif fmt in ("png","grid"):
    from PIL import Image, ImageDraw, ImageFont, ImageColor
    if fmt=="grid":
        palette=["#fcf5db","#193333","#1a765b","#63b994","#ffc36e","#cc5952","#8678c4","#513966"]
        rows=[s.strip() for s in lines if re.fullmatch("[0-7]{4,64}",s.strip())][:64]
        if not rows:raise ValueError("Expected palette rows")
        img=Image.new("RGB",(max(map(len,rows)),len(rows)),palette[0])
        for y,r in enumerate(rows):
            for x,v in enumerate(r):img.putpixel((x,y),ImageColor.getrgb(palette[int(v)]))
        img=img.resize((img.width*24,img.height*24),Image.Resampling.NEAREST)
    else:
        img=Image.new("RGB",(1080,1080),"#162b29")
        draw=ImageDraw.Draw(img)
        words="\n".join(textwrap.wrap(text[:220],23))
        draw.multiline_text((540,540),words,font=ImageFont.load_default(size=54),fill="#f3ecd7",anchor="mm",align="center",spacing=14)
    img.save(out,format="PNG")
else:raise ValueError("Unknown format")
sys.stdout.buffer.write(out.getvalue())
