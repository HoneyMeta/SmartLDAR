"""Generate the synthetic auto-marking (自动标点) evaluation photos with Image 2.6.

usage:
  python eval/gen_photos.py                       # generate every scene whose photo is missing (resumable)
  python eval/gen_photos.py syn-003 syn-007       # only these scenes (still skips existing files)
  python eval/gen_photos.py --regen syn-005 --reason "valve floats in mid-air"
                                                  # move the current photo to photos/_discarded/, log the reason,
                                                  # and generate a new one
  python eval/gen_photos.py --list                # print the scene list

Environment (never printed or written anywhere):
  OPENAI_API_KEY   Image API key
  IMAGE_MODEL      default gpt-image-2.6-flare

Photos go to eval/photos/syn-NNN.jpg (JPEG q90; git-ignored). Discards are logged in
eval/photos/_discards.json and folded into eval/manifest.json by gt_tools.py.
"""
import argparse, base64, io, json, os, shutil, sys, time, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from PIL import Image

EVAL = Path(__file__).resolve().parent
PHOTOS = EVAL / "photos"
DISCARDED = PHOTOS / "_discarded"
DISCARD_LOG = PHOTOS / "_discards.json"

L, P = "1536x1024", "1024x1536"  # landscape, portrait

STYLE = (
    "Photorealistic documentary photo taken with a phone camera by an LDAR (leak detection and repair) inspection "
    "technician in a Chinese petrochemical plant. Physically plausible piping: every valve, flange and fitting sits "
    "inline on a continuous pipe, every flange pair has a visible gasket seam and a full ring of stud bolts with nuts, "
    "valves have a visible bonnet and stem packing gland. Realistic weathering and slight rust, natural colors, sharp "
    "focus. No people, no faces, no hands, no text, no letters, no numbers, no labels, no tag plates, no signs, "
    "no logos, no brand names, no watermarks, no warning stickers."
)

