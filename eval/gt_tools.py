"""Ground-truth helpers for the synthetic auto-marking evaluation set.

usage:
  python eval/gt_tools.py grid syn-001                     # photo + labeled 5%/10% grid  -> photos/_work/syn-001_grid.jpg
  python eval/gt_tools.py crop syn-001 x0 y0 x1 y1 [nogrid]  # zoomed crop (percent coords) with fine grid + points
                                                            #   -> photos/_work/syn-001_crop.jpg
  python eval/gt_tools.py build syn-001                    # photos/_work/syn-001.txt -> annotations/syn-001.json,
                                                            #   photos/syn-001.json (identical copy), photos/syn-001_gt.jpg
  python eval/gt_tools.py overlay syn-001                  # re-render photos/syn-001_gt.jpg from annotations/syn-001.json
  python eval/gt_tools.py check                            # validate every annotation and its copy
  python eval/gt_tools.py manifest                         # write eval/manifest.json and print totals

Working spec format (photos/_work/syn-NNN.txt, one point per line, x/y in PERCENT of width/height):
  F 41.23 52.10 [i] [o] [s] | note
  letters: P pump, Y compressor, A agitator, V valve, R relief, S sampling, O open_ended, F flange, C connector, Q other
  flags:   i insulated, o occluded, s small
"""
import hashlib, json, sys
sys.dont_write_bytecode = True
from collections import Counter
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

EVAL = Path(__file__).resolve().parent
PHOTOS, ANN, WORK = EVAL / "photos", EVAL / "annotations", EVAL / "photos" / "_work"

LETTER = {"P": "pump", "Y": "compressor", "A": "agitator", "V": "valve", "R": "relief", "S": "sampling",
          "O": "open_ended", "F": "flange", "C": "connector", "Q": "other"}
CODE2LETTER = {v: k for k, v in LETTER.items()}
CN = {"pump": "泵", "compressor": "压缩机", "agitator": "搅拌器", "valve": "阀门", "relief": "泄压设备",
      "sampling": "取样连接系统", "open_ended": "开口阀或开口管线", "flange": "法兰", "connector": "连接件", "other": "其他"}
COLOR = {"flange": (255, 40, 40), "valve": (40, 220, 255), "connector": (255, 220, 0), "open_ended": (255, 120, 0),
         "pump": (200, 80, 255), "compressor": (200, 80, 255), "agitator": (200, 80, 255),
         "relief": (60, 255, 90), "sampling": (255, 100, 200), "other": (255, 255, 255)}
SOURCE, ANNOTATOR = "Image 2.6 合成", "大模型标注，叠图逐点复核（非人工）"


def font(size, cjk=False):
    for f in (["C:/Windows/Fonts/msyh.ttc"] if cjk else []) + ["C:/Windows/Fonts/arialbd.ttf", "DejaVuSans-Bold.ttf"]:
        try:
            return ImageFont.truetype(f, size)
        except OSError:
            pass
    return ImageFont.load_default()


def load_ann(sid):
    return json.loads((ANN / f"{sid}.json").read_text("utf-8"))


def scene_of(sid):
    sys.path.insert(0, str(EVAL))
    import gen_photos
    return gen_photos.SCENE_BY_ID[sid][2], gen_photos.prompt_of(sid)