# id, size, Chinese scene description (goes into the annotation), English prompt body
SCENES = [
    ("syn-001", L, "室外管廊，阴天，法兰、闸阀、球阀、活接、带帽排凝口",
     "A section of an outdoor pipe rack at eye level, overcast daylight: three parallel horizontal steel pipes "
     "(DN50 to DN150, grey and yellow paint) on a steel beam. Visible: two bolted flange joints on the large pipe, one "
     "flanged gate valve with handwheel on the middle pipe, one small threaded ball valve with a lever on a short "
     "vertical branch, one threaded union on the small pipe, and a short open-ended drain nipple pointing down with a "
     "threaded cap. Concrete pillar on the left."),
    ("syn-002", L, "阀组（分配集合管）：五条支线各一台法兰闸阀，集合管端头盲板",
     "A distribution valve manifold seen from slightly above at a three-quarter angle: a horizontal header pipe runs "
     "left to right on concrete supports; five parallel horizontal branch pipes leave the side of the header through "
     "welded tees and run toward the camera; each branch carries one flanged gate valve with an upright stem and a "
     "round handwheel on top, with a bolted flange joint at the upstream and at the downstream end of each valve. "
     "The right end of the header is closed by a bolted blind flange. Valve bodies are plain cast steel without any "
     "raised markings, embossed characters, cast logos or nameplates. Even daylight."),
    ("syn-003", L, "离心泵：机械密封、进出口法兰、出口止回阀与闸阀",
     "A horizontal centrifugal process pump on a concrete plinth with its electric motor and coupling guard. The pump "
     "casing has a clearly visible mechanical seal housing where the shaft enters the casing. Suction line enters "
     "from the end with a bolted flange joint at the pump nozzle; discharge line goes up from the top nozzle with a "
     "bolted flange joint, then a flanged swing check valve and a flanged gate valve with handwheel above it. "
     "A small threaded pressure gauge on the discharge line. Daylight, three-quarter side view."),
    ("syn-004", L, "调节阀组：调节阀+前后切断阀+旁路阀+排凝阀",
     "A control valve station at ground level: a pneumatic globe control valve with a round diaphragm actuator in the "
     "middle of a horizontal line, an upstream and a downstream flanged gate isolation valve, and a parallel bypass "
     "line above with a flanged globe valve with handwheel. Two small drain valves with caps hanging below the main "
     "line between the isolation valves and the control valve. Bolted flange joints at both ends of every valve. "
     "Daylight, front view."),
    ("syn-005", L, "储罐罐顶：呼吸阀、紧急泄放阀、法兰接管",
     "The flat roof of a vertical steel storage tank seen from the roof walkway: a pressure-vacuum breather valve "
     "(conservation vent) mounted on a short flanged nozzle, a larger emergency pressure relief hatch-type valve on "
     "another flanged nozzle, a flame arrester with bolted flanges, and a gauging hatch with a closed lid. Handrail of "
     "the roof walkway in the foreground. Clear sky, daylight."),
    ("syn-006", L, "往复式压缩机撬：活塞杆填料、缸体进出口法兰、缓冲罐、出口闸阀",
     "A reciprocating gas compressor skid inside an open-sided compressor shed, side view at eye level: a horizontal "
     "crankcase in the middle and one cylinder on each side. Between the crankcase and each cylinder there is an "
     "open distance piece where the shiny piston rod and its bolted packing case at the cylinder end are clearly "
     "visible. The outer end of each cylinder is closed by a plain bolted cylinder head with nothing attached. Each "
     "cylinder has a flanged suction nozzle on top connected by a bolted flange joint to a vertical pulsation "
     "dampener bottle, and the two bottles are joined by a header pipe with bolted flange joints. One flanged gate "
     "valve with handwheel on the header. Plain cast surfaces without raised markings, embossed characters, cast "
     "logos or nameplates. Industrial lighting plus daylight."),
    ("syn-007", P, "取样点：根部阀、取样冷却器、卡套接头、取样阀与回流球阀",
     "Vertical close-up of a process sampling station mounted on a steel stand next to a pipe: a small root needle "
     "valve on a short branch from the process pipe, stainless steel tubing with compression fittings going to a "
     "small sample cooler; from the cooler the tubing enters the side of a sampling needle valve whose handle stem "
     "points horizontally toward the viewer, and the valve's short outlet spout points straight down above a drip "
     "tray. A small ball valve with a lever on the return line. Valve bodies and fittings are smooth polished "
     "stainless steel with blank flat faces: no engraving, no raised markings, no embossed characters, no cast logos, "
     "no nameplates. Daylight, eye level."),
    ("syn-008", L, "保温管线：露出的阀门与法兰",
     "Two horizontal pipes covered with aluminium-jacketed thermal insulation on a pipe rack. On the front pipe the "
     "insulation stops to expose a flanged gate valve with handwheel and its two bolted flange joints; further right "
     "an exposed bolted flange joint between two insulated sections. On the rear pipe an insulated removable valve "
     "box cover with only the handwheel and stem sticking out. Overcast daylight."),
    ("syn-009", L, "密集法兰群：换热器旁多组法兰短节",
     "A congested piping area next to a shell-and-tube heat exchanger: several pipes of different sizes with many "
     "bolted flange joints close together (about eight flange pairs), including two flanged spool pieces stacked "
     "vertically, one flanged ball valve, and the exchanger's flanged inlet and outlet nozzles. Even daylight, "
     "medium distance."),
    ("syn-010", L, "逆光/低角度夕阳下的管廊阀门",
     "Pipe rack at golden hour with strong backlight: the low sun behind the pipes creates lens flare and dark "
     "silhouettes. Visible against the light: two horizontal pipes with two bolted flange joints, one flanged gate "
     "valve with handwheel, one butterfly valve with a lever between flanges, and a small vent valve on top of a pipe. "
     "High contrast, details partly in shadow but still recognizable."),
    ("syn-011", L, "夜间投光灯下的阀门站",
     "Night scene in a process unit lit by yellow sodium floodlights on a pole: a ground-level valve station with "
     "three flanged globe valves with handwheels on parallel horizontal lines, bolted flange joints on each side of "
     "the valves, and a small drain valve with a cap. Dark background, hard shadows, slight sensor noise."),
    ("syn-012", L, "雨天湿滑表面：泵区",
     "Rainy day: a centrifugal pump with motor on a concrete plinth, everything wet and glossy, rain puddles on the "
     "ground and droplets on the pipes. Visible: the pump shaft seal housing, bolted suction flange joint, bolted "
     "discharge flange joint, a flanged gate valve with handwheel on the suction line, and a small threaded drain "
     "plug at the bottom of the pump casing. Grey overcast light."),
    ("syn-013", L, "地面排凝阀：带丝堵和盲帽",
     "Low camera angle near the ground under a pipe rack: three low-point drain lines, each a short vertical "
     "small-bore pipe dropping from the bottom of a horizontal pipe toward a concrete trench. On each drain line a "
     "small gate valve is installed inline in the vertical pipe, with its bonnet, stem and small handwheel pointing "
     "horizontally toward the camera (side-mounted), so the pipe enters the valve body from above and leaves it from "
     "below. Below the valves two drain lines end with a threaded pipe cap and one ends with a threaded hex plug. "
     "One drain line connects to its horizontal pipe through a bolted flange joint. Plain valve bodies without any "
     "cast lettering or markings. Daylight, gravel and concrete ground."),
    ("syn-014", P, "高处平台：护栏旁的阀门与容器接管",
     "Vertical photo from an elevated steel grating platform with a yellow handrail beside a vertical pressure "
     "vessel: two flanged nozzles on the vessel shell, each with a bolted flange joint and a flanged gate valve with "
     "handwheel, and a small vent valve on top of one line. Sky and other plant structures in the background, "
     "daylight."),
    ("syn-015", P, "反应釜顶部搅拌器：减速机、轴封、法兰接管",
     "Vertical photo of the top head of a stainless steel batch reactor inside a production building: a vertical "
     "agitator drive with electric motor and gearbox on a lantern stand, the agitator shaft seal (mechanical seal "
     "housing) where the shaft enters the reactor head, plus three flanged nozzles on the head with bolted flange "
     "joints, one of them carrying a small flanged ball valve. Plain valve bodies and motor without nameplates, cast "
     "lettering or markings. Indoor industrial lighting."),
    ("syn-016", L, "近景特写：法兰闸阀与螺纹丝堵",
     "Close-up detail shot of a single flanged gate valve on a horizontal pipe, filling most of the frame: the "
     "handwheel, the stem, the packing gland with its two gland bolts, the bonnet, and both bolted flange joints at "
     "the valve ends clearly visible. A small threaded drain plug on the bottom of the valve body. Daylight, shallow "
     "depth of field background."),
    ("syn-017", L, "远景全景：泵与阀门站，大量小组件",
     "Wide overview photo taken from about 25 m away across an open concrete area, showing a small ground-level pump "
     "and valve station of a process unit: a single-level steel pipe rack about 4 m high carrying five horizontal "
     "pipes, three vertical pipes dropping to ground level, two centrifugal pumps with motors on concrete plinths, "
     "about four gate valves (each with a single handwheel on top of its stem) and about eight bolted flange joints "
     "spread across the pipes, all small in the frame but individually distinguishable. Not cluttered: clear gaps "
     "between the pipes. A few storage tanks and a column far in the background, overcast sky, wet concrete "
     "foreground."),
    ("syn-018", L, "被钢结构部分遮挡的阀门与法兰",
     "View through a steel structure: a vertical H-section steel column and a diagonal brace in the foreground "
     "partly block the view of a horizontal pipe behind them. On the pipe: a flanged gate valve with handwheel "
     "partly hidden behind the column, two bolted flange joints (one partly hidden behind the brace) and a small "
     "threaded ball valve on a branch. Daylight."),
    ("syn-019", P, "容器顶部安全阀：进口切断阀、进出口法兰、去火炬管",
     "Vertical photo of a spring-loaded safety relief valve mounted on top of a horizontal pressure vessel: the "
     "relief valve with its bonnet and lifting lever, a flanged gate isolation valve with handwheel between the "
     "vessel nozzle and the relief valve inlet (bolted flange joints at the nozzle, between the two valves), and the "
     "relief valve's own side outlet flange bolted to a pipe that bends away toward the flare header. Plain valve "
     "bodies without cast lettering or markings. Blue sky, daylight."),
    ("syn-020", L, "压力表与仪表引压管：螺纹接头、根部阀",
     "Close-up of instrument connections on a process pipe: a pressure gauge seen from the side (dial facing away "
     "from the camera) on a threaded connection, a small root ball valve under it, a second small needle valve on an "
     "instrument impulse line, and stainless tubing with two compression fittings. One bolted flange joint on the "
     "main pipe in the background. Plain valve bodies without cast lettering or markings. Daylight."),
    ("syn-021", P, "塔器侧沿立管：不同高度的阀门",
     "Vertical photo looking up along the side of a distillation column: a vertical pipe running next to the column "
     "with three flanged gate valves with handwheels at different heights on short horizontal branches, bolted "
     "flange joints at the column nozzles, and a ladder cage on one side. All valve bodies are smooth plain painted "
     "metal with no raised markings, no embossed characters, no cast logos and no nameplates. Daylight, slight "
     "upward perspective."),
    ("syn-022", L, "一用一备两台泵与入口过滤器",
     "Two identical horizontal centrifugal pumps side by side (duty and standby) on concrete plinths, each with "
     "visible shaft seal housing, a bolted suction flange joint, a bolted discharge flange joint, and a flanged gate "
     "valve with handwheel on the discharge. A Y-type strainer with a bolted cover flange on the common suction "
     "header. Daylight, slightly elevated view."),
    ("syn-023", L, "换热器管箱：管箱盖法兰、接管法兰、顶部放空阀、底部排凝口",
     "The channel head end of a horizontal shell-and-tube heat exchanger: the large bolted channel cover flange, "
     "two flanged nozzles with bolted flange joints going to pipes, a small vent valve on top and a small drain valve "
     "with a threaded cap at the bottom. Daylight, three-quarter view. "
     "All valve bodies and fittings are smooth plain metal with no raised markings, no embossed characters, "
     "no cast logos and no nameplates."),
    ("syn-024", L, "装卸区：快速接头防尘盖、盲板封堵的闸阀、放空短管",
     "A truck loading station area without any truck: two parallel horizontal loading pipes on low steel supports. "
     "The front pipe ends in a flanged ball valve with a lever, followed by a camlock quick-connect hose coupling "
     "closed with a dust cap. The rear pipe ends in a flanged gate valve with handwheel whose outlet flange is closed "
     "by a bolted blind flange, with nothing beyond the blind flange. A small vent valve with a short open-ended "
     "nipple on top of the rear pipe. All valve bodies are smooth plain painted metal with no raised markings, no "
     "embossed characters, no cast logos and no nameplates. Concrete pad, steel canopy above, daylight."),
    ("syn-025", L, "螺杆压缩机：轴封与进出口法兰",
     "A packaged screw gas compressor inside a shed with the enclosure panels removed: the compressor body with its "
     "shaft seal area at the drive end next to the coupling, bolted suction flange joint on top, bolted discharge "
     "flange joint on the side, a flanged check valve on the discharge line and one small ball valve on an oil line. "
     "Indoor industrial lighting."),
    ("syn-026", P, "公用工程站：小口径螺纹管件、活接、球阀",
     "Vertical photo of a utility station on a column: three small-bore galvanized pipes running down, each with a "
     "threaded ball valve with lever, threaded unions, and ending with a hose connection; one end has a threaded "
     "cap. Concrete column behind, daylight. "
     "All valve bodies and fittings are smooth plain metal with no raised markings, no embossed characters, "
     "no cast logos and no nameplates."),
    ("syn-027", L, "清晨薄雾中的管廊调节阀",
     "Hazy early morning with light fog in a process unit: a pipe rack with a pneumatic control valve with "
     "diaphragm actuator on a horizontal line, bolted flange joints on both sides of it, an upstream flanged gate "
     "valve, and a small drain valve with a cap underneath. Soft diffuse light, low contrast. "
     "All valve bodies and fittings are smooth plain metal with no raised markings, no embossed characters, "
     "no cast logos and no nameplates."),
    ("syn-028", L, "低阳光侧光下的管廊全景",
     "Medium-wide view of a two-level outdoor pipe rack in low evening side light with long shadows: about eight "
     "horizontal pipes, three flanged gate valves with handwheels, one butterfly valve, about five bolted flange "
     "joints spread across the pipes, and a vertical pipe dropping to a drain valve with a cap at ground level. "
     "All valve bodies and fittings are smooth plain metal with no raised markings, no embossed characters, "
     "no cast logos and no nameplates."),
    ("syn-029", P, "取样点（逆光）：根部球阀、活接、取样针阀、主管法兰",
     "Vertical photo, partly backlit by a low sun: a sampling point on a horizontal process line at eye level. A "
     "short horizontal branch leaves the side of the line through a small ball valve with a lever (root valve), "
     "then a threaded union, then the branch turns down through an elbow to a small sampling needle valve with a "
     "short downward-pointing open spout above a drip funnel. A bolted flange joint on the main line next to the "
     "branch. Warm light. "
     "All valve bodies and fittings are smooth plain metal with no raised markings, no embossed characters, "
     "no cast logos and no nameplates."),
    ("syn-030", L, "泵密封冲洗管线特写：螺纹接头、活接、针阀",
     "Close-up of the shaft seal area of a horizontal centrifugal pump, between the pump casing and the bearing "
     "housing: the rotating shaft runs from the bearing housing into the casing through a mechanical seal gland plate "
     "bolted to the casing. Small-bore seal flush tubing comes from the pump discharge nozzle and enters the seal "
     "gland through two threaded connections, with a threaded union and a small needle valve on the flush line. Part "
     "of the bolted discharge flange joint of the pump visible at the top edge. Plain surfaces without nameplates or "
     "cast lettering. Daylight."),
]
SCENE_BY_ID = {s[0]: s for s in SCENES}


def prompt_of(sid):
    return SCENE_BY_ID[sid][3] + " " + STYLE


def post(url, key, body, timeout=600):
    req = urllib.request.Request(url, data=json.dumps(body).encode(),
                                 headers={"Authorization": f"Bearer {key}", "Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.loads(r.read())


def generate(sid):
    out = PHOTOS / f"{sid}.jpg"
    if out.exists():
        print(f"{sid}: exists, skip")
        return sid, "skip"
    _, size, _, _ = SCENE_BY_ID[sid]
    body = {"model": os.environ.get("IMAGE_MODEL", "gpt-image-2.6-flare"), "prompt": prompt_of(sid),
            "size": size, "quality": "medium", "n": 1}
    for attempt in range(3):
        t = time.time()
        try:
            d = post("https://api.openai.com/v1/images/generations", os.environ["OPENAI_API_KEY"], body)
            raw = base64.b64decode(d["data"][0]["b64_json"])
            im = Image.open(io.BytesIO(raw)).convert("RGB")
            tmp = out.with_suffix(".tmp")
            im.save(tmp, "JPEG", quality=90)
            tmp.replace(out)
            print(f"{sid}: {im.size[0]}x{im.size[1]} in {time.time() - t:.0f}s")
            return sid, "ok"
        except urllib.error.HTTPError as e:  # message body only, never the request headers
            msg = e.read()[:300].decode("utf-8", "replace")
            print(f"{sid}: HTTP {e.code} attempt {attempt + 1}: {msg}")
            if e.code in (400, 401, 403):
                break
        except Exception as e:
            print(f"{sid}: {type(e).__name__} attempt {attempt + 1}: {e}")
        time.sleep(10 * (attempt + 1))
    return sid, "fail"


def discard(sid, reason):
    out = PHOTOS / f"{sid}.jpg"
    if not out.exists():
        sys.exit(f"{sid}: nothing to discard")
    DISCARDED.mkdir(parents=True, exist_ok=True)
    log = json.loads(DISCARD_LOG.read_text("utf-8")) if DISCARD_LOG.exists() else {}
    n = len(log.get(sid, [])) + 1
    dst = DISCARDED / f"{sid}.r{n}.jpg"
    shutil.move(out, dst)
    log.setdefault(sid, []).append({"file": dst.name, "reason": reason, "at": time.strftime("%Y-%m-%d %H:%M")})
    DISCARD_LOG.write_text(json.dumps(log, ensure_ascii=False, indent=1), "utf-8")
    print(f"{sid}: discarded -> {dst.name} ({reason})")


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    ap = argparse.ArgumentParser()
    ap.add_argument("ids", nargs="*")
    ap.add_argument("--regen")
    ap.add_argument("--reason", default="")
    ap.add_argument("--list", action="store_true")
    ap.add_argument("--workers", type=int, default=4)
    a = ap.parse_args()
    if a.list:
        for sid, size, scene, _ in SCENES:
            print(sid, size, scene)
        return
    if "OPENAI_API_KEY" not in os.environ:
        sys.exit("OPENAI_API_KEY not set")
    PHOTOS.mkdir(parents=True, exist_ok=True)
    ids = list(a.ids)
    if a.regen:
        if not a.reason:
            sys.exit("--regen needs --reason")
        discard(a.regen, a.reason)
        ids = [a.regen]
    ids = ids or [s[0] for s in SCENES]
    unknown = [i for i in ids if i not in SCENE_BY_ID]
    if unknown:
        sys.exit(f"unknown scene ids: {unknown}")
    with ThreadPoolExecutor(a.workers) as ex:
        res = list(ex.map(generate, ids))
    bad = [s for s, r in res if r == "fail"]
    print("done;", "failed: " + " ".join(bad) if bad else "all ok")
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