def draw_grid(im, x0=0.0, y0=0.0, x1=100.0, y1=100.0, fine=None):
    """Grid in percent of the FULL image, drawn on im which shows the region [x0,x1]x[y0,y1]."""
    w, h = im.size
    span = max(x1 - x0, y1 - y0)
    if fine is None:
        fine = 5 if span > 50 else (2 if span > 20 else 1)
    major = fine * (2 if fine != 2 else 5)
    ov = Image.new("RGBA", im.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(ov)
    f = font(max(12, min(w, h) // 55))
    px = lambda v: (v - x0) / (x1 - x0) * w
    py = lambda v: (v - y0) / (y1 - y0) * h
    v = (int(x0 // fine) + 1) * fine
    while v < x1:
        is_major = abs(v / major - round(v / major)) < 1e-6
        d.line([(px(v), 0), (px(v), h)], fill=(0, 255, 255, 150 if is_major else 70), width=2 if is_major else 1)
        if is_major:
            for yy in (2, h - 22):
                d.text((px(v) + 3, yy), f"{v:g}", fill=(0, 255, 255, 255), font=f, stroke_width=2, stroke_fill=(0, 0, 0))
        v += fine
    v = (int(y0 // fine) + 1) * fine
    while v < y1:
        is_major = abs(v / major - round(v / major)) < 1e-6
        d.line([(0, py(v)), (w, py(v))], fill=(255, 255, 0, 150 if is_major else 70), width=2 if is_major else 1)
        if is_major:
            for xx in (3, w - 40):
                d.text((xx, py(v) + 2), f"{v:g}", fill=(255, 255, 0, 255), font=f, stroke_width=2, stroke_fill=(0, 0, 0))
        v += fine
    return Image.alpha_composite(im.convert("RGBA"), ov).convert("RGB")


def draw_points(im, points, x0=0.0, y0=0.0, x1=100.0, y1=100.0, scale=1.0):
    w, h = im.size
    d = ImageDraw.Draw(im)
    r = max(9, int(13 * scale))
    f = font(max(14, int(20 * scale)))
    for i, p in enumerate(points, 1):
        x = (p["x"] * 100 - x0) / (x1 - x0) * w
        y = (p["y"] * 100 - y0) / (y1 - y0) * h
        if not (-r <= x <= w + r and -r <= y <= h + r):
            continue
        col = COLOR.get(p["component"], (255, 255, 255))
        dash = p.get("occluded") or p.get("small")
        d.ellipse([x - r, y - r, x + r, y + r], outline=(0, 0, 0), width=5)
        d.ellipse([x - r, y - r, x + r, y + r], outline=col, width=3)
        if dash:  # occluded/small: inner ring
            d.ellipse([x - r + 5, y - r + 5, x + r - 5, y + r - 5], outline=col, width=1)
        d.line([(x - 3, y), (x + 3, y)], fill=col, width=1)
        d.line([(x, y - 3), (x, y + 3)], fill=col, width=1)
        tag = f"{i}{CODE2LETTER[p['component']]}" + ("i" if p.get("insulated") else "")
        d.text((x + r + 2, y - r - 6), tag, fill=col, font=f, stroke_width=3, stroke_fill=(0, 0, 0))
    return im


def legend(im, ann):
    d = ImageDraw.Draw(im)
    f = font(max(15, im.size[0] // 80), cjk=True)
    c = Counter(p["component"] for p in ann["points"])
    lines = [f"{ann['image']}  GT {len(ann['points'])} 点"] + \
            [f"{CODE2LETTER[k]} {CN[k]} ×{n}" for k, n in sorted(c.items(), key=lambda kv: -kv[1])] + \
            ["双圈=遮挡/小目标  i=保温"]
    lh = f.size + 6
    bw = max(d.textlength(t, font=f) for t in lines) + 16
    bh = lh * len(lines) + 8
    W, H = im.size
    corners = [(0, 0), (W - bw, 0), (0, H - bh), (W - bw, H - bh)]  # put the box where it hides the fewest points
    hits = lambda c: sum(c[0] - 30 <= p["x"] * W <= c[0] + bw + 30 and c[1] - 30 <= p["y"] * H <= c[1] + bh + 30
                         for p in ann["points"])
    ox, oy = min(corners, key=hits)
    d.rectangle([ox, oy, ox + bw, oy + bh], fill=(0, 0, 0))
    for k, t in enumerate(lines):
        col = (255, 255, 255)
        if 0 < k < len(lines) - 1:
            col = COLOR[LETTER[t[0]]]
        d.text((ox + 8, oy + 4 + k * lh), t, fill=col, font=f)
    return im


def cmd_grid(sid):
    im = Image.open(PHOTOS / f"{sid}.jpg").convert("RGB")
    out = WORK / f"{sid}_grid.jpg"
    WORK.mkdir(parents=True, exist_ok=True)
    draw_grid(im).save(out, quality=88)
    print(out)


def cmd_crop(sid, x0, y0, x1, y1, nogrid=False):
    x0, y0, x1, y1 = map(float, (x0, y0, x1, y1))
    im = Image.open(PHOTOS / f"{sid}.jpg").convert("RGB")
    W, H = im.size
    c = im.crop((int(x0 / 100 * W), int(y0 / 100 * H), int(x1 / 100 * W), int(y1 / 100 * H)))
    s = min(1400 / c.size[0], 1000 / c.size[1])
    c = c.resize((int(c.size[0] * s), int(c.size[1] * s)), Image.LANCZOS)
    if not nogrid:
        c = draw_grid(c, x0, y0, x1, y1)
    pts = load_ann(sid)["points"] if (ANN / f"{sid}.json").exists() else []
    c = draw_points(c, pts, x0, y0, x1, y1, scale=1.3)
    out = WORK / f"{sid}_crop.jpg"
    c.save(out, quality=88)
    print(out)


def parse_spec(sid):
    pts = []
    for ln, line in enumerate((WORK / f"{sid}.txt").read_text("utf-8").splitlines(), 1):
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        body, _, note = line.partition("|")
        tok = body.split()
        if tok[0] not in LETTER:
            sys.exit(f"{sid}.txt:{ln}: bad type letter {tok[0]!r}")
        x, y = float(tok[1]), float(tok[2])
        flags = set("".join(tok[3:]))
        if flags - set("ios") or not (0 <= x <= 100 and 0 <= y <= 100):
            sys.exit(f"{sid}.txt:{ln}: bad flags or coords")
        p = {"component": LETTER[tok[0]], "x": round(x / 100, 4), "y": round(y / 100, 4),
             "insulated": "i" in flags, "occluded": "o" in flags, "small": "s" in flags}
        if note.strip():
            p["note"] = note.strip()
        pts.append(p)
    return pts


def dumps(ann):
    head = {k: v for k, v in ann.items() if k != "points"}
    s = json.dumps(head, ensure_ascii=False)[:-1]
    rows = ",\n  ".join(json.dumps(p, ensure_ascii=False) for p in ann["points"])
    return s + ',\n "points":[\n  ' + rows + "\n ]}\n"


def cmd_build(sid):
    im = Image.open(PHOTOS / f"{sid}.jpg")
    scene, _ = scene_of(sid)
    ann = {"image": f"{sid}.jpg", "width": im.size[0], "height": im.size[1], "scene": scene, "source": SOURCE,
           "annotator": ANNOTATOR, "points": parse_spec(sid)}
    ANN.mkdir(parents=True, exist_ok=True)
    txt = dumps(ann)
    (ANN / f"{sid}.json").write_text(txt, "utf-8")
    (PHOTOS / f"{sid}.json").write_text(txt, "utf-8")
    cmd_overlay(sid)


def cmd_overlay(sid):
    ann = load_ann(sid)
    im = Image.open(PHOTOS / ann["image"]).convert("RGB")
    im = legend(draw_points(im, ann["points"]), ann)
    out = PHOTOS / f"{sid}_gt.jpg"
    im.save(out, quality=90)
    print(out, len(ann["points"]), "points")


def cmd_check():
    ok = True
    for f in sorted(ANN.glob("syn-*.json")):
        sid = f.stem
        a = json.loads(f.read_text("utf-8"))
        errs = []
        cp = PHOTOS / f.name
        if not cp.exists() or cp.read_bytes() != f.read_bytes():
            errs.append("photo-side copy missing or different")
        img = PHOTOS / a["image"]
        if not img.exists():
            errs.append("image missing")
        else:
            if Image.open(img).size != (a["width"], a["height"]):
                errs.append("size mismatch")
        for k in ("image", "width", "height", "scene", "source", "annotator", "points"):
            if k not in a:
                errs.append(f"missing {k}")
        for i, p in enumerate(a["points"], 1):
            if p["component"] not in CN or not (0 <= p["x"] <= 1 and 0 <= p["y"] <= 1):
                errs.append(f"point {i} invalid")
            for k in ("insulated", "occluded", "small"):
                if not isinstance(p.get(k), bool):
                    errs.append(f"point {i} {k} not bool")
        print(sid, len(a["points"]), "OK" if not errs else "; ".join(errs))
        ok &= not errs
    sys.exit(0 if ok else 1)


def cmd_manifest():
    disc = json.loads((PHOTOS / "_discards.json").read_text("utf-8")) if (PHOTOS / "_discards.json").exists() else {}
    rows, tot = [], Counter()
    for f in sorted(ANN.glob("syn-*.json")):
        sid = f.stem
        a = json.loads(f.read_text("utf-8"))
        by = Counter(p["component"] for p in a["points"])
        tot.update(by)
        _, prompt = scene_of(sid)
        rows.append({"file": a["image"], "sha256": hashlib.sha256((PHOTOS / a["image"]).read_bytes()).hexdigest(),
                     "width": a["width"], "height": a["height"], "scene": a["scene"], "prompt": prompt,
                     "points": len(a["points"]), "by_type": dict(sorted(by.items())),
                     "discarded_regenerations": [d["reason"] for d in disc.get(sid, [])]})
    (EVAL / "manifest.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1) + "\n", "utf-8")
    flags = Counter()
    for f in sorted(ANN.glob("syn-*.json")):
        for p in json.loads(f.read_text("utf-8"))["points"]:
            for k in ("insulated", "occluded", "small"):
                flags[k] += p[k]
    print(f"{len(rows)} photos, {sum(tot.values())} points;", dict(tot.most_common()), dict(flags))
    print("discarded:", sum(len(v) for v in disc.values()))


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    cmd, *args = sys.argv[1:]
    {"grid": cmd_grid, "crop": cmd_crop, "build": cmd_build, "overlay": cmd_overlay,
     "check": cmd_check, "manifest": cmd_manifest}[cmd](*args)
